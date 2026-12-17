package cli

import (
	"context"
	"strings"
	"testing"

	"github.com/tosin2013/chalkeus/internal/config"
	"github.com/tosin2013/chalkeus/internal/doctor"
	"github.com/tosin2013/chalkeus/internal/readiness"
)

// 041 US1: doctor's author-model row without a network call: information while drafts use the
// worker's model, a failure for a model from another provider.
func TestDoctorAuthorModel(t *testing.T) {
	cfg := &config.Config{Values: map[string]string{"PILOT_MODEL": "opencode-go/beam-free"}}
	var r doctor.Report
	doctorAuthorModel(context.Background(), &r, cfg, config.Target{})
	if len(r.Rows) != 1 || r.Rows[0].Status != doctor.Info || !strings.Contains(r.Rows[0].Detail, "worker's model opencode-go/beam-free") {
		t.Fatalf("%+v", r.Rows)
	}
	r = doctor.Report{}
	doctorAuthorModel(context.Background(), &r, cfg, config.Target{AuthorModel: "openai/gpt"})
	if len(r.Rows) != 1 || r.Rows[0].Status != doctor.Fail || !strings.Contains(r.Rows[0].Detail, "openai/gpt") {
		t.Fatalf("%+v", r.Rows)
	}
}

// 057: the reference model row fails only when the watcher would build with a refused model.
func TestDoctorReferenceRows(t *testing.T) {
	cfg := &config.Config{Values: map[string]string{"PILOT_MODEL": "opencode-go/a"}}
	same := config.Target{ReferenceModel: "opencode-go/a"}
	var r doctor.Report
	doctorReferenceModel(&r, cfg, same)
	if r.Rows[0].Status != doctor.Info || !strings.Contains(r.Rows[0].Detail, "REFERENCE_MODEL_SAME") {
		t.Fatalf("%+v", r.Rows)
	}
	same.ReferenceAuto = "on"
	r = doctor.Report{}
	doctorReferenceModel(&r, cfg, same)
	if r.Rows[0].Status != doctor.Fail {
		t.Fatalf("auto on with the workers' model: %+v", r.Rows)
	}
	r = doctor.Report{} // a model the provider config doesn't know (the rule itself: config tests)
	doctorReferenceModel(&r, cfg, config.Target{ReferenceModel: "opencode-go/b", ReferenceAuto: "on"})
	if r.Rows[0].Status != doctor.Fail || !strings.Contains(r.Rows[0].Detail, "MODEL_PROVIDER") {
		t.Fatalf("%+v", r.Rows)
	}
	for _, c := range []struct {
		res  readiness.Result
		want string
	}{
		{readiness.Result{ProofNone: true}, "reference: none"},
		{readiness.Result{HiddenFiles: 2, References: []readiness.Reference{{}}}, "proven reference"},
		{readiness.Result{}, "no hidden tests merged"},
		{readiness.Result{HiddenFiles: 2}, "can build one"},
	} {
		r = doctor.Report{}
		doctorReferenceNeed(&r, c.res, 0, 5)
		if !strings.Contains(r.Rows[0].Detail, c.want) {
			t.Errorf("%+v: %s", c.res, r.Rows[0].Detail)
		}
	}
}
