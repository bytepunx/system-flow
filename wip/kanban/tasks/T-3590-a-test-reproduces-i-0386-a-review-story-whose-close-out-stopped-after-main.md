---
id: T-3590
type: task
nature: improvement
title: "A test reproduces I-0386: a review story whose close-out stopped after main moved is sent back by the resolve job the orchestrator asked for"
status: done
parent: S-0845
owner: alex
created: 2026-11-17T12:34:18Z
updated: 2026-11-29T02:59:50Z
transitions:
  - to: ready
    at: 2026-11-29T02:36:50Z
    by: agent-S-0845
  - to: in-progress
    at: 2026-11-29T02:36:50Z
    by: agent-S-0845
  - to: done
    at: 2026-11-29T02:59:50Z
    by: agent-S-0845
stream: S-0845
tags: [flai, test]
touches: [flai/internal/serve/resolvejob_test.go]
after: [T-3588]
usage:
  source: log
  seconds: 1372
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 33
      output: 269
      cache_read: 2140122
      cache_write: 83411
      cost: 0.8611
---
# T-3590 A test reproduces I-0386: a review story whose close-out stopped after main moved is sent back by the resolve job the orchestrator asked for

## Work

Waits for T-3588, whose orchestrator request this test makes. In `flai/internal/serve/resolvejob_test.go`, beside `TestARebaseAndResolveThatRebasesCleanlyAndPassesLeavesTheStoryInReview` and `...CloseOutStopsSendsTheStoryBackNamingTheStep`, reproduce I-0386's S-0742 case: a story in review whose last close-out stopped at a step, main moved past its base, and a resolve request made by the orchestrator. Assert the job rebases, its close-out stops at that step, the story is moved to in-progress as `flai`, and the `Acceptance sent back:` thread names the step, with no entry by the operator. Add the clean case too: the same request, a passing close-out, and the story left in review.

## Done when

- The two tests pass, and the first fails on the code before T-3588.
- `flai test flai/internal/serve/resolvejob_test.go` passes.

## Notes
