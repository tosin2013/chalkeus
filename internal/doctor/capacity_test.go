package doctor

import (
	"errors"
	"strings"
	"testing"

	"github.com/tosin2013/chalkeus/internal/images"
)

// fakeLister serves fixed lists per resource; err makes that resource unreadable.
type fakeLister struct {
	lists map[string][]map[string]any
	err   map[string]error
}

func (f fakeLister) List(ns, res, sel string) ([]map[string]any, error) {
	if e := f.err[res]; e != nil {
		return nil, e
	}
	return f.lists[res], nil
}

func node(name, cpu, mem string) map[string]any {
	return map[string]any{"metadata": map[string]any{"name": name},
		"status": map[string]any{"allocatable": map[string]any{"cpu": cpu, "memory": mem}}, "spec": map[string]any{}}
}

func pod(ns, nodeName, cpu, mem string) map[string]any {
	return map[string]any{"metadata": map[string]any{"namespace": ns}, "status": map[string]any{"phase": "Running"},
		"spec": map[string]any{"nodeName": nodeName, "containers": []any{map[string]any{"resources": map[string]any{
			"requests": map[string]any{"cpu": cpu, "memory": mem}}}}}}
}

var floors = images.Budget{Worker: images.Role{CPU: "2", Memory: "2Gi"}, Grader: images.Role{CPU: "2", Memory: "2Gi"}}

func roles(graderCPU, graderMem string) []CapRole {
	b := images.Budget{Worker: images.Role{CPU: "2", Memory: "2Gi", DeadlineS: 1200}, Grader: images.Role{CPU: graderCPU, Memory: graderMem, DeadlineS: 900}}
	return Roles(b, floors, "worker", "grader")
}

// 030 T024 (contracts/capacity.md): the message shapes, verbatim.
func TestCapacityPass(t *testing.T) {
	l := fakeLister{lists: map[string][]map[string]any{
		"nodes": {node("chalkeus-control-plane", "8", "12Gi")},
		"pods":  {pod("pilot-egress-a", "chalkeus-control-plane", "1500m", "819Mi"), pod("kube-system", "chalkeus-control-plane", "4", "4Gi")},
	}}
	c := Check(l, true, "targets/documcp.env", nil, roles("4", "4Gi"))
	want := "capacity: largest role grader needs 4 CPU / 4Gi; node chalkeus-control-plane has 6.5 CPU / 11.2Gi free for it"
	if c.Result != "pass" || c.Message != want || c.Cluster != "local" || c.Role != "grader" {
		t.Fatalf("%+v\nwant %s", c, want)
	}
	var r Report
	r.AddCapacity(c)
	if r.Rows[0].Area != "capacity" || r.Rows[0].Status != Pass || !strings.HasPrefix(r.Rows[0].Detail, "largest role grader") {
		t.Fatal(r.Rows)
	}
}

func TestCapacityLocalFail(t *testing.T) {
	l := fakeLister{lists: map[string][]map[string]any{"nodes": {node("chalkeus-control-plane", "3500m", "5324Mi")}}}
	c := Check(l, true, "targets/documcp.env", []string{"FORGE_GRADER_CPU"}, roles("4", "4Gi"))
	want := "CAPACITY_INSUFFICIENT: grader needs 4 CPU / 4Gi (FORGE_GRADER_CPU=4); this machine's cluster can give 3.5 CPU / 5.2Gi."
	change := "Give your container runtime more CPU (Docker Desktop: Settings → Resources), or lower FORGE_GRADER_CPU in targets/documcp.env (floor 2)."
	if !c.Fail() || c.Message != want || c.Change != change {
		t.Fatalf("%q\n%q", c.Message, c.Change)
	}
	var r Report
	r.AddCapacity(c)
	if r.Rows[0].Status != Fail || r.Rows[0].Check != CodeCapacityInsufficient || !strings.Contains(r.Rows[0].Detail, "\n       Give your") {
		t.Fatal(r.Rows)
	}
}

func TestCapacityRemoteFail(t *testing.T) {
	b := images.Budget{Worker: images.Role{CPU: "8", Memory: "16Gi"}, Grader: images.Role{CPU: "2", Memory: "2Gi"}}
	l := fakeLister{lists: map[string][]map[string]any{
		"nodes": {node("big", "8", "31Gi"), node("small", "4", "8Gi")},
		"pods":  {pod("pilot-egress-a", "big", "400m", "1Gi")},
	}}
	c := Check(l, false, "", nil, Roles(b, floors, "worker", "grader"))
	want := "CAPACITY_INSUFFICIENT: worker needs 8 CPU / 16Gi; the largest schedulable node has 7.6 CPU / 30Gi allocatable after Chalkeus's pods."
	if !c.Fail() || c.Message != want || c.Change != "Use a larger node size or node pool, or lower FORGE_WORKER_CPU (floor 2)." || c.Cluster != "remote" {
		t.Fatalf("%q %q", c.Message, c.Change)
	}
}

