package images

import (
	"strings"
	"testing"

	"github.com/tosin2013/chalkeus/internal/config"
	"github.com/tosin2013/chalkeus/internal/names"
)

// 030 (contracts/profile-keys.md): the worker's budget is the catalog's, raised by the profile.
func TestResolveWorkerBudget(t *testing.T) {
	c := catalog(t)
	tc := c["node24"]
	b := Resolve(tc, "node24", config.Target{Toolchain: "node24"})
	if b.Worker.CPU != "2" || b.Worker.Memory != "2Gi" || b.Worker.DeadlineS != 1200 || len(b.Raised) != 0 || b.Source != "catalog:node24" {
		t.Fatalf("defaults: %+v", b)
	}
	if b.Worker.SoftDeadlineS() != 1200-SoftMarginS {
		t.Fatalf("soft deadline %d", b.Worker.SoftDeadlineS())
	}
	b = Resolve(tc, "node24", config.Target{Toolchain: "node24", WorkerCPU: "3", WorkerMemory: "4Gi", WorkerDeadlineS: 2400})
	if b.Worker.CPU != "3" || b.Worker.Memory != "4Gi" || b.Worker.DeadlineS != 2400 || b.Worker.SoftDeadlineS() != 2280 {
		t.Fatalf("raised: %+v", b)
	}
	if strings.Join(b.Raised, ",") != "FORGE_WORKER_CPU,FORGE_WORKER_MEMORY,FORGE_WORKER_DEADLINE_S" {
		t.Fatalf("raised keys: %v", b.Raised)
	}
	// A value equal to the default isn't a raise.
	if b = Resolve(tc, "node24", config.Target{WorkerDeadlineS: 1200}); len(b.Raised) != 0 {
		t.Fatalf("%v", b.Raised)
	}
	if f := Fixture(); f.Worker.DeadlineS != 1200 || f.Worker.SoftDeadlineS() != 1080 {
		t.Fatalf("fixture: %+v", f)
	}
}

func TestCheckTargetWorkerFloors(t *testing.T) {
	c := catalog(t)
	lock := map[string]string{"TOOLCHAIN_NODE24_IMAGE": "r/x@sha256:" + strings.Repeat("b", 64)}
	if err := CheckTarget(c, lock, config.Target{Name: "g", Toolchain: "node24", WorkerCPU: "2500m", WorkerMemory: "3Gi", WorkerDeadlineS: 2400}); err != nil {
		t.Fatal(err)
	}
	for key, tg := range map[string]config.Target{
		"PILOT_WORKER_CPU":        {Name: "g", Toolchain: "node24", WorkerCPU: "1500m"},
		"PILOT_WORKER_MEMORY":     {Name: "g", Toolchain: "node24", WorkerMemory: "1Gi"},
		"PILOT_WORKER_DEADLINE_S": {Name: "g", Toolchain: "node24", WorkerDeadlineS: 600},
		"PILOT_AUTHOR_DEADLINE_S": {Name: "g", Toolchain: "node24", AuthorDeadlineS: 600},
	} {
		err := CheckTarget(c, lock, tg)
		if err == nil || !strings.Contains(err.Error(), names.Display(key)) || !strings.Contains(err.Error(), "may only raise") {
			t.Errorf("%s: %v", key, err)
		}
	}
}

func TestCPUMilli(t *testing.T) {
	for q, want := range map[string]int{"2": 2000, "1.5": 1500, "3500m": 3500, "x": 0} {
		if got := cpuMilli(q); got != want {
			t.Errorf("%s: %d", q, got)
		}
	}
}

// 030 T021: a target may raise the test author's deadline, never lower it.

// 059 part 2 (T006): a deadline maximum below the worker deadline is a profile error.
func TestCheckTargetDeadlineMaximum(t *testing.T) {
	c := catalog(t)
	lock := map[string]string{"TOOLCHAIN_NODE24_IMAGE": "r/x@sha256:" + strings.Repeat("b", 64)}
	if err := CheckTarget(c, lock, config.Target{Name: "g", Toolchain: "node24", MaxWorkerDeadlineS: 5400}); err != nil {
		t.Fatal(err)
	}
	for _, tg := range []config.Target{
		{Name: "g", Toolchain: "node24", MaxWorkerDeadlineS: 600},                         // below the catalog's 1200
		{Name: "g", Toolchain: "node24", WorkerDeadlineS: 2400, MaxWorkerDeadlineS: 1800}, // below the raised 2400
	} {
		err := CheckTarget(c, lock, tg)
		if err == nil || !strings.Contains(err.Error(), names.Display("PILOT_MAX_WORKER_DEADLINE_S")) {
			t.Errorf("%+v: %v", tg, err)
		}
	}
}

