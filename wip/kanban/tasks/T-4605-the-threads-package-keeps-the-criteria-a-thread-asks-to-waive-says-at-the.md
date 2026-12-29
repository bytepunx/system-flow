---
id: T-4605
type: task
nature: improvement
title: The threads package keeps the criteria a thread asks to waive, says at the resolve what became of each, and refuses a silent one
status: done
parent: S-1075
owner: alex
created: 2026-12-28T23:57:38Z
updated: 2026-12-29T13:28:37Z
transitions:
  - to: ready
    at: 2026-12-29T13:00:50Z
    by: agent-S-1075
  - to: in-progress
    at: 2026-12-29T13:04:44Z
    by: agent-S-1075
  - to: done
    at: 2026-12-29T13:28:36Z
    by: agent-S-1075
stream: S-1075
tags: [cli]
touches: [flai/internal/threads/threads.go, flai/internal/threads/waiverask.go, flai/internal/threads/waiverask_test.go, flai/internal/workitem/front-matter-fields.txt, flai/internal/actions/refusal.go, flai/internal/actions/refusal_test.go, flaiover/src/lib/waivers.ts]
after: [T-4604]
usage:
  source: log
  seconds: 1432
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 4082
      output: 39169
      cache_read: 7668834
      cache_write: 436556
      cost: 5.8259
---
# T-4605 The threads package keeps the criteria a thread asks to waive, says at the resolve what became of each, and refuses a silent one

## Work

- **The field.** `Thread` in `flai/internal/threads/threads.go` gains `asks_waiver`, the words of each criterion, written by `Marshal` after `story` only when set, and copied by `clone`. Add it to `flai/internal/workitem/front-matter-fields.txt`, as the thread's `story` field is.
- **Opening.** `NewOptions` takes the criteria by number. `New` refuses, writing nothing, when the thread is not on a story, or a number names no criterion, a ticked one, or one waived already. It keeps the words and marks the thread operator-only.
- **The state.** A new `waiverask.go` works out, from the story as it is now, each named criterion's number, words, tick, and waiver, and which are unsettled: neither ticked nor waived. A criterion whose words the story no longer has is settled. `View` gives this state, and is unchanged for a thread that asks no waiver.
- **The resolve.** `Resolve` refuses with a typed error when a named criterion is unsettled, the thread's status is `open`, and no reason is given. The error names the story and the criteria, and says to waive them or give a reason. Its words name no command, since the dashboard shows them. Otherwise the resolving entry says which named criteria are waived, by whom and when, and which are neither.
- **The action.** `WaiveCriteria` in `flai/internal/actions/refusal.go`, beside `TickCriteria`: `item.criteria` with `waive`, the hash, and the reason `As asked on TH-nnnn`. It is labelled **Waive criteria 2, 3** and asks before it runs. Add it to `RefusalExamples`. The refusal carries it.

Keep the resolving entry one paragraph that is `Resolved.` whole, or starts with `Resolved:` and a space. `resolution` in `flai/internal/digest/answer.go` and S-1061's `resolves` in `threads.go` know a resolve by that.

flai's own resolves run through the same function. None is on a thread that asks a waiver without giving a reason: an acceptance, a cancellation, the archive, and the move to review each give one. If the story cannot be read, resolve as today and say in the entry that its waivers could not be read.

It waits for T-4604, which decides the field and the refusal's condition.

## Done when

- A test replays TH-1646: a thread that asks for two waivers, resolved with no reason and nothing waived, is refused, and the file is unchanged.
- A test replays TH-1648: with both waived first, the resolve passes and its entry names the waivers.
- Tests cover one of two waived, a reason given, an answer before the resolve, a pending recommendation, a criterion ticked or reworded since, a story that cannot be read, and each refusal at opening.
- A thread that asks no waiver opens, resolves, and is written byte for byte as before.
- `flai test` passes on the changed paths, the contract test of the actions included.

## Notes

Drafted by planner-S-1075.
