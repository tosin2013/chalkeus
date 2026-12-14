package doctor

import (
	"strconv"
	"strings"
)

// OpenCodeHostRow compares the host's OpenCode (`opencode --version`) with the worker's pinned
// one. The host's copy only imports logins and lists models, so a difference warns: a model or
// login that works on the host can behave differently in the worker.
func OpenCodeHostRow(host, pinned string) (string, string) {
	pinned = strings.TrimPrefix(pinned, "v")
	got := versionOf(host)
	switch {
	case got == "":
		return Info, "OpenCode isn't installed on this host (only needed for `import-opencode --from-login`); the worker runs v" + pinned
	case got == pinned:
		return Pass, "v" + got + ", the same as the worker"
	case newer(got, pinned):
		return Warn, "v" + got + " on this host, the worker runs v" + pinned + ": move the worker's pin (pilot/pins.env) so both match"
	default:
		return Warn, "v" + got + " on this host, the worker runs v" + pinned + ": run `opencode upgrade` so both match"
	}
}

// OpenCodeLatestRow says whether a newer OpenCode release than the worker's pin is out.
func OpenCodeLatestRow(pinned, latest string, err error) (string, string) {
	pinned = strings.TrimPrefix(pinned, "v")
	latest = versionOf(latest)
	switch {
	case err != nil:
		return Info, "couldn't check for a newer OpenCode release: " + err.Error()
	case latest == "" || !newer(latest, pinned):
		return Pass, "the worker's v" + pinned + " is the latest OpenCode release"
	default:
		return Warn, "OpenCode v" + latest + " is out, the worker runs v" + pinned +
			": read https://opencode.ai/changelog, then move the pin (the opencode-watch issue has the values)"
	}
}

// versionOf finds "X.Y.Z" in output such as "opencode v2.5.1" or a tag "v2.5.1".
func versionOf(s string) string {
	for _, f := range strings.Fields(s) {
		f = strings.TrimPrefix(f, "v")
		if len(parts(f)) == 3 {
			return f
		}
	}
	return ""
}

func parts(v string) []int {
	var out []int
	for _, p := range strings.Split(v, ".") {
		n, err := strconv.Atoi(p)
		if err != nil {
			return nil
		}
		out = append(out, n)
	}
	return out
}

// newer reports a > b for X.Y.Z versions.
func newer(a, b string) bool {
	pa, pb := parts(a), parts(b)
	if len(pa) != 3 || len(pb) != 3 {
		return false
	}
	for i := range pa {
		if pa[i] != pb[i] {
			return pa[i] > pb[i]
		}
	}
	return false
}
