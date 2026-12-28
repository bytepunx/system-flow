---
id: T-4555
type: task
nature: improvement
title: The help of flai task done and flai move, the generated reference, and the workflow and narrative designs say what happens to an answered thread
status: done
parent: S-1062
owner: alex
created: 2026-12-28T19:41:47Z
updated: 2026-12-28T21:32:06Z
transitions:
  - to: ready
    at: 2026-12-28T21:25:58Z
    by: agent-S-1062
  - to: in-progress
    at: 2026-12-28T21:26:00Z
    by: agent-S-1062
  - to: done
    at: 2026-12-28T21:32:06Z
    by: agent-S-1062
stream: S-1062
tags: [cli]
touches: [flai/cmd/task_done.go, flai/cmd/move.go, docs/users/flai-reference.md, design/system/workflow.md, design/system/agent-narrative.md]
after: [T-4518, T-4519, T-4554]
usage:
  source: log
  seconds: 366
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 58
      output: 4612
      cache_read: 863964
      cache_write: 50113
      cost: 0.5538
---
# T-4555 The help of flai task done and flai move, the generated reference, and the workflow and narrative designs say what happens to an answered thread

## Work

It waits for T-4518 and T-4519, so that it describes what they built, and for T-4554, whose ADR the designs link. It shares no path with T-4520, so they run together.

The commands' help is changed here alone. `docs/users/flai-reference.md` is generated from it, and a test fails while the two differ, so two tasks of one layer that each changed help would both have to write that file.

- `flai/cmd/task_done.go`: the help's inbox step says that it lists the answered threads the story's agent opened, with the line to resolve them.
- `flai/cmd/move.go`: the help says that a story's move from in-progress to review resolves those threads, what it leaves open, and that a resolve that fails refuses the move.
- `docs/users/flai-reference.md`: write it again with `make flai-reference`.
- `design/system/workflow.md` § Transitions and who makes them: the row for in-progress to review says the same in one sentence, with a link to the ADR.
- `design/system/agent-narrative.md` § What an agent is told through MCP: a bullet of its own for the answered threads in `inbox`, `task_done`, and `story_start`.

## Done when

- The help, the reference, and both designs state the behaviour in the present tense, with no forward reference to unstarted stories.
- `flai test` on the changed paths passes, `TestReferenceIsCurrent` included.

## Notes

Drafted by planner-S-1062.