func TestCapacitySkipsUnschedulableNodes(t *testing.T) {
	cordoned := node("cordoned", "64", "256Gi")
	cordoned["spec"] = map[string]any{"unschedulable": true}
	tainted := node("tainted", "64", "256Gi")
	tainted["spec"] = map[string]any{"taints": []any{map[string]any{"effect": "NoSchedule"}}}
	l := fakeLister{lists: map[string][]map[string]any{"nodes": {cordoned, tainted, node("n", "2", "4Gi")}}}
	if c := Check(l, false, "", nil, roles("4", "4Gi")); !c.Fail() || c.Have.Node != "n" {
		t.Fatalf("%+v", c)
	}
}

func TestCapacityQuotaFail(t *testing.T) {
	q := map[string]any{"metadata": map[string]any{"name": "compute", "namespace": "pilot-g-007"},
		"spec": map[string]any{"hard": map[string]any{"limits.cpu": "2"}}}
	l := fakeLister{lists: map[string][]map[string]any{"nodes": {node("n", "16", "64Gi")}, "resourcequotas": {q}}}
	c := Check(l, false, "", nil, roles("4", "4Gi"))
	want := `CAPACITY_INSUFFICIENT: ResourceQuota "compute" in pilot-g-007 allows limits.cpu 2; grader needs 4.`
	if !c.Fail() || c.Message != want || c.Change != "Raise the quota for the run namespaces, or lower FORGE_GRADER_CPU (floor 2)." || *c.Quota != "compute" {
		t.Fatalf("%q %q", c.Message, c.Change)
	}
}

// Chalkeus's own quotas (publisher, a leftover worker namespace) and a quota on another role's
// namespaces never refuse: only an administrator's quota on the role's run namespaces does.
func TestCapacityIgnoresOwnAndOtherQuotas(t *testing.T) {
	quota := func(name, ns string) map[string]any {
		return map[string]any{"metadata": map[string]any{"name": name, "namespace": ns},
			"spec": map[string]any{"hard": map[string]any{"limits.cpu": "1"}}}
	}
	l := fakeLister{lists: map[string][]map[string]any{"nodes": {node("n", "16", "64Gi")},
		"resourcequotas": {quota("publisher-quota", "pilot-publish"), quota("worker-quota", "pilot-w-a-1"), quota("compute", "pilot-egress-a")}}}
	if c := Check(l, false, "", nil, roles("4", "4Gi")); c.Fail() {
		t.Fatalf("%+v", c)
	}
	l.lists["resourcequotas"] = append(l.lists["resourcequotas"], quota("compute", "pilot-w-a-1"))
	if c := Check(l, false, "", nil, roles("4", "4Gi")); !c.Fail() || c.Role != "worker" {
		t.Fatalf("an admin's quota on the worker's namespace must refuse: %+v", c)
	}
}

func TestCapacityUnreadableWarns(t *testing.T) {
	l := fakeLister{err: map[string]error{"nodes": errors.New(`nodes is forbidden: User "x" cannot list resource "nodes"`)}}
	c := Check(l, false, "", nil, roles("2", "2Gi"))
	want := "capacity: could not check (nodes: forbidden); a pod that can't be scheduled will stop the run after 2 minutes"
	if c.Result != "warn" || c.Message != want || c.Fail() {
		t.Fatalf("%+v", c)
	}
	var r Report
	r.AddCapacity(c)
	if r.Rows[0].Status != Warn {
		t.Fatal(r.Rows)
	}
}

// CodeRabbit, PR #367: the pass message names the node the largest role fits, not the node with
// the most CPU; an unreadable quota list makes a passing check a warning (FR-009).
func TestCapacityPassNamesTheFittingNode(t *testing.T) {
	l := fakeLister{lists: map[string][]map[string]any{"nodes": {node("cpu-heavy", "8", "1Gi"), node("roomy", "4", "8Gi")}}}
	if c := Check(l, false, "", nil, roles("4", "4Gi")); c.Result != "pass" || c.Have.Node != "roomy" || !strings.Contains(c.Message, "node roomy has") {
		t.Fatalf("%+v", c)
	}
	l.err = map[string]error{"resourcequotas": errors.New(`resourcequotas is forbidden: User "x" cannot list`)}
	if c := Check(l, false, "", nil, roles("4", "4Gi")); c.Result != "warn" || !strings.Contains(c.Message, "resourcequotas: forbidden") {
		t.Fatalf("%+v", c)
	}
}
