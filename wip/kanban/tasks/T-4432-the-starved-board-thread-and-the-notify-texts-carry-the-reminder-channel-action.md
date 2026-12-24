---
id: T-4432
type: task
nature: improvement
title: The starved-board thread and the notify texts carry the reminder channel action in place of flai serve notify set
status: done
parent: S-1041
owner: alex
created: 2026-12-23T04:00:03Z
updated: 2026-12-24T22:45:36Z
transitions:
  - to: ready
    at: 2026-12-24T22:32:41Z
    by: agent-S-1041
  - to: in-progress
    at: 2026-12-24T22:32:42Z
    by: agent-S-1041
  - to: done
    at: 2026-12-24T22:45:36Z
    by: agent-S-1041
stream: S-1041
tags: [cli]
touches: [flai/internal/serve/starved.go, flai/internal/serve/starved_test.go, flai/internal/serve/notify.go, flai/internal/serve/notify_test.go, flai/internal/serve/remind.go, flai/internal/serve/remind_test.go, flai/internal/serve/budget.go, flai/internal/serve/budget_test.go]
after: [T-4431]
usage:
  source: log
  seconds: 774
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 109
      output: 6696
      cache_read: 1423700
      cache_write: 66884
      cost: 0.8191
---
# T-4432 The starved-board thread and the notify texts carry the reminder channel action in place of flai serve notify set

## Work

Criterion 3. It waits for T-4431, whose method the action names.

- `starvedText` (`flai/internal/serve/starved.go`, about line 297) and the texts in `flai/internal/serve/notify.go` (about lines 283 and 332): carry the action S-1030 decides, such as one that opens the reminder settings, or one that sets the channel the thread proposes. Drop `flai serve notify set` from the operator's words.

## Done when

- Tests in `starved_test.go` and `notify_test.go` find the action.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
