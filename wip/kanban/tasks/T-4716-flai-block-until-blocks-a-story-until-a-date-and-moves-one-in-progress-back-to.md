---
id: T-4716
type: task
nature: improvement
title: flai block --until blocks a story until a date and moves one in progress back to ready in the same write
status: done
parent: S-1094
owner: alex
created: 2026-12-30T12:53:02Z
updated: 2026-12-30T13:29:59Z
transitions:
  - to: ready
    at: 2026-12-30T13:22:23Z
    by: agent-S-1094
  - to: in-progress
    at: 2026-12-30T13:22:23Z
    by: agent-S-1094
  - to: done
    at: 2026-12-30T13:29:59Z
    by: agent-S-1094
stream: S-1094
tags: [cli]
touches: [flai/internal/workitem/dated.go, flai/internal/workitem/dated_test.go, flai/cmd/move.go, flai/cmd/block_until_test.go, docs/users/flai-reference.md, docs/operators/settings.md]
after: [T-4714]
usage:
  source: log
  seconds: 456
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 97
      output: 3812
      cache_read: 849163
      cache_write: 33613
      cost: 0.5148
---
# T-4716 flai block --until blocks a story until a date and moves one in progress back to ready in the same write

## Work

Waits for T-4714, whose ADR fixes the command, the reason's form, and what is refused.

- `flai/internal/workitem/dated.go`, beside `awaiting.go`: the reason of a dated block from its date and its why, and the date of a reason, or none when the reason is not exactly in that form. A reason an agent wrote by hand that only resembles it is no date.
- In the same file, the write: open the dated interval, and, when the story is in a state of the active kind, move it to the state the pull takes from (`pullSource`). Do both on the one item before `TransitionChecked` saves it, so that a refusal writes nothing and the epic follows as in any move.
- `newBlockCmd` in `flai/cmd/move.go` gains `--until`. Its answer names the date, says the story went back to ready and that `flai serve` clears the block on the date, and tells an agent to end its session. `--json` gives `until` and `status` beside today's keys.
- Give the command's help the difference between a block with a date and one without.
- Write the generated reference and flag index again with `make flai-reference`.

## Done when

- A story in progress blocked until a date is in ready, blocked, with the date in its reason, and its lane is free on `flai board`.
- A story in backlog or ready keeps its state. A block without `--until` behaves as it did.
- Tests cover each refusal and show that nothing was written: a date that has passed, a date that does not parse, a task or an epic, a story blocked already, a closed story, and a workflow with no move from the story's state to the pull's.
- A test reads back every form of the reason flai writes, and refuses near misses.
- `TestReferenceIsCurrent` and `TestFlagIndexIsCurrent` pass.

## Notes
