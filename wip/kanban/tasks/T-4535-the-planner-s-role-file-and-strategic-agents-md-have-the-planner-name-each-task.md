---
id: T-4535
type: task
nature: improvement
title: The planner's role file and strategic-agents.md have the planner name each task's failure cases, and the orchestrator's review report a missing one
status: done
parent: S-1065
owner: alex
created: 2026-12-24T17:22:19Z
updated: 2026-12-29T02:19:30Z
transitions:
  - to: ready
    at: 2026-12-29T02:05:58Z
    by: agent-S-1065
  - to: in-progress
    at: 2026-12-29T02:05:59Z
    by: agent-S-1065
  - to: done
    at: 2026-12-29T02:19:30Z
    by: agent-S-1065
stream: S-1065
tags: [conventions, template]
touches: [design/workflows/roles/planner.md, template/root/design/workflows/roles/planner.md, flai/internal/roles/baseline/planner.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md]
usage:
  source: log
  seconds: 811
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 174
      output: 2154
      cache_read: 928739
      cache_write: 39644
      cost: 0.5467
---
# T-4535 The planner's role file and strategic-agents.md have the planner name each task's failure cases, and the orchestrator's review report a missing one

## Work

Criteria 2 and 3, the orchestrator part. It waits for nothing and shares no path with the other convention tasks.

- The planner's role file, in its three copies (`design/workflows/roles/planner.md`, `template/root/design/workflows/roles/planner.md`, and `flai/internal/roles/baseline/planner.md`): each task that changes behaviour names, in its `## Done when`, the failure cases its tests cover beside the success case. Change the copies together, above the marker, as a story may.
- `design/conventions/strategic-agents.md` § As the planner: the same rule, as a bullet of its own. § Accepting a story: the orchestrator's review reports a missing failure-path test as a finding against the criterion it bears on.
- Write the same convention text in `template/root/design/conventions/strategic-agents.md`. Keep each change in its own bullet, since S-1061, S-1062, and S-1067 change this file too, and S-1067 the planner's role file.

## Done when

- The three role copies agree, and the two convention copies agree.
- `flai check --strict` passes, including the role file checks, and the markdown lint passes.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045.
