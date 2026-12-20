package readiness

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// roadmapWith is a minimal roadmap whose item 001 carries notes (run-choice lines under Notes).
func roadmapWith(notes ...string) string {
	var b strings.Builder
	b.WriteString("<!--\nSYNC IMPACT REPORT\nVersion change: 1.0.0\n-->\n# Roadmap\n## Vision & End States\nx\n## Constraints & Decisions\nx\n## Planned Specs\n")
	b.WriteString("### 001 — Thing  [status: planned]\n\n- **Description:** d\n- **Outcome:** o\n- **Scope (in):** s\n- **Notes:** n\n")
	for _, n := range notes {
		b.WriteString(n + "\n")
	}
	b.WriteString("\n### 002 — Other  [status: planned]\n\n- **Description:** d\n- **Outcome:** o\n- **Scope (in):** s\n- **Notes:** n\n  - Model: other/model\n")
	b.WriteString("\n## Open Questions\nnone\n\n---\n**Version**: 1.0.0 | **Ratified**: 2026-01-01 | **Last Amended**: 2026-01-01\n")
	return b.String()
}

func TestParseRunChoices(t *testing.T) {
	c := ParseRunChoices(roadmapWith("  - Model: deepseek/v4", "  - Risk: high", "  - Model recommended: deepseek/v4 — high risk; 2 of 2 first-attempt passes"), "001")
	if c.Model != "deepseek/v4" || !c.HighRisk() || c.Recommended != "deepseek/v4" || c.RecommendedReasons != "high risk; 2 of 2 first-attempt passes" || c.Problem != "" {
		t.Fatalf("got %+v", c)
	}
	if c := ParseRunChoices(roadmapWith(), "001"); c != (RunChoices{}) {
		t.Fatalf("no lines: got %+v", c)
	}
	if c := ParseRunChoices(roadmapWith(), "002"); c.Model != "other/model" {
		t.Fatalf("item 002: got %+v", c)
	}
}

func TestParseRunChoicesInvalid(t *testing.T) {
	for name, lines := range map[string][]string{
		"duplicate": {"  - Model: a/b", "  - Model: c/d"},
		"no slash":  {"  - Model: deepseek"},
		"two slash": {"  - Model: a/b/c"},
		"empty":     {"  - Model:"},
	} {
		if c := ParseRunChoices(roadmapWith(lines...), "001"); c.Problem != "ITEM_MODEL_INVALID" {
			t.Errorf("%s: want ITEM_MODEL_INVALID, got %+v", name, c)
		}
	}
}

func TestParseRunChoicesScope(t *testing.T) {
	// Keys are case-sensitive; Risk other than high is none; lines outside Notes are ignored.
	c := ParseRunChoices(roadmapWith("  - model: a/b", "  - Risk: medium"), "001")
	if c.Model != "" || c.HighRisk() {
		t.Fatalf("got %+v", c)
	}
	rm := strings.Replace(roadmapWith(), "- **Scope (in):** s\n- **Notes:** n\n", "- **Scope (in):** s\n  - Model: a/b\n- **Notes:** n\n", 1)
	if c := ParseRunChoices(rm, "001"); c.Model != "" {
		t.Fatalf("a line under Scope must be ignored: %+v", c)
	}
}

// TestRunChoicesSpecStatusClean (quickstart 9): the Notes form keeps the roadmap valid for spec.
func TestRunChoicesSpecStatusClean(t *testing.T) {
	bin, err := exec.LookPath("spec")
	if err != nil {
		t.Skip("spec not installed")
	}
	d := t.TempDir()
	if err := os.MkdirAll(filepath.Join(d, ".specify", "memory"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, ".specify", "memory", "roadmap.md"), []byte(roadmapWith("  - Model: a/b", "  - Risk: high", "  - Model recommended: a/b — why")), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, "status", "--json")
	cmd.Dir = d
	out, _ := cmd.Output()
	if strings.Contains(string(out), `"outcome":"fatal"`) || strings.Contains(string(out), "SS_ITEM_MALFORMED") {
		t.Fatalf("spec status refused the Notes form: %s", out)
	}
}
