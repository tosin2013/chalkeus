package cli

import "github.com/spf13/cobra"

// Command definitions mirror the reference pilot's argparse tree (the former Python pilot's cli.py).

func upCmd() *cobra.Command {
	c := &cobra.Command{Use: "up", Short: "stand up kind + Calico, registry, images, proxies, publisher", Args: cobra.NoArgs,
		RunE: runUp}
	c.Flags().Bool("cluster-only", false, "only kind + Calico (no config needed)")
	c.Flags().Bool("local-build", false, "build images locally into a kind-local registry instead of pulling pinned digests")
	return c
}

func downCmd() *cobra.Command {
	return &cobra.Command{Use: "down", Short: "tear down and verify", Args: cobra.NoArgs,
		RunE: runDown}
}

func publisherTokenCmd() *cobra.Command {
	c := &cobra.Command{Use: "publisher-token", Short: "write publisher.env from a hidden prompt and verify its scope", Args: cobra.NoArgs,
		RunE: runPublisherToken}
	c.Flags().Bool("check-only", false, "only verify the existing publisher.env")
	return c
}

func importOpencodeCmd() *cobra.Command {
	c := &cobra.Command{Use: "import-opencode", Short: "reuse your existing OpenCode config (provider + key file) for the worker", Args: cobra.NoArgs,
		RunE: runImportOpenCode}
	c.Flags().String("from", "~/.config/opencode", "OpenCode config dir")
	c.Flags().String("model", "", "<provider>/<model> to use (default: the config's \"model\")")
	c.Flags().String("fixture-repo", "", "owner/name of your -pilot-fixture repo, written to a new forge.env")
	c.Flags().Bool("force", false, "replace an existing worker OpenCode config (with --add: replace that provider only)")
	c.Flags().Bool("add", false, "add the provider next to the ones already configured, keeping the default model (052)")
	c.Flags().Bool("from-login", false, "use your OpenCode login (an API key added with /connect or `opencode auth login`) instead of key files; needs --model")
	c.Flags().String("auth-file", "", "OpenCode's login file (default: $XDG_DATA_HOME/opencode/auth.json, else ~/.local/share/opencode/auth.json); - reads `opencode auth export` from stdin (OpenCode 2.2+)")
	c.Flags().String("base-url", "", "with --from-login: the provider's https API endpoint, when OpenCode doesn't know it")
	return c
}

func resetFixtureCmd() *cobra.Command {
	c := &cobra.Command{Use: "reset-fixture", Short: "force-reset the throwaway fixture repo", Args: cobra.NoArgs, RunE: runResetFixture}
	c.Flags().Bool("yes", false, "skip the confirmation prompt")
	addTargetFlag(c)
	return c
}

func runCmd() *cobra.Command {
	c := &cobra.Command{Use: "run", Short: "start a new pilot run (the fixture, or --target <name> --item NNN)", Args: cobra.NoArgs,
		RunE: runRun}
	c.Flags().String("item", "", "run this prepared roadmap item of the --target repository (014)")
	c.Flags().String("slice", "", "with --item: build only this slice of the item, e.g. US2 (026; see `./chalkeus forge slices`)")
	addTargetFlag(c)
	return c
}

func resumeCmd() *cobra.Command {
	c := &cobra.Command{Use: "resume", Short: "resume a paused run", Args: cobra.NoArgs,
		RunE: runResume}
	c.Flags().String("run", "", "run id (default: the latest run)")
	return c
}

func approveCmd() *cobra.Command {
	c := &cobra.Command{
		Use:       "approve {mode|retry|replan|reconcile|acceptance}",
		Short:     "approve the decision a paused run is waiting for (no-terminal use; your agent harness must ask you before this runs)",
		ValidArgs: []string{"mode", "retry", "replan", "reconcile", "acceptance"},
		Args:      cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
		RunE:      runApprove,
	}
	c.Flags().String("run", "", "run id (see `./chalkeus forge status`)")
	c.Flags().String("model", "", "retry only: the retry's model, one of the run's listed models (052)")
	_ = c.MarkFlagRequired("run")
	return c
}

