# Contract: the "Previous attempt" prompt section

Appended to the worker prompt for attempt n > 1, after the task list (and slice section):

````text

# Previous attempt

Attempt 1 of this item did not pass. Start again from the base: its change is not kept.
Use this to avoid repeating what went wrong.

- Ended: graded (or: stopped at the worker deadline, 3600 s / spend cap $3.00 / out of memory, 4Gi)
- Grading checks: G1 pass, G2 pass, G3 pass, G4 fail
- Paths outside the allowed paths: `src/x.ts`            (only when G2 failed)
- The item's acceptance tests also failed; their output is not shown.   (only when G5 failed)
- Notes: 31 full test runs fit in one attempt (one run 73 s)            (safe 033 signals)

Last part of the project's own test output (G4):

```text
FAIL tests/server-registry.test.ts (32.734 s)
  ● … › importing src/server.ts starts nothing
    Expected: 0
    Received: null
Test Suites: 1 failed, 92 passed, 93 total
```
(2 lines withheld)
````

Rules: headings and bullets are fixed text; only values vary. The output block is omitted when
G4 passed or did not run. The same text is printed at the retry pause under
"The next attempt will be told:" and posted inside the tracking issue's decision note.

## Evidence files (in `attempts/<task>-<n-1>/`)

- `retry-feedback.md`: the section text.
- `retry-feedback.json`: the data model's fields, including `sha256`.
