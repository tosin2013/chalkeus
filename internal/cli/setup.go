package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/tosin2013/chalkeus/internal/cluster"
	"github.com/tosin2013/chalkeus/internal/config"
	"github.com/tosin2013/chalkeus/internal/ghapp"
	"github.com/tosin2013/chalkeus/internal/ghloop"
	"github.com/tosin2013/chalkeus/internal/images"
	"github.com/tosin2013/chalkeus/internal/k8s"
	"github.com/tosin2013/chalkeus/internal/paths"
	"github.com/tosin2013/chalkeus/internal/pipeline"
)

// credentialEnv is the env file holding the publisher credential (token, or a fresh App token).
func credentialEnv(cfg *config.Config) (string, error) {
	creds, err := credsFor(cfg)
	if err != nil {
		return "", err
	}
	env, err := creds.Env()
	if err != nil {
		var ce *config.Error
		if errors.As(err, &ce) {
			return "", err
		}
		return "", Exit(ExitError, "%v", err)
	}
	return env, nil
}

// credsFor resolves the publisher credential kind (004 FR-016): publisher.env, or the GitHub App.
func credsFor(cfg *config.Config) (pipeline.Creds, error) {
	cred, err := cfg.Credential()
	if err != nil {
		return pipeline.Creds{}, err
	}
	if cred == "app" {
		a := ghapp.App{Cfg: cfg}
		return pipeline.Creds{Env: a.CurrentEnv, App: true, BotLogin: a.BotLogin}, nil
	}
	return pipeline.Creds{Env: func() (string, error) { return cfg.PublisherEnv, nil }}, nil
}

func verifyPublisher(cmd *cobra.Command, l paths.Layout, cfg *config.Config, envFile string) ghloop.ProbeResult {
	if h := cfg.FixtureHost(); !h.IsGitHub() { // 037: the host's own probe
		r := probeOnHost(h, envFile, cfg.Repo())
		reportProbe(cmd.OutOrStdout(), h, r)
		res := ghloop.ProbeResult{OK: r.OK(), Repo: cfg.Repo()}
		for _, ln := range r.Lines {
			if !ln.OK {
				res.Problems = append(res.Problems, ln.Name+": "+ln.Detail)
			}
		}
		return res
	}
	res := ghloop.VerifyFile(envFile, cfg.Repo(), config.OriginRepo(l.Root), cfg.GithubIssues())
	ghloop.Report(cmd.OutOrStdout(), res)
	return res
}

func runUp(cmd *cobra.Command, _ []string) error {
	l, err := layout()
	if err != nil {
		return err
	}
	clusterOnly, _ := cmd.Flags().GetBool("cluster-only")
	localBuild, _ := cmd.Flags().GetBool("local-build")
	e := cluster.Env{L: l, Out: cmd.OutOrStdout()}
	_ = os.Remove(l.UpOK)
	var cfg *config.Config
	var credEnv string
	if !clusterOnly {
		if cfg, err = config.Load(l.Root, true, true); err != nil {
			return err
		}
		if credEnv, err = credentialEnv(cfg); err != nil {
			return err
		}
		if res := verifyPublisher(cmd, l, cfg, credEnv); !res.OK {
			return Exit(ExitError, "publisher token check failed; fix it with `./chalkeus forge publisher-token`")
		}
	}
	if err := cluster.UpCluster(e, localBuild); err != nil {
		return Exit(ExitError, "%v", err)
	}
	if clusterOnly {
		fmt.Fprintln(e.Out, "== cluster only: skipping images, proxies and publisher")
		return nil
	}
	var imgs map[string]string
	source := "pinned"
	if localBuild {
		source = "local-build"
		if imgs, err = images.BuildAll(l, func(s string) { fmt.Fprintln(e.Out, s) }); err != nil {
			return Exit(ExitError, "%v", err)
		}
	} else {
		lock, err := images.ReadLock(l)
		if err != nil {
			return Exit(ExitError, "%v", err)
		}
		if imgs, err = images.LoadPinned(lock); err != nil {
			return Exit(ExitError, "%v", err)
		}
		fmt.Fprintln(e.Out, "== images: pulled by digest from pilot/images.lock")
	}
	if err := images.Save(l, imgs); err != nil {
		return Exit(ExitError, "%v", err)
	}
	if err := os.WriteFile(l.ImageSource, []byte(source+"\n"), 0o644); err != nil {
		return Exit(ExitError, "%v", err)
	}
	c, err := k8s.New(paths.Context)
	if err != nil {
		return Exit(ExitError, "%v", err)
	}
	if err := cluster.ApplyAll(e, c, cfg.ModelHosts(), imgs, credEnv, cfg.FixtureHost()); err != nil {
		return Exit(ExitError, "%v", err)
	}
	// The live probes (P06, and the author's A03, which can run before any `./chalkeus forge run`) read the
	// model host from here; the model proxy just applied uses the same hosts. Never in evidence.
	if hosts := cfg.ModelHosts(); len(hosts) > 0 {
		if err := os.WriteFile(l.ModelHost, []byte(hosts[0]+"\n"), 0o644); err != nil {
			return Exit(ExitError, "%v", err)
		}
	}
	if err := cluster.WriteUpOK(l, imgs, source); err != nil {
		return Exit(ExitError, "%v", err)
	}
	fmt.Fprintln(e.Out, "== up complete")
	return nil
}

