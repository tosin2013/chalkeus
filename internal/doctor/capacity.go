package doctor

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"k8s.io/apimachinery/pkg/api/resource"

	"github.com/tosin2013/chalkeus/internal/images"
)

// 030 US2 (specs/030-resource-budgets, contracts/capacity.md, research R3): before a run or a draft
// check stages anything, compare the largest role's CPU and memory limits with what the cluster
// can give one pod. Kubernetes schedules on requests, so a pod can land on a node that can't give
// it its limit; the check judges limits.

// CodeCapacityInsufficient refuses `forge run` and `forge author check` (exit 2).
const CodeCapacityInsufficient = "CAPACITY_INSUFFICIENT"

// Lister lists Kubernetes objects (k8s.Client.List); ns "" lists every namespace.
type Lister interface {
	List(ns, resource, selector string) ([]map[string]any, error)
}

// Quantity is a role's need, or what a node can give.
type Quantity struct {
	CPU    string `json:"cpu"`
	Memory string `json:"memory"`
}

// Have is the node the check compared against and what it can give one pod.
type Have struct {
	Node   string `json:"node"`
	CPU    string `json:"cpu"`
	Memory string `json:"memory"`
}

// Capacity is a capacity check's result (data-model.md "Capacity result").
type Capacity struct {
	Result  string   `json:"result"` // pass | fail | warn
	Role    string   `json:"role,omitempty"`
	Need    Quantity `json:"need"`
	Have    *Have    `json:"have,omitempty"`
	Cluster string   `json:"cluster"` // local | remote
	Quota   *string  `json:"quota"`
	Change  string   `json:"change,omitempty"`
	Detail  string   `json:"detail,omitempty"`
	// Message is the line doctor prints and a refusal quotes (contracts/capacity.md).
	Message string `json:"message"`
}

// Fail reports whether the check refuses a run.
func (c Capacity) Fail() bool { return c.Result == "fail" }

// Warned reports a check that could not be completed (unreadable nodes or quotas).
func (c Capacity) Warned() bool { return c.Result == "warn" }

// CapRole is one pod role the check covers.
type CapRole struct {
	Name  string // worker | grader | prefetch | author
	Need  images.Role
	Floor images.Role // the catalog's value (what lowering a raised key goes back to)
}

// keyOf is the profile key that sets a role's CPU or memory.
func keyOf(role, what string) string {
	r := map[string]string{"worker": "WORKER", "grader": "GRADER", "prefetch": "GRADER", "author": "AUTHOR"}[role]
	return "FORGE_" + r + "_" + what
}

// Roles is the list of roles a budget gives the check: the worker and grader for a run, the
// grader and author for a draft check, all of them for doctor. floors is the catalog-only budget.
func Roles(b, floors images.Budget, names ...string) []CapRole {
	var out []CapRole
	for _, n := range names {
		switch n {
		case "worker":
			out = append(out, CapRole{n, b.Worker, floors.Worker})
		case "grader":
			if b.HasGrader() {
				out = append(out, CapRole{n, b.Grader, floors.Grader})
			}
		case "author":
			if b.Author.CPU != "" {
				out = append(out, CapRole{n, b.Author, floors.Author})
			}
		}
	}
	return out
}

func milli(q string) int64 {
	v, err := resource.ParseQuantity(q)
	if err != nil {
		return 0
	}
	return v.MilliValue()
}

func bytesOf(q string) int64 {
	v, err := resource.ParseQuantity(q)
	if err != nil {
		return 0
	}
	return v.Value()
}

// fmtCPU1 and fmtMem print what a node can give, to one decimal (3.5, 5.2Gi).
func fmtCPU1(m int64) string {
	return strings.TrimSuffix(strconv.FormatFloat(float64(m)/1000, 'f', 1, 64), ".0")
}
func fmtMem(b int64) string {
	return strings.TrimSuffix(strconv.FormatFloat(float64(b)/(1<<30), 'f', 1, 64), ".0") + "Gi"
}

type nodeFree struct {
	name     string
	cpu, mem int64
}

