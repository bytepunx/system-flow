---
id: T-4287
type: task
nature: feature
title: flai accept lands a story the lane verified, taking the state job's rebased head in place of --verified and waiting for no verify_behind_main
status: done
parent: S-1012
owner: alex
created: 2026-12-18T00:19:49Z
updated: 2026-12-18T21:41:50Z
transitions:
  - to: ready
    at: 2026-12-18T20:07:12Z
    by: agent-S-1012
  - to: in-progress
    at: 2026-12-18T20:07:13Z
    by: agent-S-1012
  - to: done
    at: 2026-12-18T21:41:50Z
    by: agent-S-1012
stream: S-1012
tags: [cli]
touches: [flai/cmd/accept.go, flai/cmd/accept_lane_test.go, flai/cmd/accept_resolve.go, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/internal/preview/orchestrator.go, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/settings.md]
usage:
  source: log
  seconds: 5677
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 707
      output: 122596
      cache_read: 21621371
      cache_write: 1770335
      cost: 16.1934
---
# T-4287 flai accept lands a story the lane verified, taking the state job's rebased head in place of --verified and waiting for no verify_behind_main

## Work

ADR-0394 § Decision 2, step 4: a pass lands the story through `flai accept`, as its approver, as the merge queue's landing does (ADR-0176). The job verified it over the main it lands on, so it waits for no further close-out.

- `flai accept --batch` cannot land a lane's story: `mergequeue.Landable` refuses it without a batch in the queue's state. Add `--lane <job>`, built as `--batch` is (`cmd/accept.go`, `acceptance()`; `preview/accept.go`, `batchLanding`). ADR-0394 names no flag, so `--lane` is this plan's name.
- The preview takes the state job's record and blocks the landing unless all of these hold:
  - the story is in the lane;
  - the job is the latest for the story's entry, and it passed;
  - the story's branch is still at the head the job rebased and verified;
  - main is where the job verified it, or has moved only by paths choice 6 passes over. Judge that with the gate's own function, `verify.BehindMainWhen` (ADR-0395), and copy no rule.
- With those, the verified commit is the job's head, and the preview lists no `verify_behind_main` and no queue tier, as `--batch` skips them.
- `--by` is the approver the lane recorded. For the orchestrator's approval, the landing writes its evidence into the story's Notes under `### Accepted by the orchestrator`, as ADR-0093 §4 and ADR-0176 say. A story the operator alone may accept, one that changes `design/workflows/board.md` or a path ADR-0106 protects, lands only on the operator's approval (ADR-0394 choice 4).
- Without the option, `flai accept` is unchanged.
- In `accept_lane_test.go` and `preview/accept_test.go`, show a landing that passes. Show one refused for each condition above, each refusal naming it. Show the orchestrator's evidence written.
- Document the option in `docs/users/flai.md`'s `flai accept` entry, in its own sentence. Regenerate `docs/users/flai-reference.md` and the flag index in `docs/operators/settings.md` with `make flai-reference`.

This task waits for no other: it reads only the state job's record and the verify report, which exist today.

## Done when

- `flai test` on the files this task changes passes, `TestReferenceIsCurrent` and `TestFlagIndexIsCurrent` among them.
- Every existing `flai accept` test passes unchanged.

## Notes
