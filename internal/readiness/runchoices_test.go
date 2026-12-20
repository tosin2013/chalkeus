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
	if err := os.WriteFile(filepath.Join(d, ".specify", "memory", "roadmap.md"), []byte(roadmapWith("  - Model: a/b", "  - Risk: high", "  - Model recommended: a/b — why",
		"  - Budget: $3", "  - Deadline: 60m", "  - Budget recommended: $2.50, 50m — why")), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, "status", "--json")
	cmd.Dir = d
	out, _ := cmd.Output()
	if strings.Contains(string(out), `"outcome":"fatal"`) || strings.Contains(string(out), "SS_ITEM_MALFORMED") {
		t.Fatalf("spec status refused the Notes form: %s", out)
	}
}

// 059 part 2 (T002): Budget, Deadline and Budget recommended under Notes.
func TestParseRunChoicesBudget(t *testing.T) {
	for line, want := range map[string]float64{"  - Budget: $3": 3, "  - Budget: $2.50": 2.5, "  - Budget: 2.5": 2.5} {
		if c := ParseRunChoices(roadmapWith(line), "001"); c.Budget != want || c.Problem != "" {
			t.Errorf("%q: got %+v", line, c)
		}
	}
	for line, want := range map[string]int{"  - Deadline: 60m": 3600, "  - Deadline: 90 min": 5400, "  - Deadline: 1h30m": 5400, "  - Deadline: 2h": 7200} {
		if c := ParseRunChoices(roadmapWith(line), "001"); c.DeadlineS != want || c.Problem != "" {
			t.Errorf("%q: got %+v", line, c)
		}
	}
	c := ParseRunChoices(roadmapWith("  - Budget recommended: $2.50, 50m — 3 passing attempts; +25%"), "001")
	if c.BudgetRecommended != 2.5 || c.DeadlineRecommendedS != 3000 || c.BudgetRecommendedReasons != "3 passing attempts; +25%" || c.Problem != "" {
		t.Fatalf("recommended: got %+v", c)
	}
	if c := ParseRunChoices(roadmapWith("  - Model: a/b"), "001"); c.Budget != 0 || c.DeadlineS != 0 {
		t.Fatalf("part 1 lines only: got %+v", c)
	}
}

func TestParseRunChoicesBudgetInvalid(t *testing.T) {
	for name, lines := range map[string][]string{
		"words":      {"  - Budget: three dollars"},
		"zero":       {"  - Budget: $0"},
		"3 decimals": {"  - Budget: $1.234"},
		"duplicate":  {"  - Budget: $1", "  - Budget: $2"},
		"too short":  {"  - Deadline: 3m"},
		"zero time":  {"  - Deadline: 0m"},
		"bad time":   {"  - Deadline: soon"},
		"dup time":   {"  - Deadline: 60m", "  - Deadline: 70m"},
	} {
		c := ParseRunChoices(roadmapWith(lines...), "001")
		if c.Problem != "ITEM_BUDGET_INVALID" || !strings.Contains(c.Detail, "item 001") {
			t.Errorf("%s: want ITEM_BUDGET_INVALID naming the line, got %+v", name, c)
		}
	}
	// Outside Notes: ignored.
	rm := strings.Replace(roadmapWith(), "- **Scope (in):** s\n- **Notes:** n\n", "- **Scope (in):** s\n  - Budget: $9\n- **Notes:** n\n", 1)
	if c := ParseRunChoices(rm, "001"); c.Budget != 0 {
		t.Fatalf("a line under Scope must be ignored: %+v", c)
	}
}
