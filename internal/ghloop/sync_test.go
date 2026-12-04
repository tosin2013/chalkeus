package ghloop

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/tosin2013/chalkeus/internal/evidence"
	"github.com/tosin2013/chalkeus/internal/pyrepr"
)

// Cases ported from the former Python pilot's tests/test_ghsync.py (004 US1: roadmap -> item issues, labels,
// checklists; idempotent sync; drift).

const docJSON = `{"items": [
 {"id": "001", "title": "Slug function", "status": "planned", "active": true, "description": "A slugify.",
  "outcome": "It works.", "spec_dir": "specs/001-slugify", "tasks": {"source": "specs/001-slugify/tasks.md"}},
 {"id": "002", "title": "Unique slugs", "status": "planned", "active": true, "description": "Unique.",
  "outcome": "No collisions.", "spec_dir": "specs/002-unique-slug", "tasks": {"source": "specs/002-unique-slug/tasks.md"}},
 {"id": "000", "title": "Old", "status": "abandoned", "active": false}]}`

func doc(t *testing.T, over map[string]any) map[string]any {
	t.Helper()
	var d map[string]any
	if err := evidence.Decode([]byte(docJSON), &d); err != nil {
		t.Fatal(err)
	}
	for k, v := range over {
		d["items"].([]any)[0].(map[string]any)[k] = v
	}
	return d
}

func texts() map[string]*string {
	s := "# Tasks\n\n- [x] T001 Implement slugify\n- [ ] T002 Export it\nnot a task\n"
	return map[string]*string{"001": &s, "002": nil}
}

func snap(t *testing.T) func() (map[string]any, map[string]*string, error) {
	return func() (map[string]any, map[string]*string, error) { return doc(t, nil), texts(), nil }
}

func TestBodyHasMarkerStatusAndChecklist(t *testing.T) {
	d := DesiredState(doc(t, nil), texts())
	if len(d) != 3 || d[0].Item != "001" || d[1].Item != "002" || d[0].Historical || d[1].Historical {
		t.Fatalf("active items first, in roadmap order: %+v", d)
	}
	if !d[2].Historical || d[2].Item != "000" || d[2].Label != "status:abandoned" {
		t.Fatalf("inactive items are marked historical: %+v", d[2])
	}
	b := d[0].Body
	for _, want := range []string{"status `planned`", "- [x] T001 Implement slugify", "- [ ] T002 Export it"} {
		if !strings.Contains(b, want) {
			t.Errorf("body lacks %q", want)
		}
	}
	if !strings.HasPrefix(b, "<!-- chalkeus:item=001 -->") || strings.Contains(b, "not a task") {
		t.Errorf("body: %q", b)
	}
	if d[0].Label != "status:planned" || strings.Contains(d[1].Body, "### Tasks") {
		t.Errorf("label %q / body2 %q", d[0].Label, d[1].Body)
	}
}

// The exact body the reference writes (ghsync.issue_body), so a switch of implementation does
// not rewrite every issue.
func TestBodyMatchesReference(t *testing.T) {
	got := DesiredState(doc(t, nil), texts())[0].Body
	want := "<!-- chalkeus:item=001 -->\n**001 — Slug function** · status `planned` · spec `specs/001-slugify`\n\nA slugify.\n\n" +
		"**Outcome:** It works.\n\n### Tasks (from specs/001-slugify/tasks.md)\n- [x] T001 Implement slugify\n- [ ] T002 Export it\n\n" +
		"_Generated from the roadmap by Chalkeus. Edits here are overwritten by `./chalkeus forge github sync`._\n"
	if got != want {
		t.Fatalf("got\n%q\nwant\n%q", got, want)
	}
}

func TestUnknownStatusMapsToUndecided(t *testing.T) {
	d := doc(t, map[string]any{"status": "done"})
	if l := DesiredState(d, nil)[0].Label; l != "status:undecided" {
		t.Fatal(l)
	}
}

func TestIssuesMatchedByMarkerNotTitle(t *testing.T) {
	issues := []Issue{{Number: 5, Title: "001 — Slug function", Body: "no marker", State: "open"}}
	n := 0
	for _, op := range PlanOps(DesiredState(doc(t, nil), texts()), issues, nil) {
		if op.Kind == "create-issue" {
			n++
		}
	}
	if n != 2 {
		t.Fatal(n)
	}
}

