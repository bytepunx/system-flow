---
id: T-4432
type: task
nature: improvement
title: The starved-board thread and the notify texts carry the reminder channel action in place of flai serve notify set
status: backlog
parent: S-1041
owner: alex
created: 2026-12-23T04:00:03Z
updated: 2026-12-23T06:37:14Z
transitions: []
stream: S-1041
tags: [cli]
touches: [flai/internal/serve/starved.go, flai/internal/serve/starved_test.go, flai/internal/serve/notify.go, flai/internal/serve/notify_test.go, flai/internal/serve/remind.go, flai/internal/serve/remind_test.go, flai/internal/serve/budget.go, flai/internal/serve/budget_test.go]
after: [T-4431]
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
