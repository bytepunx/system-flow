---
id: T-4139
type: task
nature: improvement
title: Write in docs/operators/index.md the one list of what the operator still does in a shell
status: done
parent: S-0977
owner: alex
created: 2026-12-16T16:05:10Z
updated: 2026-12-16T16:28:42Z
transitions:
  - to: ready
    at: 2026-12-16T16:28:07Z
    by: agent-S-0977
  - to: in-progress
    at: 2026-12-16T16:28:07Z
    by: agent-S-0977
  - to: done
    at: 2026-12-16T16:28:42Z
    by: agent-S-0977
stream: S-0977
tags: [docs]
touches: [docs/operators/index.md]
after: [T-4137, T-4138]
usage:
  source: log
  seconds: 35
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 57
      output: 1037
      cache_read: 134183
      cache_write: 11440
      cost: 0.1393
---
# T-4139 Write in docs/operators/index.md the one list of what the operator still does in a shell

## Work

Waits for T-4138, whose table in its `## Notes` is the list's content, the issue IDs included. Waits for T-4137 too, since the section links the ADR it writes.

Add one section to `docs/operators/index.md`, near its opening, that lists what the operator still does in a shell on the host, for criterion 5. Start it with a sentence that links the ADR. Then one table: each step, and either the reason it stays with its decision linked, or the open issue that records it as a gap, linked under `design/issues/`.

Keep it the one list. The kluster section's table under `What stays outside the dashboard` holds two of its steps: move them into the new list and leave a sentence there that links it. Where another section names a step in the list, leave its text and add no second list.

Name no story in backlog or ready, which `flai check` advises as `docs.unstarted-story`. Bump `updated` in the front matter.

## Done when

- `docs/operators/index.md` has one list of the shell steps, and every row in T-4138's table is in it with its reason and decision, or its issue.
- The kluster section links the list and keeps no table of its own.
- The links resolve, and `flai check --strict` and the markdown lint pass.

## Notes