// 059 part 2 (T008): an item's Budget/Deadline within the target's maximums.
func TestApplyItem(t *testing.T) {
	base := Budget{Worker: Role{CPU: "2", Memory: "2Gi", DeadlineS: 1200, SoftMarginS: SoftMarginS}, Raised: []string{}, Source: "catalog:node24"}
	maxed := config.Target{MaxSpendCapUSD: 5, MaxWorkerDeadlineS: 5400}

	b, code, _ := ApplyItem(base, 0, 0, config.Target{}, 1)
	if code != "" || b.SpendCapUSD != 1 || b.SpendSource != "default" || b.DeadlineSource != "default" || b.Worker.DeadlineS != 1200 ||
		b.MaxSpendCapUSD != 1 || b.MaxDeadlineS != 1200 || b.MaxSpendSource != "default" || b.MaxDeadlineSource != "default" || b.ItemChoice() {
		t.Fatalf("no lines: %+v %s", b, code)
	}
	if b, code, _ = ApplyItem(base, 0, 3600, maxed, 1); code != "" || b.Worker.DeadlineS != 3600 || b.DeadlineSource != "item" || b.SpendSource != "default" || !b.ItemChoice() {
		t.Fatalf("deadline only: %+v %s", b, code)
	}
	if b.Worker.SoftDeadlineS() != 3600-SoftMarginS || b.MaxSpendSource != "target" || b.MaxDeadlineS != 5400 {
		t.Fatalf("soft deadline and maximums: %+v", b)
	}
	if b, code, _ = ApplyItem(base, 3, 0, maxed, 1); code != "" || b.SpendCapUSD != 3 || b.SpendSource != "item" {
		t.Fatalf("budget within max: %+v %s", b, code)
	}
	if b, code, _ = ApplyItem(base, 0.5, 0, config.Target{}, 1); code != "" || b.SpendCapUSD != 0.5 {
		t.Fatalf("lower without a maximum: %+v %s", b, code)
	}
	if base.Worker.DeadlineS != 1200 || base.SpendCapUSD != 0 {
		t.Fatalf("ApplyItem must not change its input: %+v", base)
	}
	for name, c := range map[string]struct {
		spend    float64
		deadline int
		tg       config.Target
		want     []string
	}{
		"spend, no max":    {3, 0, config.Target{}, []string{"$1.00", "the default", "FORGE_MAX_SPEND_CAP_USD"}},
		"spend over max":   {8, 0, maxed, []string{"$5.00", "target maximum"}},
		"deadline, no max": {0, 3600, config.Target{}, []string{"20 min", "the default", "FORGE_MAX_WORKER_DEADLINE_S"}},
		"deadline over":    {0, 7200, maxed, []string{"90 min", "target maximum"}},
	} {
		_, code, detail := ApplyItem(base, c.spend, c.deadline, c.tg, 1)
		if code != "ITEM_BUDGET_OVER_MAX" {
			t.Errorf("%s: code %q", name, code)
		}
		for _, w := range c.want {
			if !strings.Contains(detail, w) {
				t.Errorf("%s: %q lacks %q", name, detail, w)
			}
		}
	}
	// A spend maximum below forge.env's default is the profile's error, not the item's.
	if _, code, detail := ApplyItem(base, 0, 0, config.Target{MaxSpendCapUSD: 0.5}, 1); code != "TARGET_INVALID" || !strings.Contains(detail, "FORGE_MAX_SPEND_CAP_USD") {
		t.Fatalf("max below default: %s %s", code, detail)
	}
}

// 030 T004 (Phase 3): the grader, prefetch and author roles, raised by the profile; the prefetch
// mirrors the grader (FR-004).
func TestResolveGraderAndAuthorBudget(t *testing.T) {
	tc := catalog(t)["node24"]
	b := Resolve(tc, "node24", config.Target{Toolchain: "node24"})
	if b.Grader != (Role{CPU: "2", Memory: "2Gi", DeadlineS: 900, CommandTimeoutS: 600}) || !b.HasGrader() {
		t.Fatalf("grader defaults: %+v", b.Grader)
	}
	if b.Prefetch != (Role{CPU: "2", Memory: "2Gi", DeadlineS: 900}) || b.Author != (Role{CPU: "2", Memory: "2Gi", DeadlineS: 1200}) {
		t.Fatalf("prefetch/author defaults: %+v %+v", b.Prefetch, b.Author)
	}
	b = Resolve(tc, "node24", config.Target{Toolchain: "node24", GraderCPU: "4", GraderMemory: "4Gi", GraderDeadlineS: 1800,
		CommandTimeoutS: 1200, AuthorCPU: "3", AuthorMemory: "3Gi", AuthorDeadlineS: 1800})
	if b.Grader != (Role{CPU: "4", Memory: "4Gi", DeadlineS: 1800, CommandTimeoutS: 1200}) {
		t.Fatalf("grader raised: %+v", b.Grader)
	}
	if b.Prefetch != (Role{CPU: "4", Memory: "4Gi", DeadlineS: 1800}) {
		t.Fatalf("the prefetch mirrors the grader: %+v", b.Prefetch)
	}
	if b.Author != (Role{CPU: "3", Memory: "3Gi", DeadlineS: 1800}) {
		t.Fatalf("author raised: %+v", b.Author)
	}
	want := "FORGE_GRADER_CPU,FORGE_GRADER_MEMORY,FORGE_GRADER_DEADLINE_S,FORGE_COMMAND_TIMEOUT_S,FORGE_AUTHOR_CPU,FORGE_AUTHOR_MEMORY,FORGE_AUTHOR_DEADLINE_S"
	if strings.Join(b.Raised, ",") != want {
		t.Fatalf("raised keys: %v", b.Raised)
	}
	// A toolchain without a grader block (the python test toolchain) keeps today's fallback.
	if g := Resolve(Toolchain{}, "python", config.Target{}).Grader; g != DefaultGrader {
		t.Fatalf("fallback: %+v", g)
	}
	// An operator-supplied toolchain gets operatorDefaults' floors.
	var op Catalog
	if got, _ := op.For(config.Target{ToolchainImage: "x"}); Resolve(got, "mine", config.Target{}).Grader.CommandTimeoutS != 600 ||
		AuthorDefaults(got).CPU != "2" {
		t.Fatalf("operator defaults: %+v", got)
	}
}

