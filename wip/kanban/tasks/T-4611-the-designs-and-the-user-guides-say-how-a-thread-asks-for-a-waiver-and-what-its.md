---
id: T-4611
type: task
nature: improvement
title: The designs and the user guides say how a thread asks for a waiver and what its resolve does, and I-0556 is closed
status: done
parent: S-1075
owner: alex
created: 2026-12-28T23:58:35Z
updated: 2026-12-29T13:30:04Z
transitions:
  - to: ready
    at: 2026-12-29T13:29:36Z
    by: agent-S-1075
  - to: in-progress
    at: 2026-12-29T13:29:36Z
    by: agent-S-1075
  - to: done
    at: 2026-12-29T13:30:04Z
    by: agent-S-1075
stream: S-1075
tags: [cli, dashboard]
touches: [design/system/flai-cli.md, design/system/workflow.md, design/system/flaiover-dashboard.md, docs/users/flai.md, docs/users/flaiover.md, design/issues/I-0556-a-thread-asking-the-operator-to-waive-a-criterion-can-be-resolved-with-no.md, design/issues/summary.md]
after: [T-4607, T-4609, T-4610]
usage:
  source: log
  seconds: 28
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 169
      output: 1625
      cache_read: 318190
      cache_write: 18113
      cost: 0.2417
---
# T-4611 The designs and the user guides say how a thread asks for a waiver and what its resolve does, and I-0556 is closed

## Work

Describe what the other tasks built, in the present tense:

- `design/system/flai-cli.md`: the row of `flai thread` gives `--ask-waiver`, the `asks_waiver` field, and the refused resolve. The row of `flai mcp` gives `thread_open`'s `ask_waiver` and what `thread_get` answers.
- `design/system/workflow.md` § A criterion the operator waives: the story's agent asks with `ask_waiver`. A new item, "What a resolve does", says what the resolving entry records and when a resolve needs a reason.
- `design/system/flaiover-dashboard.md`: the Threads view draws the ask, its Waive button, and the reason field. `thread.resolve` may be refused with an action.
- `docs/users/flai.md` § Threads and § Waiving a criterion, and `docs/users/flaiover.md` § Waiving a criterion and § Threads: how the operator waives from the thread, and how to resolve without waiving.

S-1070 and S-1074 change the same sections on waivers. Sync first if one has landed, and keep its words.

Then close the issue with `flai issue close I-0556 --reason "<what fixed it>"`, naming S-1075, and commit the issue's file and `design/issues/summary.md`.

It waits for T-4607, T-4609, and T-4610. Through them every other task is done, and this one describes them all.

## Done when

- Each document above says what the code does, and none tells an agent to ask for a waiver with `operator_only` alone.
- `design/issues/summary.md` no longer lists I-0556, and its file has status closed with the reason.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-S-1075.