func runDown(cmd *cobra.Command, _ []string) error {
	l, err := layout()
	if err != nil {
		return err
	}
	code, err := cluster.Down(cluster.Env{L: l, Out: cmd.OutOrStdout()})
	if err != nil {
		return Exit(ExitError, "%v", err)
	}
	return Code(code)
}

// readHidden reads one line from the terminal without echo (the reference used `read -rs`
// from /dev/tty). The value goes straight into a 0600 file and is never printed.
func readHidden() (string, error) {
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return "", err
	}
	defer func() { _ = tty.Close() }()
	raw, err := term.ReadPassword(int(tty.Fd()))
	_, _ = tty.WriteString("\n")
	return strings.TrimSpace(string(raw)), err
}

func runPublisherToken(cmd *cobra.Command, _ []string) error {
	l, err := layout()
	if err != nil {
		return err
	}
	cfg, err := config.Load(l.Root, false, true)
	if err != nil {
		return err
	}
	out := cmd.OutOrStdout()
	if checkOnly, _ := cmd.Flags().GetBool("check-only"); checkOnly {
		if res := verifyPublisher(cmd, l, cfg, cfg.PublisherEnv); !res.OK {
			return Code(ExitFail)
		}
		return nil
	}
	staging := cfg.PublisherEnv + ".new"
	defer func() { _ = os.Remove(staging) }()
	if cfg.FixtureHost().IsGitHub() {
		fmt.Fprintln(out, "Paste the fine-grained token for the fixture repo (input hidden):")
	} else {
		fmt.Fprintf(out, "Paste the publisher token for the fixture repo on %s (input hidden):\n", cfg.FixtureHost().Name)
	}
	tok, err := readHidden()
	if err != nil || tok == "" {
		fmt.Fprintln(out, "no token written")
		return Code(ExitError)
	}
	if err := os.MkdirAll(cfg.ConfigDir, 0o700); err != nil {
		return Exit(ExitError, "%v", err)
	}
	if err := os.WriteFile(staging, []byte("PILOT_SCM_TOKEN="+tok+"\n"), 0o600); err != nil {
		return Exit(ExitError, "%v", err)
	}
	if res := verifyPublisher(cmd, l, cfg, staging); !res.OK {
		kept := "no token stored"
		if _, err := os.Stat(cfg.PublisherEnv); err == nil {
			kept = "your previous token is unchanged"
		}
		fmt.Fprintf(out, "  not saved: %s. Fix the token's scope and run this again.\n", kept)
		return Code(ExitFail)
	}
	if err := os.Rename(staging, cfg.PublisherEnv); err != nil {
		return Exit(ExitError, "%v", err)
	}
	fmt.Fprintf(out, "  saved: %s\n", cfg.PublisherEnv)
	return nil
}

func runImportOpenCode(cmd *cobra.Command, _ []string) error {
	l, err := layout()
	if err != nil {
		return err
	}
	home, _ := os.UserHomeDir()
	expand := func(p string) string {
		if p == "~" || strings.HasPrefix(p, "~/") {
			return filepath.Join(home, strings.TrimPrefix(p, "~"))
		}
		return p
	}
	from, _ := cmd.Flags().GetString("from")
	from = expand(from)
	model, _ := cmd.Flags().GetString("model")
	repo, _ := cmd.Flags().GetString("fixture-repo")
	force, _ := cmd.Flags().GetBool("force")
	if login, _ := cmd.Flags().GetBool("from-login"); login {
		// The OpenCode login (an API key added with /connect or `opencode auth login`).
		authFile, _ := cmd.Flags().GetString("auth-file")
		if authFile == "" {
			data := os.Getenv("XDG_DATA_HOME")
			if data == "" {
				data = filepath.Join(home, ".local", "share")
			}
			authFile = filepath.Join(data, "opencode", "auth.json")
		}
		cache := os.Getenv("XDG_CACHE_HOME")
		if cache == "" {
			cache = filepath.Join(home, ".cache")
		}
		baseURL, _ := cmd.Flags().GetString("base-url")
		if authFile == "-" { // `opencode auth export | pilot import-opencode --from-login --auth-file -`
			tmp, err := os.MkdirTemp("", "pilot-auth-")
			if err != nil {
				return err
			}
			defer func() { _ = os.RemoveAll(tmp) }()
			raw, err := io.ReadAll(io.LimitReader(cmd.InOrStdin(), 1<<20))
			if err != nil {
				return err
			}
			authFile = filepath.Join(tmp, "auth.json")
			if err := os.WriteFile(authFile, raw, 0o600); err != nil {
				return err
			}
		}
		src, cleanup, err := config.LoginSource(expand(authFile), from, filepath.Join(cache, "opencode"), model, baseURL)
		defer cleanup()
		if err != nil {
			return err
		}
		from = src
	}
	if add, _ := cmd.Flags().GetBool("add"); add { // 052: several providers
		return config.RunImportAdd(from, model, repo, l.Root, force, cmd.OutOrStdout())
	}
	return config.RunImport(from, model, repo, l.Root, force, cmd.OutOrStdout())
}