func mm(v any) map[string]any { m, _ := v.(map[string]any); return m }
func ll(v any) []any          { l, _ := v.([]any); return l }
func str(v any) string        { s, _ := v.(string); return s }

// reason shortens a list error for the warning ("nodes: forbidden").
func reason(what string, err error) string {
	e := strings.ToLower(err.Error())
	switch {
	case strings.Contains(e, "forbidden"):
		return what + ": forbidden"
	case strings.Contains(e, "unauthorized"):
		return what + ": unauthorized"
	}
	msg := err.Error()
	if len(msg) > 80 {
		msg = msg[:80] + "…"
	}
	return what + ": " + msg
}

// freeNodes is each schedulable node's allocatable minus the requests of Chalkeus's running pods
// on it (namespaces pilot-*), most CPU first.
func freeNodes(l Lister) ([]nodeFree, error) {
	nodes, err := l.List("", "nodes", "")
	if err != nil {
		return nil, fmt.Errorf("%s", reason("nodes", err))
	}
	used := map[string][2]int64{}
	if pods, err := l.List("", "pods", ""); err == nil {
		for _, p := range pods {
			md, sp, st := mm(p["metadata"]), mm(p["spec"]), mm(p["status"])
			if !strings.HasPrefix(str(md["namespace"]), "pilot-") || (str(st["phase"]) != "Running" && str(st["phase"]) != "Pending") {
				continue
			}
			n := str(sp["nodeName"])
			u := used[n]
			for _, c := range ll(sp["containers"]) {
				req := mm(mm(mm(c)["resources"])["requests"])
				u[0] += milli(str(req["cpu"]))
				u[1] += bytesOf(str(req["memory"]))
			}
			used[n] = u
		}
	}
	var out []nodeFree
	for _, n := range nodes {
		sp := mm(n["spec"])
		if b, _ := sp["unschedulable"].(bool); b {
			continue
		}
		tainted := false
		for _, t := range ll(sp["taints"]) {
			if e := str(mm(t)["effect"]); e == "NoSchedule" || e == "NoExecute" {
				tainted = true
			}
		}
		if tainted {
			continue
		}
		name := str(mm(n["metadata"])["name"])
		al := mm(mm(n["status"])["allocatable"])
		u := used[name]
		out = append(out, nodeFree{name, milli(str(al["cpu"])) - u[0], bytesOf(str(al["memory"])) - u[1]})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].cpu > out[j].cpu })
	return out, nil
}

