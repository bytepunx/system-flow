---
id: T-4718
type: task
nature: improvement
title: The conventions, the design, and the guides say how a story waits for a date, and I-0512 is closed
status: done
parent: S-1094
owner: alex
created: 2026-12-30T12:53:25Z
updated: 2026-12-30T14:14:30Z
transitions:
  - to: ready
    at: 2026-12-30T13:37:06Z
    by: agent-S-1094
  - to: in-progress
    at: 2026-12-30T13:37:07Z
    by: agent-S-1094
  - to: done
    at: 2026-12-30T13:58:01Z
    by: agent-S-1094
stream: S-1094
tags: [cli]
touches: [design/system/workflow.md, design/system/work-hierarchy.md, design/system/flai-cli.md, docs/users/flai.md, docs/users/conventions.md, docs/operators/index.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, template/CHANGELOG.md, design/issues/I-0512-a-story-blocked-on-a-date-keeps-its-in-progress-lane-until-the-date-comes-so-s.md, design/issues/summary.md, flai/internal/workitem/dated_test.go]
after: [T-4715, T-4717]
usage:
  source: log
  seconds: 1254
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 156
      output: 6105
      cache_read: 1359858
      cache_write: 53829
      cost: 0.8244
---
# T-4718 The conventions, the design, and the guides say how a story waits for a date, and I-0512 is closed

## Work

Waits for T-4715 and T-4717, since it describes what all of them built and closes the issue on T-4717's test.

- `design/system/workflow.md`, "Blocking": "The item never leaves its column because of a block" gains its one exception, a block with a date, in a paragraph of its own that links the ADR of T-4714.
- `design/system/work-hierarchy.md` and `docs/users/conventions.md`, where each says a blocked item keeps its column.
- `design/system/flai-cli.md`: the row of `flai block`, the `unblocked` event `flai serve` now gives for a date, what `flai serve`'s look does, and that `wait_for_work` passes over a blocked story.
- `docs/users/flai.md`, "Blocking": the command, an example, and what happens on the date. `docs/operators/index.md`: a story waiting for a date starts by itself, and how to start it sooner with `flai unblock` or **Unblock**.
- `design/conventions/work-management.md`, in the baseline rule "When blocked, record it with `flai block --reason`": a wait for a date takes `--until`. Commit and write the narrative's state first, then end the session. The same words go in `template/root/design/conventions/work-management.md`, with a line in `template/CHANGELOG.md`.
- Close the issue with `flai issue close I-0512 --reason "<what fixed it>"`, naming the ADR, the tasks, and the test. The command writes the issue's file and `design/issues/summary.md`.

## Done when

- No document still says without the exception that a blocked story always keeps its column.
- The convention and its copy in the template say the same, and tell an agent which form to use for a date and which for anything else.
- Each example in the guides was run and prints what the guide shows.
- I-0512 is closed with a reason that names what fixed it and the test that reproduces it.
- `flai check --strict` and the markdown lint are clean for the story.

## Notes
