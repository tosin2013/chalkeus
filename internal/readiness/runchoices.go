package readiness

import (
	"regexp"
	"strings"
)

// 059 run choices: an item's per-run choices live in its roadmap entry as an indented list under
// the entry's Notes field, because a new field line would make `spec status` refuse the whole
// roadmap (research R1):
//
//	- **Notes:** …
//	  - Model: deepseek/deepseek-v4-pro
//	  - Risk: high
//	  - Model recommended: deepseek/deepseek-v4-pro — high risk: free models excluded
//
// Keys are case-sensitive; anything else under Notes is ignored.

// RunChoices are the item's run choices read from its roadmap entry.
type RunChoices struct {
	Model              string `json:"model,omitempty"`
	Risk               string `json:"risk,omitempty"` // "high" or ""
	Recommended        string `json:"recommended,omitempty"`
	RecommendedReasons string `json:"recommended_reasons,omitempty"`
	// Problem is a refusal code (ITEM_MODEL_INVALID) with Detail, or "".
	Problem string `json:"problem,omitempty"`
	Detail  string `json:"detail,omitempty"`
}

// HighRisk says whether the item is declared Risk: high.
func (c RunChoices) HighRisk() bool { return c.Risk == "high" }

var (
	runChoiceRE = regexp.MustCompile(`^\s{2,}- (Model|Risk|Model recommended):\s*(.*?)\s*$`)
	fieldRE     = regexp.MustCompile(`^- \*\*[^*]+:\*\*`)
	notesRE     = regexp.MustCompile(`^- \*\*Notes:\*\*`)
	modelRE     = regexp.MustCompile(`^[^/\s]+/[^/\s]+$`)
)

// ParseRunChoices reads item's run choices from the roadmap text: only lines in the item's own
// entry, inside its Notes field.
func ParseRunChoices(roadmap, item string) RunChoices {
	var c RunChoices
	head := regexp.MustCompile(`^###\s+` + regexp.QuoteMeta(item) + `\b`)
	inItem, inNotes := false, false
	models := 0
	for _, line := range strings.Split(roadmap, "\n") {
		switch {
		case head.MatchString(line):
			inItem, inNotes = true, false
			continue
		case inItem && (strings.HasPrefix(line, "### ") || strings.HasPrefix(line, "## ")):
			inItem, inNotes = false, false
		}
		if !inItem {
			continue
		}
		if fieldRE.MatchString(line) {
			inNotes = notesRE.MatchString(line)
			continue
		}
		if !inNotes {
			continue
		}
		m := runChoiceRE.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		switch m[1] {
		case "Model":
			models++
			c.Model = m[2]
		case "Risk":
			if strings.EqualFold(m[2], "high") {
				c.Risk = "high"
			}
		case "Model recommended":
			v := m[2]
			for _, sep := range []string{" — ", " -- ", " - "} {
				if a, b, ok := strings.Cut(v, sep); ok {
					v, c.RecommendedReasons = strings.TrimSpace(a), strings.TrimSpace(b)
					break
				}
			}
			c.Recommended = v
		}
	}
	switch {
	case models > 1:
		c.Problem, c.Detail = "ITEM_MODEL_INVALID", "item "+item+" has more than one `Model:` line under its Notes"
	case models == 1 && !modelRE.MatchString(c.Model):
		c.Problem, c.Detail = "ITEM_MODEL_INVALID", "item "+item+": `Model: "+c.Model+"` is not <provider>/<model>"
	}
	return c
}

// runChoicesSummary is the readiness rule's detail for valid run choices.
func runChoicesSummary(c RunChoices) string {
	var xs []string
	if c.Model != "" {
		xs = append(xs, "model "+c.Model)
	}
	if c.HighRisk() {
		xs = append(xs, "risk high")
	}
	if c.Recommended != "" {
		xs = append(xs, "recommended "+c.Recommended)
	}
	if len(xs) == 0 {
		return "none"
	}
	return strings.Join(xs, "; ")
}
