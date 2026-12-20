# specfoundry Constitution

## Core Principles

### I. The Roadmap Is the Source of Truth
The Spec Kit roadmap (`.specify/memory/roadmap.md`, speckit-roadmap shape) and `spec status`
JSON (schema 1.0) are the ONLY scheduling inputs. No item, issue or task is scheduled from
any other source. Roadmap status MUST match merged reality after every cycle; drift found by
`reconcile` is a defect to fix, not a note.
Rationale: status that drifts from reality makes every downstream gate meaningless.

### II. Gates Fail Closed (NON-NEGOTIABLE)
Whether work may start is decided by a deterministic CLI (`spec status`), never by an agent's
judgement. A blocked item, an unsatisfied dependency, or a gate that cannot be evaluated
(exit code 2) MUST stop the run. No worker ever starts on a blocked item.
Rationale: the core promise of the product is that ordering is enforced, not suggested.

### III. Evidence, Not CI, Defines Done
An item is recorded `verified` only when the evidence ladder supports it: dry run,
reconciliation, security checks, functional test and verified teardown, graded by an
independent grader. "CI passed" alone never moves status to `verified`. Every run writes an
auditable evidence record (inputs, image digests, gate result, grader report, PR link).
Rationale: status claims must be checkable after the fact by someone who was not there.

### IV. Least Privilege by Construction (NON-NEGOTIABLE)
One worker per isolated unit (its own pod and namespace). Workers never hold SCM credentials;
only the publisher does. The controller never holds a worker's model key; worker keys are
per-run Secrets with spend caps. The grader is not writable by the worker, and grading
material is never mounted into the worker.
Rationale: an agent cannot leak or misuse a credential it was never given.

### V. Humans Approve, Humans Merge
A human approves the roadmap, merges every PR and approves every status change. The system
opens draft PRs only and MUST NOT auto-merge, and MUST NOT start a loop on an item no human
released. The mode of every loop is confirmed by a human before it is staged, in one of two
ways:
- **Per run:** the human confirms the proposed mode for that run (the default).
- **By release:** only for a target whose owner switched the roadmap-release loop on (C-12).
  A listed approver's merge of a planning change confirms the run mode the owner set once for
  that target, for each item the merged roadmap marks for release approval. That mode MUST have
  a spend cap, a deadline and a retry limit, and the loop MUST stay inside a run window the
  owner set. An agent MAY recommend per run or by release for an item, with its reasons; the
  recommendation is advice and never counts as approval. An item declared high-risk is per run
  unless a human marked that specific item for release approval; such an item MUST then have a
  code review on the graded change before its status change is proposed, from a reviewer the
  target requires that either approves explicitly or is Chalkeus's own isolated reviewer; a
  comment-only review is not enough for it. Every run started by release records the merge
  (commit, PR, merger) as its approval and is auditable as such.
Rationale: autonomy is granted per decision, not assumed. The release merge is that decision,
made on the spec itself, with the bounds visible before the merge; a high-risk item released
this way gets a second pair of eyes on the code in place of the per-run confirmation.

### VI. Build On, Don't Rebuild
Reuse spec-status, Spec Kit and existing skills rather than reimplementing them. Pod runners
(plain Kubernetes Jobs now, OpenShift next) and SCMs (GitHub, later Bitbucket) are pluggable
backends behind adapters, not the product. Agent runners such as Kelos are competitors and
design references, not dependencies: their ideas MAY be borrowed (respecting their licences),
but none is adopted unless it meets the project's security bar by configuration alone.
Forking a dependency requires a recorded decision showing the needed behaviour cannot be
achieved by wrapping it.
Rationale: the value is the governed, least-privilege lifecycle, not another agent runner.

### VII. Repeatable and Portable
The project targets two environments, and every feature MUST work in both or state why not:
- **Laptops:** kind with an enforcing CNI, about 8 GB free, on any approved Mac/Ubuntu/CI
  machine.
- **Enterprise:** OpenShift under the restricted SCC (arbitrary UID, no root, no sudo),
  mirrored or air-gapped registries (e.g. Quay), HTTP proxies, a small trust base (no
  cluster-wide third-party controllers in the worker path), and audit evidence a security
  team can review.

One documented command sequence stands up the stack, and teardown is verified. Docs stay
harness- and host-agnostic. Every external dependency (images, tools, manifests) is pinned
to an exact version or digest.
Rationale: a result that only reproduces on one machine is not evidence, and an enterprise
will not run what it cannot audit.

## Security & Isolation Constraints

- Egress is allowlisted by NetworkPolicy; a CNI that enforces it (Calico or Cilium) is
  required. kind's default CNI is not acceptable for isolation tests.
- Every worker unit has a ResourceQuota, an active deadline, and a service account with
  token automount disabled.
- Images are thin, non-root, without sudo, and pinned by digest.
- Every run respects a spend cap; loop caps map to deadlines and retry limits.
- No third-party telemetry: any dependency's telemetry is disabled.
- First-party telemetry is operator observability only: metrics, traces and events (e.g.
  OpenTelemetry or Prometheus) sent only to a collector the operator runs. Nothing leaves the
  operator's environment unless the operator configures it, and there is no phone-home usage
  telemetry. Telemetry never carries secrets, prompts or source code.

## Delivery Workflow & Quality Gates

Plan (constitution check → specify → clarify → plan → tasks) → issues → ready gate
(`spec status`) → route (risk + mode, human confirms per run or by release, Principle V)
→ isolated build → independent verify
→ publisher opens one draft PR (`Closes #N`) with evidence → human merges → `reconcile`
proposes `verified`, which unblocks dependents.

- Each step's output is committed before the next step consumes it.
- One draft PR per item or task.
- spec-status skills only propose changes; status edits are applied after human approval.

## Governance

This constitution supersedes other practice in this repository. Amendments are made with
`/speckit-constitution`, recorded in the Sync Impact Report, and versioned with semver:
MAJOR for removing or redefining a principle, MINOR for adding a principle or section, PATCH
for clarifications. Every spec plan MUST include a constitution check against Principles
I–VII; any deviation needs a recorded justification in the plan's complexity tracking.
Security & Isolation Constraints are reviewed on every PR that touches worker, grader or
publisher configuration.

**Version**: 2.0.0 | **Ratified**: 2026-11-13 | **Last Amended**: 2026-12-20