// Check is the capacity check for roles (contracts/capacity.md). local is true when the kube
// context is the cluster `forge up` made on this machine; profile is the target profile's path
// for the "what to change" line (targets/<name>.env). raised lists the budget's raised keys.
func Check(l Lister, local bool, profile string, raised []string, roles []CapRole) Capacity {
	cluster := "remote"
	if local {
		cluster = "local"
	}
	res := Capacity{Result: "pass", Cluster: cluster}
	if len(roles) == 0 {
		res.Message = "capacity: nothing to check"
		return res
	}
	// The largest role by limits: most CPU, then most memory.
	largest := roles[0]
	for _, r := range roles[1:] {
		if milli(r.Need.CPU) > milli(largest.Need.CPU) || milli(r.Need.CPU) == milli(largest.Need.CPU) && bytesOf(r.Need.Memory) > bytesOf(largest.Need.Memory) {
			largest = r
		}
	}
	res.Role, res.Need = largest.Name, Quantity{largest.Need.CPU, largest.Need.Memory}
	warn := func(why string) Capacity {
		res.Result, res.Detail = "warn", why
		res.Message = fmt.Sprintf("capacity: could not check (%s); a pod that can't be scheduled will stop the run after 2 minutes", why)
		return res
	}
	nodes, err := freeNodes(l)
	if err != nil {
		return warn(err.Error())
	}
	if len(nodes) == 0 {
		return warn("no schedulable node")
	}
	raisedSet := map[string]bool{}
	for _, k := range raised {
		raisedSet[k] = true
	}
	change := func(r CapRole, short string) string {
		key, floor := keyOf(r.Name, short), r.Floor.CPU
		if short == "MEMORY" {
			floor = r.Floor.Memory
		}
		lower := fmt.Sprintf("lower %s (floor %s)", key, floor)
		if local {
			if profile != "" {
				lower = fmt.Sprintf("lower %s in %s (floor %s)", key, profile, floor)
			}
			if short == "MEMORY" {
				return "Give your container runtime more memory (Docker Desktop: Settings → Resources), or " + lower + "."
			}
			return "Give your container runtime more CPU (Docker Desktop: Settings → Resources), or " + lower + "."
		}
		return "Use a larger node size or node pool, or " + lower + "."
	}
	// Each role must fit one node; report the first role, largest first, that fits none.
	ordered := append([]CapRole{largest}, roles...)
	seen := map[string]bool{}
	var fitNode *nodeFree // the node the largest role fits, for the pass message
	for _, r := range ordered {
		if seen[r.Name] {
			continue
		}
		seen[r.Name] = true
		nc, nm := milli(r.Need.CPU), bytesOf(r.Need.Memory)
		fits := false
		for i, n := range nodes {
			if n.cpu >= nc && n.mem >= nm {
				fits = true
				if r.Name == largest.Name && fitNode == nil {
					fitNode = &nodes[i]
				}
				break
			}
		}
		if fits {
			continue
		}
		best := nodes[0] // most free CPU
		short := "CPU"
		if best.cpu >= nc {
			short = "MEMORY"
		}
		key := ""
		if k := keyOf(r.Name, short); raisedSet[k] {
			v := r.Need.CPU
			if short == "MEMORY" {
				v = r.Need.Memory
			}
			key = fmt.Sprintf(" (%s=%s)", k, v)
		}
		res.Result, res.Role, res.Need = "fail", r.Name, Quantity{r.Need.CPU, r.Need.Memory}
		res.Have = &Have{best.name, fmtCPU1(best.cpu), fmtMem(best.mem)}
		res.Change = change(r, short)
		if local {
			res.Message = fmt.Sprintf("%s: %s needs %s CPU / %s%s; this machine's cluster can give %s CPU / %s.",
				CodeCapacityInsufficient, r.Name, r.Need.CPU, r.Need.Memory, key, res.Have.CPU, res.Have.Memory)
		} else {
			res.Message = fmt.Sprintf("%s: %s needs %s CPU / %s%s; the largest schedulable node has %s CPU / %s allocatable after Chalkeus's pods.",
				CodeCapacityInsufficient, r.Name, r.Need.CPU, r.Need.Memory, key, res.Have.CPU, res.Have.Memory)
		}
		return res
	}
	q, unreadable := quotaFail(l, roles)
	if q != nil {
		res.Result, res.Role, res.Need = "fail", q.role.Name, Quantity{q.role.Need.CPU, q.role.Need.Memory}
		res.Quota = &q.name
		res.Change = fmt.Sprintf("Raise the quota for the run namespaces, or lower %s (floor %s).", keyOf(q.role.Name, q.what), q.floor)
		res.Message = fmt.Sprintf("%s: %s %q in %s allows %s %s; %s needs %s.", CodeCapacityInsufficient, q.kind, q.name, q.ns, q.field, q.allows, q.role.Name, q.need)
		return res
	}
	if unreadable != "" { // FR-009: the nodes fit, but a quota could not be read
		return warn(unreadable)
	}
	best := *fitNode
	res.Have = &Have{best.name, fmtCPU1(best.cpu), fmtMem(best.mem)}
	res.Message = fmt.Sprintf("capacity: largest role %s needs %s CPU / %s; node %s has %s CPU / %s free for it",
		largest.Name, largest.Need.CPU, largest.Need.Memory, best.name, res.Have.CPU, res.Have.Memory)
	return res
}

type quotaHit struct {
	kind, name, ns, field, allows, need, what, floor string
	role                                             CapRole
}

// roleNSPrefix is the namespace prefix each role's pods run in; a quota applies only to its role.
var roleNSPrefix = map[string]string{"worker": "pilot-w-", "grader": "pilot-g-", "author": "pilot-a-"}