func TestFirstSyncCreatesIssuesAndLabels(t *testing.T) {
	f := newFake("pub-bot", nil)
	l := f.loop()
	l.Snapshot = snap(t)
	s, err := l.Sync(nil)
	if err != nil {
		t.Fatal(err)
	}
	if s.Created != 2 || s.Changed != 0 || pyrepr.Value(s.Issues) != "{'001': 1, '002': 2}" {
		t.Fatalf("%+v %s", s, pyrepr.Value(s.Issues))
	}
	if !f.labels["status:verified"] {
		t.Error("labels not ensured")
	}
	for _, i := range f.issues {
		if !reflect.DeepEqual(i.Labels, []string{"status:planned"}) {
			t.Errorf("labels %v", i.Labels)
		}
	}
}

func TestSecondSyncIsANoOp(t *testing.T) {
	f := newFake("pub-bot", nil)
	l := f.loop()
	l.Snapshot = snap(t)
	_, _ = l.Sync(nil)
	n := len(f.ops)
	s, _ := l.Sync(nil)
	if s.Created != 0 || s.Changed != 0 || len(f.ops) != n {
		t.Fatalf("%+v ops %d -> %d", s, n, len(f.ops))
	}
}

func TestHandEditedLabelRestoredOtherLabelsKept(t *testing.T) {
	f := newFake("pub-bot", nil)
	l := f.loop()
	l.Snapshot = snap(t)
	_, _ = l.Sync(nil)
	f.issues[0].Labels = []string{"status:verified", "good first issue"}
	if rep := DriftReport(DesiredState(doc(t, nil), texts()), f.issues, nil, nil); rep[0].Get("kind") != "label_mismatch" {
		t.Fatal(rep)
	}
	s, _ := l.Sync(nil)
	got := append([]string(nil), f.issues[0].Labels...)
	sort.Strings(got)
	if s.Changed != 1 || !reflect.DeepEqual(got, []string{"good first issue", "status:planned"}) {
		t.Fatalf("%+v %v", s, got)
	}
}

func TestSyncNeverClosesOrDeletes(t *testing.T) {
	f := newFake("pub-bot", nil)
	l := f.loop()
	l.Snapshot = snap(t)
	_, _ = l.Sync(nil)
	f.issues = append(f.issues, Issue{Number: 99, Title: "x", Body: "<!-- specfoundry:item=777 -->", State: "open"})
	_, _ = l.Sync(nil)
	if f.count("close-issue") != 0 {
		t.Fatal("closed an issue")
	}
}

func TestSyncGitHubErrorFails(t *testing.T) {
	f := newFake("pub-bot", nil)
	f.fail = "read"
	l := f.loop()
	l.Snapshot = snap(t)
	if _, err := l.Sync(nil); err == nil {
		t.Fatal("no error")
	}
}