func TestCheckTargetGraderAndAuthorFloors(t *testing.T) {
	c := catalog(t)
	lock := map[string]string{"TOOLCHAIN_NODE24_IMAGE": "r/x@sha256:" + strings.Repeat("b", 64)}
	ok := config.Target{Name: "g", Toolchain: "node24", GraderCPU: "3", CommandTimeoutS: 900, AuthorCPU: "2500m", AuthorMemory: "4Gi", AuthorDeadlineS: 2400}
	if err := CheckTarget(c, lock, ok); err != nil {
		t.Fatal(err)
	}
	for key, tg := range map[string]config.Target{
		"PILOT_GRADER_CPU":        {Name: "g", Toolchain: "node24", GraderCPU: "1"},
		"PILOT_GRADER_MEMORY":     {Name: "g", Toolchain: "node24", GraderMemory: "1Gi"},
		"PILOT_GRADER_DEADLINE_S": {Name: "g", Toolchain: "node24", GraderDeadlineS: 300},
		"PILOT_COMMAND_TIMEOUT_S": {Name: "g", Toolchain: "node24", CommandTimeoutS: 120},
		"PILOT_AUTHOR_CPU":        {Name: "g", Toolchain: "node24", AuthorCPU: "1"},
		"PILOT_AUTHOR_MEMORY":     {Name: "g", Toolchain: "node24", AuthorMemory: "1Gi"},
		"PILOT_AUTHOR_DEADLINE_S": {Name: "g", Toolchain: "node24", AuthorDeadlineS: 600},
	} {
		err := CheckTarget(c, lock, tg)
		if err == nil || !strings.Contains(err.Error(), names.Display(key)) || !strings.Contains(err.Error(), "may only raise") {
			t.Errorf("%s: %v", key, err)
		}
	}
	// contracts/profile-keys.md: a command timeout above the resolved grader deadline.
	err := CheckTarget(c, lock, config.Target{Name: "g", Toolchain: "node24", CommandTimeoutS: 1000})
	if err == nil || !strings.Contains(err.Error(), "exceeds the grader deadline (900 s)") {
		t.Errorf("timeout > deadline: %v", err)
	}
	if err := CheckTarget(c, lock, config.Target{Name: "g", Toolchain: "node24", CommandTimeoutS: 1000, GraderDeadlineS: 1200}); err != nil {
		t.Errorf("a raised deadline makes room: %v", err)
	}
}

// 030 T031: the mode approval lists each role's budget and marks raised values; with no raises it
// says the catalog budget is used.
func TestRolesLine(t *testing.T) {
	b := Budget{Worker: Role{CPU: "2", Memory: "2Gi", DeadlineS: 1200}, Grader: Role{CPU: "3", Memory: "4Gi", DeadlineS: 600, CommandTimeoutS: 300},
		Prefetch: Role{CPU: "3", Memory: "4Gi", DeadlineS: 600}, Author: Role{CPU: "2", Memory: "2Gi", DeadlineS: 1200},
		Raised: []string{"FORGE_GRADER_CPU", "FORGE_GRADER_MEMORY"}}
	want := "roles: worker 2 CPU / 2Gi / 1200 s; grader 3* CPU / 4Gi* / 600 s, commands 300 s; prefetch 3* CPU / 4Gi* / 600 s; author 2 CPU / 2Gi / 1200 s (* raised by the profile: FORGE_GRADER_CPU, FORGE_GRADER_MEMORY)"
	if got := b.RolesLine(); got != want {
		t.Fatalf("\n got %s\nwant %s", got, want)
	}
	b.Raised = nil
	if got := b.RolesLine(); !strings.HasSuffix(got, "(catalog budget)") || strings.Contains(got, "*") {
		t.Fatal(got)
	}
}

// CodeRabbit, PR #367: an equivalent quantity is not a raise.
func TestRaisedQ(t *testing.T) {
	for _, c := range []struct {
		v, def string
		want   bool
	}{{"2000m", "2", false}, {"2048Mi", "2Gi", false}, {"2", "2", false}, {"", "2", false}, {"3", "2", true}, {"2500m", "2", true}, {"4Gi", "2Gi", true}} {
		if got := raisedQ(c.v, c.def); got != c.want {
			t.Errorf("raisedQ(%q, %q) = %v", c.v, c.def, got)
		}
	}
}
