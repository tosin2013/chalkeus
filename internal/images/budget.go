package images

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/tosin2013/chalkeus/internal/config"
)

// 030 (specs/030-resource-budgets, data-model.md): a run's resource budget per pod role, from the
// toolchain catalog raised by the target profile. It is resolved once when a run starts, stored in
// run.json and read back on resume, so a later profile change never alters a run in flight.

// SoftMarginS is how long before the worker Job's deadline the worker's watchdog stops the agent,
// so the change and usage can still be collected (research R1). Not a profile key.
const SoftMarginS = 120

// DefaultWorker is the worker's budget when the catalog doesn't set one (today's fixed values).
var DefaultWorker = Role{CPU: "2", Memory: "2Gi", DeadlineS: 1200}

// Role is one pod role's limits and time.
type Role struct {
	CPU             string `json:"cpu"`
	Memory          string `json:"memory"`
	DeadlineS       int    `json:"deadline_s"`
	CommandTimeoutS int    `json:"command_timeout_s,omitempty"`
	SoftMarginS     int    `json:"soft_margin_s,omitempty"`
}

// SoftDeadlineS is the worker's soft deadline (seconds after the harness starts), or 0 when the
// deadline is too short to keep a margin.
func (r Role) SoftDeadlineS() int {
	if r.DeadlineS-r.SoftMarginS < 60 || r.SoftMarginS == 0 {
		return 0
	}
	return r.DeadlineS - r.SoftMarginS
}

// Budget is a run's resolved budget.
type Budget struct {
	Worker Role     `json:"worker"`
	Raised []string `json:"raised"`
	Source string   `json:"source"`
	// 059 part 2: the per-attempt spend cap fixed at run start, where each value came from
	// ("item" | "default") and the maximums in force ("target" when the profile declares one,
	// otherwise "default": the default is the maximum). Absent in runs from before 059 part 2.
	SpendCapUSD       float64 `json:"spend_cap_usd,omitempty"`
	SpendSource       string  `json:"spend_source,omitempty"`
	DeadlineSource    string  `json:"deadline_source,omitempty"`
	MaxSpendCapUSD    float64 `json:"max_spend_cap_usd,omitempty"`
	MaxDeadlineS      int     `json:"max_deadline_s,omitempty"`
	MaxSpendSource    string  `json:"max_spend_source,omitempty"`
	MaxDeadlineSource string  `json:"max_deadline_source,omitempty"`
}

// DefaultSpend is forge.env's per-attempt spend cap (PILOT_SPEND_CAP_USD), $1.00 when unset.
func DefaultSpend(cfgValue string) float64 {
	v, err := strconv.ParseFloat(strings.TrimSpace(cfgValue), 64)
	if err != nil || v <= 0 {
		return 1.0
	}
	return v
}

// ItemChoice says whether the item set its own spend cap or deadline.
func (b Budget) ItemChoice() bool { return b.SpendSource == "item" || b.DeadlineSource == "item" }

// Line is the budget as the mode and `forge gate` show it (contracts/cli.md): each per-attempt
// value with its source, the maximums, and the most the run can spend with retryLimit retries.
func (b Budget) Line(retryLimit int) string {
	src := func(s string) string {
		if s == "item" {
			return "from the item's entry"
		}
		return "default"
	}
	limits := "max: the defaults"
	if b.MaxSpendSource == "target" || b.MaxDeadlineSource == "target" {
		limits = fmt.Sprintf("max $%.2f / %d min", b.MaxSpendCapUSD, b.MaxDeadlineS/60)
	}
	return fmt.Sprintf("budget: spend cap $%.2f per attempt (%s), deadline %d min per attempt (%s); %s; run at most $%.2f (%d attempts)",
		b.SpendCapUSD, src(b.SpendSource), b.Worker.DeadlineS/60, src(b.DeadlineSource), limits, b.SpendCapUSD*float64(1+retryLimit), 1+retryLimit)
}

