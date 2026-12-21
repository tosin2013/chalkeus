package readiness

import (
	"fmt"
	"regexp"
	"strconv"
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
//	  - Budget: $3
//	  - Deadline: 60m
//	  - Budget recommended: $2.50, 50m — 3 passing attempts on the target; +25%
//
// Keys are case-sensitive; anything else under Notes is ignored.

// RunChoices are the item's run choices read from its roadmap entry.
type RunChoices struct {
	Model              string `json:"model,omitempty"`
	Risk               string `json:"risk,omitempty"` // "high" or ""
	Recommended        string `json:"recommended,omitempty"`
	RecommendedReasons string `json:"recommended_reasons,omitempty"`
	// 059 part 2: per-attempt spend cap (USD) and deadline (seconds); 0 = none (the default).
	Budget                   float64 `json:"budget_usd,omitempty"`
	DeadlineS                int     `json:"deadline_s,omitempty"`
	BudgetRecommended        float64 `json:"budget_recommended_usd,omitempty"`
	DeadlineRecommendedS     int     `json:"deadline_recommended_s,omitempty"`
	BudgetRecommendedReasons string  `json:"budget_recommended_reasons,omitempty"`
	// Problem is a refusal code (ITEM_MODEL_INVALID, ITEM_BUDGET_INVALID) with Detail, or "".
	Problem string `json:"problem,omitempty"`
	Detail  string `json:"detail,omitempty"`
}

// HighRisk says whether the item is declared Risk: high.
func (c RunChoices) HighRisk() bool { return c.Risk == "high" }

var (
	runChoiceRE = regexp.MustCompile(`^\s{2,}- (Model|Risk|Model recommended|Budget|Deadline|Budget recommended):\s*(.*?)\s*$`)
	moneyRE     = regexp.MustCompile(`^\$?(\d+(?:\.\d{1,2})?)$`)
	durationRE  = regexp.MustCompile(`^(?:(\d+)\s*h)?\s*(?:(\d+)\s*(?:m|min|mins|minutes?))?$`)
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
	models, budgets, deadlines := 0, 0, 0
	var budgetLine, deadlineLine string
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
		case "Budget":
			budgets++
			budgetLine = m[2]
		case "Deadline":
			deadlines++
			deadlineLine = m[2]
		case "Budget recommended":
			// Advisory: a value that doesn't parse is ignored, never a refusal.
			v := m[2]
			for _, sep := range []string{" — ", " -- ", " - "} {
				if a, b, ok := strings.Cut(v, sep); ok {
					v, c.BudgetRecommendedReasons = strings.TrimSpace(a), strings.TrimSpace(b)
					break
				}
			}
			money, dur, _ := strings.Cut(v, ",")
			c.BudgetRecommended, _ = ParseMoney(strings.TrimSpace(money))
			c.DeadlineRecommendedS, _ = ParseDuration(strings.TrimSpace(dur))
		}
	}
	switch {
	case models > 1:
		c.Problem, c.Detail = "ITEM_MODEL_INVALID", "item "+item+" has more than one `Model:` line under its Notes"
	case models == 1 && !modelRE.MatchString(c.Model):
		c.Problem, c.Detail = "ITEM_MODEL_INVALID", "item "+item+": `Model: "+c.Model+"` is not <provider>/<model>"
	}
	if c.Problem != "" {
		return c
	}
	bad := func(why string) RunChoices {
		c.Problem, c.Detail = "ITEM_BUDGET_INVALID", "item "+item+": "+why
		return c
	}
	if budgets > 1 {
		return bad("more than one `Budget:` line under its Notes")
	}
	if deadlines > 1 {
		return bad("more than one `Deadline:` line under its Notes")
	}
	if budgets == 1 {
		v, ok := ParseMoney(budgetLine)
		if !ok {
			return bad("`Budget: " + budgetLine + "` is not a dollar amount above 0 like $3 or $2.50")
		}
		c.Budget = v
	}
	if deadlines == 1 {
		v, ok := ParseDuration(deadlineLine)
		if !ok {
			return bad("`Deadline: " + deadlineLine + "` is not a time like 60m, 90 min or 1h30m")
		}
		if v < MinDeadlineS {
			return bad(fmt.Sprintf("`Deadline: %s` is below the minimum of %d min (the worker stops 2 min before the deadline)", deadlineLine, MinDeadlineS/60))
		}
		c.DeadlineS = v
	}
	return c
}

// MinDeadlineS is the shortest per-attempt deadline an item may set: the worker's stop margin
// (images.SoftMarginS, 120 s) plus 5 minutes of useful work (research R4).
const MinDeadlineS = 120 + 300

// ParseMoney reads "$3", "$2.50" or "2.5": US dollars above 0, at most 2 decimals.
func ParseMoney(s string) (float64, bool) {
	m := moneyRE.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return 0, false
	}
	v, err := strconv.ParseFloat(m[1], 64)
	if err != nil || v <= 0 {
		return 0, false
	}
	return v, true
}

// ParseDuration reads "60m", "90 min", "1h30m" or "2h" as seconds (0, false when malformed).
func ParseDuration(s string) (int, bool) {
	s = strings.TrimSpace(s)
	m := durationRE.FindStringSubmatch(s)
	if s == "" || m == nil || (m[1] == "" && m[2] == "") {
		return 0, false
	}
	h, _ := strconv.Atoi(m[1])
	mins, _ := strconv.Atoi(m[2])
	return h*3600 + mins*60, true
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
	if c.Budget > 0 {
		xs = append(xs, fmt.Sprintf("budget $%.2f", c.Budget))
	}
	if c.DeadlineS > 0 {
		xs = append(xs, fmt.Sprintf("deadline %d min", c.DeadlineS/60))
	}
	if len(xs) == 0 {
		return "none"
	}
	return strings.Join(xs, "; ")
}
