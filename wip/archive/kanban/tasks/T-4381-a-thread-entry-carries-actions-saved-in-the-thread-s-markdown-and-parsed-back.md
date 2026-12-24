---
id: T-4381
type: task
nature: feature
title: A thread entry carries actions, saved in the thread's markdown and parsed back, with old threads still parsing
status: done
parent: S-1031
owner: alex
created: 2026-12-23T03:50:17Z
updated: 2026-12-24T05:12:01Z
transitions:
  - to: ready
    at: 2026-12-24T04:42:57Z
    by: agent-S-1031
  - to: in-progress
    at: 2026-12-24T04:42:57Z
    by: agent-S-1031
  - to: done
    at: 2026-12-24T05:12:01Z
    by: agent-S-1031
stream: S-1031
tags: [cli]
touches: [flai/internal/threads/threads.go, flai/internal/threads/threads_test.go, flai/internal/threads/finished_test.go]
after: [T-4380]
usage:
  source: log
  seconds: 1744
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 803
      output: 23104
      cache_read: 5743842
      cache_write: 177623
      cost: 2.7109
---
# T-4381 A thread entry carries actions, saved in the thread's markdown and parsed back, with old threads still parsing

## Work

Criterion 2. It waits for T-4380, whose type the entry holds.

- Add `Actions []actions.Action` to `Entry` (`flai/internal/threads/threads.go`). `Marshal`/`Save` writes them as a fenced block with the info string `flai-actions` holding the JSON array, after the entry's body and its operator-only paragraph and before its `Source:` line (ADR-0402 § 2). `parseEntries` reads the block back and leaves it out of the entry's body.
- The block is read only on an entry whose author is flai's own, such as `flai serve` or `flai`; on any other author's entry it stays text. No writer of an agent's or the operator's entry takes actions.
- Let `NewOptions`, `ReplyWith`, `NewByFlai`, and `OpenByFlai` (`finished.go`) take actions for the entry flai writes.
- Carry them in `View`, which the host API serves.
- A thread file with no actions parses as before. flai's markdown lint passes on a thread with actions.

## Done when

- Round-trip tests in `threads_test.go` and `finished_test.go`: an entry by flai with actions saves and parses back equal; the same block on another author's entry stays in its body; a thread written before this change parses unchanged; the saved file lints clean.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043. Revised by agent-S-1031 to ADR-0402 § 2: the block's form and place, and only flai's own entries carry actions.
