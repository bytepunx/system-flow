---
id: T-4436
type: task
nature: improvement
title: The forge threads carry Push to the forge in place of flai forge push
status: done
parent: S-1042
owner: alex
created: 2026-12-23T04:00:36Z
updated: 2026-12-25T00:06:44Z
transitions:
  - to: ready
    at: 2026-12-24T23:47:37Z
    by: agent-S-1042
  - to: in-progress
    at: 2026-12-24T23:47:37Z
    by: agent-S-1042
  - to: done
    at: 2026-12-25T00:06:44Z
    by: agent-S-1042
stream: S-1042
tags: [cli]
touches: [flai/internal/serve/forge.go, flai/internal/serve/forge_test.go]
after: [T-4435]
usage:
  source: log
  seconds: 1147
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 215
      output: 4649
      cache_read: 1685003
      cache_write: 45378
      cost: 0.7311
---
# T-4436 The forge threads carry Push to the forge in place of flai forge push

## Work

Criteria 2 and 4 (the thread's action). Waits for T-4435, whose `actions.PushStory` it carries.

- In `flai/internal/serve/forge.go`, a push that fails (`PushStory`, the `ForgeFailed` state) carries `actions.PushStory(story)` in its `Actions`, so the failure thread `settle` opens or writes to carries **Push to the forge**. `failureText` says flai serve tries again every minute, or the operator pushes now with **Push to the forge**; it names no command.
- `skip`'s reason for the forge host action off (about line 230) names no command: drop "or push one story with flai forge push S-nnnn" (the method is refused while forge is off, so **Turn on forge** is the step).
- Update the package and `ForgePush` comments that name `flai forge push` only where they speak of the operator's step; the CLI stays.
- Grep the tests for the old words (`flai forge push`) and change the assertions that expect them in operator text (D-0794).

## Done when

- Tests in `forge_test.go` cover the failure thread's entry carrying Push to the forge, its text naming no command, and the host-action skip naming no command.
- `flai test` on the changed paths passes.

## Notes

Revised by agent-S-1042: the constructor moved to T-4435, so this task touches serve alone.
