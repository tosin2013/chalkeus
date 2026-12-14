package pipeline

import (
	"fmt"

	"github.com/tosin2013/chalkeus/internal/evidence"
	"github.com/tosin2013/chalkeus/internal/retryfeedback"
)

// retryFeedback reports whether a retry's prompt gets the previous attempt's summary (051): the
// target's FORGE_RETRY_FEEDBACK when the run started (on unless the target turned it off), kept in
// run.json so a resumed run keeps it. The fixture pilot has no target and is on.
func (p *P) retryFeedback(run *evidence.Run) bool {
	if v, ok := run.State["retry_feedback"].(string); ok {
		return v != "off"
	}
	v := "on"
	if p.Target.RetryFeedback == "off" {
		v = "off"
	}
	run.State["retry_feedback"] = v
	_ = run.Save()
	return v == "on"
}

// retryLimits is the attempt budget for the summary's "Ended" line: the confirmed mode's caps and
// deadline, and the worker's memory budget (030).
func (p *P) retryLimits(run *evidence.Run) retryfeedback.Limits {
	mode, _ := run.State["mode"].(map[string]any)
	lim := retryfeedback.Limits{DeadlineS: asInt(mode["worker_deadline_s"]), TokenCap: asInt(mode["token_cap"])}
	if f, ok := mode["spend_cap_usd"].(float64); ok {
		lim.SpendCapUSD = f
	}
	if p.budget != nil {
		lim.Memory = p.budget.Worker.Memory
	}
	return lim
}

// previousAttempt builds (or, on a resumed run, reads back) the summary of attempt prev of task,
// keeps it in that attempt's evidence, and returns the lines the retry pause shows. On any error
// it records nothing: the next prompt then has no section (fail closed, plan Principle II).
func (p *P) previousAttempt(run *evidence.Run, task string, prev int) string {
	if prev < 1 {
		return ""
	}
	if !p.retryFeedback(run) {
		return "Retry feedback is off for this target (FORGE_RETRY_FEEDBACK=off): the next attempt gets the same prompt."
	}
	dir, err := run.AttemptDir(task, prev)
	if err != nil {
		return "Retry feedback withheld: " + err.Error()
	}
	s, ok := retryfeedback.ReadFiles(dir)
	if !ok {
		f, err := retryfeedback.LoadFilter(run.Dir, run.State)
		if err != nil {
			return "Retry feedback withheld: " + err.Error()
		}
		if s, err = retryfeedback.Build(dir, task, prev, f, p.retryLimits(run)); err != nil {
			return "Retry feedback withheld: " + err.Error()
		}
		if err := retryfeedback.WriteFiles(dir, s); err != nil {
			return "Retry feedback withheld: " + err.Error()
		}
		_ = run.Event("retry", task, prev, "retry_feedback_recorded", fmt.Sprintf("sha256=%s withheld_lines=%d", s.SHA256, s.WithheldLines))
	}
	return "The next attempt will be told:\n" + s.Text
}