func testRun(t *testing.T, id string, state map[string]any) *evidence.Run {
	t.Helper()
	dir := filepath.Join(t.TempDir(), id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if state == nil {
		state = map[string]any{}
	}
	state["run_id"] = id
	raw, _ := json.Marshal(state)
	if err := os.WriteFile(filepath.Join(dir, "run.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := evidence.OpenRun(dir)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestSyncRecordsEvidenceWithRun(t *testing.T) {
	f := newFake("pub-bot", nil)
	l := f.loop()
	l.Snapshot = snap(t)
	run := testRun(t, "20261116T101500Z", nil)
	if _, err := l.Sync(run); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(run.Dir, "github", "issues.json"))
	var got map[string]any
	_ = json.Unmarshal(raw, &got)
	if !reflect.DeepEqual(got["issues"], map[string]any{"001": 1.0, "002": 2.0}) {
		t.Fatal(got)
	}
	ev, _ := run.Events()
	if len(ev) != 1 || ev[0]["event"] != "github_sync" || ev[0]["detail"] != "created=2 changed=0" {
		t.Fatal(ev)
	}
	if IssueFor(run, "A") != 1 || IssueFor(run, "B") != 2 {
		t.Fatal("IssueFor")
	}
}

func driftIssues(state1, label1 string) []Issue {
	return []Issue{{Number: 1, Body: "<!-- specfoundry:item=001 -->", Labels: []string{label1}, State: state1},
		{Number: 2, Body: "<!-- specfoundry:item=002 -->", Labels: []string{"status:planned"}, State: "open"}}
}

func kinds(rep []pyrepr.OrderedMap) []string {
	var out []string
	for _, r := range rep {
		out = append(out, r.Get("kind").(string))
	}
	sort.Strings(out)
	return out
}

func TestDrift(t *testing.T) {
	d := DesiredState(doc(t, nil), texts())
	if rep := DriftReport(d, driftIssues("open", "status:planned"), nil, nil); len(rep) != 0 {
		t.Fatal(rep)
	}
	iss := append(driftIssues("open", "status:planned")[:1],
		Issue{Number: 3, Body: "<!-- specfoundry:item=009 -->", State: "open"},
		Issue{Number: 4, Body: "<!-- specfoundry:item=001 -->", State: "open"})
	if k := kinds(DriftReport(d, iss, nil, nil)); !reflect.DeepEqual(k, []string{"duplicate_issue", "missing_issue", "orphan_issue"}) {
		t.Fatal(k)
	}
	ver := DesiredState(doc(t, map[string]any{"status": "verified"}), texts())
	if k := kinds(DriftReport(ver, driftIssues("open", "status:verified"), nil, nil)); !reflect.DeepEqual(k, []string{"open_but_verified"}) {
		t.Fatal(k)
	}
	if k := kinds(DriftReport(d, driftIssues("closed", "status:planned"), nil, nil)); !reflect.DeepEqual(k, []string{"closed_but_not_verified"}) {
		t.Fatal(k)
	}
}

func TestDriftReprMatchesReference(t *testing.T) {
	d := DesiredState(doc(t, nil), texts())
	rep := DriftReport(d, driftIssues("open", "status:verified"), nil, nil)
	want := "[{'kind': 'label_mismatch', 'item': '001', 'issue': 1, 'want': 'status:planned', 'have': ['status:verified']}]"
	if got := pyrepr.Value(rep); got != want {
		t.Fatalf("got %s", got)
	}
	if got := pyrepr.SortedJSON(rep[0].Values); got != `{"have": ["status:verified"], "issue": 1, "item": "001", "kind": "label_mismatch", "want": "status:planned"}` {
		t.Fatalf("json %s", got)
	}
}

func TestTaskPRMustCloseItsIssue(t *testing.T) {
	d := DesiredState(doc(t, nil), texts())
	prs := []map[string]any{{"task": "A", "number": json.Number("7"), "kind": "task", "closes": nil},
		{"task": "A", "number": json.Number("8"), "kind": "status"}}
	nums := map[string]any{"001": json.Number("1")}
	if k := kinds(DriftReport(d, driftIssues("open", "status:planned"), prs, nums)); !reflect.DeepEqual(k, []string{"pr_without_closes"}) {
		t.Fatal(k)
	}
	prs[0]["closes"] = json.Number("1")
	if rep := DriftReport(d, driftIssues("open", "status:planned"), prs, nums); len(rep) != 0 {
		t.Fatal(rep)
	}
}

// 014: an item run's task label is the item id, for both the PR-closes drift check and IssueFor.
func TestItemRunMapsByItemID(t *testing.T) {
	d := DesiredState(doc(t, nil), texts())
	prs := []map[string]any{{"task": "002", "number": json.Number("9"), "kind": "task", "closes": nil}}
	nums := map[string]any{"002": json.Number("2")}
	if k := kinds(DriftReport(d, driftIssues("open", "status:planned"), prs, nums)); !reflect.DeepEqual(k, []string{"pr_without_closes"}) {
		t.Fatal(k)
	}
	run := testRun(t, "20261117T101500Z", map[string]any{"kind": "item", "item": "002"})
	_ = os.MkdirAll(filepath.Join(run.Dir, "github"), 0o755)
	_ = os.WriteFile(filepath.Join(run.Dir, "github", "issues.json"), []byte(`{"issues": {"001": 1, "002": 2}}`), 0o644)
	if IssueFor(run, "002") != 2 {
		t.Fatal("IssueFor by item id")
	}
}

// 027: issues synced before the rename carry the old marker and are still matched to their item.
func TestOldItemMarkerStillMatches(t *testing.T) {
	idx, _ := ByItem([]Issue{{Number: 7, Body: "<!-- specfoundry:item=001 -->\nold", State: "open"},
		{Number: 8, Body: "<!-- chalkeus:item=002 -->\nnew", State: "open"}})
	got := map[string]int{}
	for _, i := range idx {
		got[i.Item] = i.Issue.Number
	}
	if got["001"] != 7 || got["002"] != 8 {
		t.Fatalf("%+v", idx)
	}
}

// #264: an item the roadmap abandons after its issue exists gets its status label and body
// brought up to date; sync still creates no issue for a historical item and never closes one.
func TestHistoricalItemIssueKeptInStepNeverCreatedOrClosed(t *testing.T) {
	f := newFake("pub-bot", nil)
	l := f.loop()
	l.Snapshot = snap(t)
	if s, err := l.Sync(nil); err != nil || s.Created != 2 {
		t.Fatalf("%+v %v (no issue for the already-historical 000)", s, err)
	}
	l.Snapshot = func() (map[string]any, map[string]*string, error) {
		return doc(t, map[string]any{"status": "abandoned", "active": false, "superseded_by": nil}), texts(), nil
	}
	s, err := l.Sync(nil)
	if err != nil || s.Created != 0 || s.Changed != 1 {
		t.Fatalf("%+v %v", s, err)
	}
	var got Issue
	for _, i := range f.issues {
		if i.Number == 1 {
			got = i
		}
	}
	if !reflect.DeepEqual(got.Labels, []string{"status:abandoned"}) || got.State == "closed" {
		t.Fatalf("labels %v state %q", got.Labels, got.State)
	}
	for _, want := range []string{"status `abandoned`", "**No longer on the roadmap:** this item is `abandoned`", "close this one when you agree"} {
		if !strings.Contains(got.Body, want) {
			t.Errorf("body lacks %q:\n%s", want, got.Body)
		}
	}
	if s, _ := l.Sync(nil); s.Created != 0 || s.Changed != 0 {
		t.Fatalf("not idempotent: %+v", s)
	}
}

func TestHistoricalNoteNamesTheReplacement(t *testing.T) {
	d := DesiredState(doc(t, map[string]any{
		"status": "verified", "active": false, "superseded_by": "031",
		"supersession": map[string]any{"valid": true},
	}), texts())
	if !d[0].Historical || !strings.Contains(d[0].Body, "this item is `verified`, superseded by 031.") {
		t.Fatal(d[0].Body)
	}
}

func TestDeferredItemUsesNormalIssueSyncAndDrift(t *testing.T) {
	f := newFake("pub-bot", nil)
	l := f.loop()
	l.Snapshot = func() (map[string]any, map[string]*string, error) {
		return doc(t, map[string]any{"status": "deferred", "active": false, "superseded_by": nil}), texts(), nil
	}
	s, err := l.Sync(nil)
	if err != nil || s.Created != 2 {
		t.Fatalf("expected issues for the deferred and planned items: %+v, %v", s, err)
	}
	for i := range f.issues {
		issue := &f.issues[i]
		if !strings.HasPrefix(issue.Body, "<!-- chalkeus:item=001 -->") {
			continue
		}
		if !reflect.DeepEqual(issue.Labels, []string{"status:deferred"}) ||
			!strings.Contains(issue.Body, "status `deferred`") ||
			!strings.Contains(issue.Body, "- [x] T001 Implement slugify") ||
			strings.Contains(issue.Body, "No longer on the roadmap") {
			t.Fatalf("unexpected deferred issue: %+v", issue)
		}
		rep, err := l.Drift(nil)
		if err != nil || len(rep) != 0 {
			t.Fatalf("open deferred issue: %v, %v", rep, err)
		}
		issue.State = "closed"
		rep, err = l.Drift(nil)
		if k := kinds(rep); err != nil || !reflect.DeepEqual(k, []string{"closed_but_not_verified"}) {
			t.Fatalf("closed deferred issue: %v, %v", k, err)
		}
		return
	}
	t.Fatal("deferred issue not found")
}

func TestDeferredItemWithInvalidReplacementIsNotHistorical(t *testing.T) {
	d := DesiredState(doc(t, map[string]any{
		"status": "deferred", "active": false, "superseded_by": "999",
		"supersession": map[string]any{"valid": false},
	}), texts())
	if d[0].Historical {
		t.Fatalf("invalid replacement made a deferred item historical: %+v", d[0])
	}
}

func TestDriftHistoricalItemOpen(t *testing.T) {
	d := DesiredState(doc(t, map[string]any{"status": "abandoned", "active": false}), texts())
	if k := kinds(DriftReport(d, driftIssues("open", "status:abandoned"), nil, nil)); !reflect.DeepEqual(k, []string{"historical_item_open"}) {
		t.Fatal(k)
	}
	if k := kinds(DriftReport(d, driftIssues("open", "status:planned"), nil, nil)); !reflect.DeepEqual(k, []string{"historical_item_open", "label_mismatch"}) {
		t.Fatal(k)
	}
	if rep := DriftReport(d, driftIssues("closed", "status:abandoned"), nil, nil); len(rep) != 0 {
		t.Fatal(rep)
	}
}