func gateCmd() *cobra.Command {
	c := &cobra.Command{
		Use:       "gate {A|B} | gate --target <name> --item NNN",
		Short:     "evaluate the gate for one fixture task, or a target item's readiness (014)",
		ValidArgs: []string{"A", "B"},
		Args: func(cmd *cobra.Command, args []string) error {
			if item, _ := cmd.Flags().GetString("item"); item != "" {
				return cobra.NoArgs(cmd, args)
			}
			return cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs)(cmd, args)
		},
		RunE: runGate,
	}
	c.Flags().String("root", "", "evaluate this directory instead of a fresh clone (with --target: the committed HEAD of a local checkout of the target)")
	c.Flags().String("item", "", "roadmap item NNN of the --target repository: check its readiness (no cluster)")
	addTargetFlag(c)
	return c
}

func targetsCmd() *cobra.Command {
	return &cobra.Command{Use: "targets", Short: "list configured target repositories (014); never prints secrets", Args: cobra.NoArgs,
		RunE: runTargets}
}

// addTargetFlag adds --target to a command that acts on one target repository (014 FR-004a).
func addTargetFlag(c *cobra.Command) {
	c.Flags().String("target", "", "target profile name in ~/.config/chalkeus/targets/ (default: the fixture in forge.env)")
}

// requireTarget makes --target mandatory, and says so in the help instead of a default.
func requireTarget(c *cobra.Command) {
	_ = c.MarkFlagRequired("target")
	c.Flags().Lookup("target").Usage = "target profile name in ~/.config/chalkeus/targets/ (required)"
}

func auditCmd() *cobra.Command {
	c := &cobra.Command{Use: "audit", Short: "evidence-only audit", Args: cobra.NoArgs, RunE: runAudit}
	c.Flags().String("run", "", "run id (default: the latest run)")
	c.Flags().String("item", "", "with --target: list every local run of the item (its slices too, 026) and audit the newest; writes nothing")
	addTargetFlag(c)
	return c
}

func statusCmd() *cobra.Command {
	c := &cobra.Command{Use: "status", Short: "print run state", Args: cobra.NoArgs, RunE: runStatus}
	c.Flags().String("run", "", "run id (default: the latest run)")
	return c
}

func githubCmd() *cobra.Command {
	g := &cobra.Command{Use: "github", Short: "004 GitHub loop: mirror the roadmap as issues; drift; watch for approvals"}
	sync := &cobra.Command{Use: "sync", Short: "create/update item issues and status labels from the roadmap (idempotent)", Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error { return runGithubSync(c) }}
	drift := &cobra.Command{Use: "drift", Short: "report differences between the roadmap and GitHub (exit 1 if any)", Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error { return runGithubDrift(c) }}
	drift.Flags().String("run", "", "also write github/drift.json into this run's evidence")
	watch := &cobra.Command{Use: "watch", Short: "poll GitHub; resume when a valid /approve or a merge appears (Ctrl-C to stop)", Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error { return runGithubWatch(c) }}
	watch.Flags().String("run", "", "run id")
	watch.Flags().Bool("detach", false, "run the watcher in the background; it survives the terminal closing")
	watch.Flags().Bool("stop", false, "stop this run's background watcher")
	_ = watch.MarkFlagRequired("run")
	watch.MarkFlagsMutuallyExclusive("detach", "stop")
	g.AddCommand(sync, drift, watch)
	return g
}

func appKeyCmd() *cobra.Command {
	return &cobra.Command{Use: "app-key", Short: "store the GitHub App private key from stdin (kept only if its check passes)", Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error { return runAppKey(c) }}
}

func appTokenCmd() *cobra.Command {
	c := &cobra.Command{Use: "app-token", Short: "mint a GitHub App token and run the write probe", Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error { return runAppToken(c) }}
	c.Flags().Bool("check", false, "mint, probe and discard a token")
	_ = c.MarkFlagRequired("check")
	return c
}
