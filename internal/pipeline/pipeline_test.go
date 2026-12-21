package pipeline

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tosin2013/chalkeus/internal/config"
	"github.com/tosin2013/chalkeus/internal/decisions"
	"github.com/tosin2013/chalkeus/internal/evidence"
	"github.com/tosin2013/chalkeus/internal/paths"
)

func newP(t *testing.T) (*P, *evidence.Run, *bytes.Buffer) {
	t.Helper()
	d := filepath.Join(t.TempDir(), "20990101T000000Z")
	_ = os.MkdirAll(d, 0o755)
	r := &evidence.Run{Dir: d, ID: filepath.Base(d), State: map[string]any{"run_id": filepath.Base(d), "state": "in-progress", "impl": "go"}}
	_ = r.Save()
	v, _ := config.ValidateValues(map[string]string{"PILOT_FIXTURE_REPO": "o/x-pilot-fixture", "PILOT_MODEL": "p/m", "PILOT_MODEL_EGRESS_HOSTS": "h"})
	var out bytes.Buffer
	decisions.HasTTY = func() bool { return false }
	return &P{L: paths.At(t.TempDir()), Cfg: &config.Config{Values: v}, Out: &out}, r, &out
}

func TestNoTerminalPausesInsteadOfFailing(t *testing.T) {
	p, r, out := newP(t)
	if code := p.modeNotConfirmed(r, "none"); code != ExitDeclined || r.State["state"] != "paused(awaiting-mode)" {
		t.Fatalf("%d %v", code, r.State["state"])
	}
	if !strings.Contains(out.String(), "paused: mode not confirmed. no terminal: approve with `./chalkeus forge approve --run") {
		t.Fatalf("%q", out.String())
	}
}

func TestExplicitNoOnTerminalFails(t *testing.T) {
	p, r, _ := newP(t)
	p.modeNotConfirmed(r, "tty")
	if r.State["state"] != "failed" || r.State["reason"] != "MODE_NOT_CONFIRMED" {
		t.Fatalf("%v", r.State)
	}
}

func TestModeJSONLikePython(t *testing.T) {
	p, _, _ := newP(t)
	if got := modeJSON(p.ModeOf()); got != `{"name": "step-by-step", "retry_limit": 2, "spend_cap_usd": 1.0, "token_cap": 2000000, "worker_deadline_s": 1200}` {
		t.Fatalf("%s", got)
	}
}

func TestConfirmModeHeadlessRecordsNone(t *testing.T) {
	p, r, out := newP(t)
	ok, ch := p.confirmMode(r)
	if ok || ch != "none" || !strings.Contains(out.String(), "Run mode for this pilot: {\"name\": \"step-by-step\"") {
		t.Fatalf("%v %s %q", ok, ch, out.String())
	}
	ev, _ := r.Events()
	last := ev[len(ev)-1]
	if last["event"] != "mode_declined" {
		t.Fatalf("%v", last)
	}
}

// 030 T030 (contracts/capacity.md): an unschedulable pod stops the run with CAPACITY_UNSCHEDULABLE
// and a capacity_stop event naming the role, the wait and the scheduler's reason.
func TestCapacityStop(t *testing.T) {
	p, r, out := newP(t)
	if code := p.capacityStop(r, "grader", "0/1 nodes are available: 1 Insufficient cpu."); code != ExitFail || r.State["state"] != StoppedForCapacity || r.State["reason"] != "CAPACITY_UNSCHEDULABLE" {
		t.Fatalf("%d %v %v", code, r.State["state"], r.State["reason"])
	}
	if !strings.Contains(out.String(), "stopped: CAPACITY_UNSCHEDULABLE: grader pod waited 120 s: 0/1 nodes are available: 1 Insufficient cpu.") {
		t.Fatalf("%q", out.String())
	}
	ev, _ := r.Events()
	if st, _ := r.State["stopped"].(map[string]any); st["role"] != "grader" || st["waited_s"] != 120 {
		t.Fatalf("%v", r.State["stopped"])
	}
	if len(ev) == 0 || ev[0]["event"] != "capacity_stop" || ev[0]["detail"] != "grader pod waited 120 s: 0/1 nodes are available: 1 Insufficient cpu." {
		t.Fatalf("%v", ev)
	}
}