// ApplyItem applies an item's per-attempt Budget (USD) and Deadline (seconds), 0 = not set, to a
// resolved budget. defaultSpend is forge.env's spend cap. A value above the maximum (the
// target's, or the default when the target declares none) refuses with ITEM_BUDGET_OVER_MAX; a
// declared spend maximum below the default is the profile's error (TARGET_INVALID). CheckTarget
// already refuses a deadline maximum below the default.
func ApplyItem(b Budget, spend float64, deadlineS int, t config.Target, defaultSpend float64) (Budget, string, string) {
	b.Raised = append([]string{}, b.Raised...)
	b.MaxSpendCapUSD, b.MaxSpendSource = defaultSpend, "default"
	if t.MaxSpendCapUSD > 0 {
		if t.MaxSpendCapUSD < defaultSpend {
			return b, "TARGET_INVALID", fmt.Sprintf("targets/%s.env: FORGE_MAX_SPEND_CAP_USD ($%.2f) may not be below the spend cap default ($%.2f)", t.Name, t.MaxSpendCapUSD, defaultSpend)
		}
		b.MaxSpendCapUSD, b.MaxSpendSource = t.MaxSpendCapUSD, "target"
	}
	b.MaxDeadlineS, b.MaxDeadlineSource = b.Worker.DeadlineS, "default"
	if t.MaxWorkerDeadlineS > 0 {
		b.MaxDeadlineS, b.MaxDeadlineSource = max(t.MaxWorkerDeadlineS, b.Worker.DeadlineS), "target"
	}
	limit := func(src, key string) string {
		if src == "target" {
			return "target maximum"
		}
		return "the default; no maximum declared: set " + key + " in the target profile to allow more"
	}
	b.SpendCapUSD, b.SpendSource = defaultSpend, "default"
	if spend > 0 {
		if spend > b.MaxSpendCapUSD+1e-9 {
			return b, "ITEM_BUDGET_OVER_MAX", fmt.Sprintf("Budget: $%.2f is above the limit of $%.2f per attempt (%s)", spend, b.MaxSpendCapUSD, limit(b.MaxSpendSource, "FORGE_MAX_SPEND_CAP_USD"))
		}
		b.SpendCapUSD, b.SpendSource = spend, "item"
	}
	b.DeadlineSource = "default"
	if deadlineS > 0 {
		if deadlineS > b.MaxDeadlineS {
			return b, "ITEM_BUDGET_OVER_MAX", fmt.Sprintf("Deadline: %d min is above the limit of %d min per attempt (%s)", deadlineS/60, b.MaxDeadlineS/60, limit(b.MaxDeadlineSource, "FORGE_MAX_WORKER_DEADLINE_S"))
		}
		b.Worker.DeadlineS, b.DeadlineSource = deadlineS, "item"
	}
	return b, "", ""
}

// WorkerDefaults is the worker's catalog budget for a toolchain.
func WorkerDefaults(tc Toolchain) Role {
	r := DefaultWorker
	if w := tc.Worker; w != nil {
		if w.CPU != "" {
			r.CPU = w.CPU
		}
		if w.Memory != "" {
			r.Memory = w.Memory
		}
		if w.DeadlineS > 0 {
			r.DeadlineS = w.DeadlineS
		}
	}
	return r
}

// Resolve returns a target's budget: the catalog's, raised by the profile. CheckTarget has
// already refused values below the floors.
func Resolve(tc Toolchain, toolchain string, t config.Target) Budget {
	w := WorkerDefaults(tc)
	b := Budget{Raised: []string{}, Source: "catalog:" + toolchain}
	if tc.OperatorSupplied {
		b.Source = "operator:" + toolchain
	}
	if t.WorkerCPU != "" && t.WorkerCPU != w.CPU {
		w.CPU = t.WorkerCPU
		b.Raised = append(b.Raised, "FORGE_WORKER_CPU")
	}
	if t.WorkerMemory != "" && t.WorkerMemory != w.Memory {
		w.Memory = t.WorkerMemory
		b.Raised = append(b.Raised, "FORGE_WORKER_MEMORY")
	}
	if t.WorkerDeadlineS > 0 && t.WorkerDeadlineS != w.DeadlineS {
		w.DeadlineS = t.WorkerDeadlineS
		b.Raised = append(b.Raised, "FORGE_WORKER_DEADLINE_S")
	}
	w.SoftMarginS = SoftMarginS
	b.Worker = w
	return b
}

// Fixture is the budget of a fixture run (no target profile): the defaults.
func Fixture() Budget {
	w := DefaultWorker
	w.SoftMarginS = SoftMarginS
	return Budget{Worker: w, Raised: []string{}, Source: "default"}
}

// cpuMilli converts a CPU quantity ("2", "1.5", "3500m") to millicores (0 if malformed).
func cpuMilli(q string) int {
	if strings.HasSuffix(q, "m") {
		n, _ := strconv.Atoi(strings.TrimSuffix(q, "m"))
		return n
	}
	f, err := strconv.ParseFloat(q, 64)
	if err != nil {
		return 0
	}
	return int(f * 1000)
}