// ownLimits are the quotas and limit ranges Chalkeus itself creates with each run's namespaces,
// sized from the run's budget: a leftover from an older run never refuses a new one.
var ownLimits = map[string]bool{"worker-quota": true, "worker-limits": true, "grader-quota": true, "grader-limits": true,
	"publisher-quota": true, "publisher-limits": true}

// applies reports whether a quota or limit range named name in namespace ns limits role r: it is
// in the role's run namespaces and isn't one Chalkeus made itself.
func applies(name, ns string, r CapRole) bool {
	p := roleNSPrefix[r.Name]
	return p != "" && strings.HasPrefix(ns, p) && !ownLimits[name]
}

// quotaFail finds a ResourceQuota (limits.cpu, limits.memory) or LimitRange (container max) that
// an administrator put on a role's run namespaces (pilot-w-*, pilot-g-*, pilot-a-*) and that the
// role's limits exceed. Unreadable lists are skipped: the run-time unschedulable stop backs them
// up (FR-009, FR-011).
func quotaFail(l Lister, roles []CapRole) (*quotaHit, string) {
	check := func(kind, name, ns, field, allows string, r CapRole) *quotaHit {
		if allows == "" {
			return nil
		}
		what, need, have := "CPU", r.Need.CPU, milli(allows) < milli(r.Need.CPU)
		if strings.HasSuffix(field, "memory") {
			what, need, have = "MEMORY", r.Need.Memory, bytesOf(allows) < bytesOf(r.Need.Memory)
		}
		if !have {
			return nil
		}
		floor := r.Floor.CPU
		if what == "MEMORY" {
			floor = r.Floor.Memory
		}
		return &quotaHit{kind, name, ns, field, allows, need, what, floor, r}
	}
	var unreadable []string
	qs, err := l.List("", "resourcequotas", "")
	if err != nil {
		unreadable = append(unreadable, reason("resourcequotas", err))
	} else {
		for _, q := range qs {
			md := mm(q["metadata"])
			hard := mm(mm(q["spec"])["hard"])
			for _, r := range roles {
				if !applies(str(md["name"]), str(md["namespace"]), r) {
					continue
				}
				for _, f := range []string{"limits.cpu", "limits.memory"} {
					if h := check("ResourceQuota", str(md["name"]), str(md["namespace"]), f, str(hard[f]), r); h != nil {
						return h, ""
					}
				}
			}
		}
	}
	lrs, err := l.List("", "limitranges", "")
	if err != nil {
		unreadable = append(unreadable, reason("limitranges", err))
	} else {
		for _, lr := range lrs {
			md := mm(lr["metadata"])
			for _, lim := range ll(mm(lr["spec"])["limits"]) {
				if str(mm(lim)["type"]) != "Container" {
					continue
				}
				mx := mm(mm(lim)["max"])
				for _, r := range roles {
					if !applies(str(md["name"]), str(md["namespace"]), r) {
						continue
					}
					for f, k := range map[string]string{"max cpu": "cpu", "max memory": "memory"} {
						if h := check("LimitRange", str(md["name"]), str(md["namespace"]), f, str(mx[k]), r); h != nil {
							return h, ""
						}
					}
				}
			}
		}
	}
	return nil, strings.Join(unreadable, "; ")
}

// AddCapacity records a capacity result as doctor's `== capacity` area.
func (r *Report) AddCapacity(c Capacity) {
	switch c.Result {
	case "fail":
		d := strings.TrimPrefix(c.Message, CodeCapacityInsufficient+": ")
		if c.Change != "" {
			d += "\n       " + c.Change
		}
		r.Add("capacity", CodeCapacityInsufficient, Fail, d)
	case "warn":
		r.Add("capacity", "capacity", Warn, strings.TrimPrefix(c.Message, "capacity: "))
	default:
		r.Add("capacity", "capacity", Pass, strings.TrimPrefix(c.Message, "capacity: "))
	}
}

// Refusal is the error text a run or draft check refuses with on a fail: the message and the
// "what to change" line.
func (c Capacity) Refusal() string {
	if c.Change == "" {
		return c.Message
	}
	return c.Message + "\n  " + c.Change
}
