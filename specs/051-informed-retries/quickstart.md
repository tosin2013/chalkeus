# Quickstart: Informed retries

## 1. Unit tests (no cluster)

```bash
go test ./internal/retryfeedback/ ./internal/prompt/ ./internal/audit/ ./internal/pipeline/
```

Expected: the fixtures for G4 fail, G2 fail, G5 only, deadline, OOM and an output naming a
hidden file all give the contract's text; the hidden-file fixture shows "lines withheld" and
contains no hidden path; P11/P11r pass on every built prompt.

## 2. Full check

```bash
go vet ./... && go test ./...
```

## 3. Live retry (owner)

Run an item whose first attempt fails grading (documcp 007 US1 after the replan, or any item):

1. At the retry pause, the terminal shows the diagnosis and then "The next attempt will be
   told:" with the summary; the tracking issue's decision note shows the same.
2. Approve the retry. In the run folder, `attempts/<item>-2/prompt.md` ends with the same
   `# Previous attempt` section, and `attempts/<item>-1/retry-feedback.json` has its SHA-256.
3. After the run, `./chalkeus forge audit --run <id>` passes, including the new row.

## 4. Off switch

Set `FORGE_RETRY_FEEDBACK=off` in a target profile; the pause says the feedback is off and
attempt 2's prompt has no `# Previous attempt` section.
