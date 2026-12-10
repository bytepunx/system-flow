---
id: T-3902
type: task
nature: improvement
title: flai accept writes the issue summary and the ADR index again before it commits, with a test that reproduces I-0419
status: done
parent: S-0916
owner: alex
created: 2026-12-09T05:10:24Z
updated: 2026-12-10T01:54:20Z
transitions:
  - to: ready
    at: 2026-12-10T01:41:46Z
    by: agent-S-0916
  - to: in-progress
    at: 2026-12-10T01:41:46Z
    by: agent-S-0916
  - to: done
    at: 2026-12-10T01:54:20Z
    by: agent-S-0916
stream: S-0916
tags: [flai, accept, issues, go]
touches: [flai/cmd/accept.go, flai/cmd/accept_summary_test.go, flai/internal/storygit/sync.go, docs/users/flai-reference.md]
after: [T-3901]
usage:
  source: log
  seconds: 754
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 59
      output: 359
      cache_read: 2396313
      cache_write: 182801
      cost: 1.0203
---
# T-3902 flai accept writes the issue summary and the ADR index again before it commits, with a test that reproduces I-0419

## Work

Build what T-3901's ADR decides. It waits for T-3901, whose decision it builds. It runs beside the docs task, with no path in common.

- First write the test in `flai/cmd/accept_summary_test.go`, and see it fail. Set up a story branch that rewrites `design/issues/summary.md` from its own issue files, as a fold or a recorded issue does. Give the main checkout an uncommitted bump of another issue in the shared set, as S-0811's acceptance met (I-0390). Accept the story. `flai check` at main's head must then find no `issues.summary`. Cover both commits the ADR names: the shared-set commit before the rebase, and step 3's commit.
- In `flai/cmd/accept.go`, before each of those commits, write every file of `issues.Generated` again from the main checkout's files (`issues.WriteSummary`, the ADR index's writer), and stage what differs. Use `commitSharedBeforeMerge` and step 3's commit. Follow the ADR on the merge queue's landing and pull-request acceptance. When the ADR has them take the step, add their files to this task's touches with `flai touches`.
- Change `flai accept`'s help text to say so, and regenerate `docs/users/flai-reference.md` with `scripts/flai-reference.sh`.

## Done when

- The new test fails without the change and passes with it.
- `flai test` passes on the changed paths, and `flai check --strict` passes.

## Notes
