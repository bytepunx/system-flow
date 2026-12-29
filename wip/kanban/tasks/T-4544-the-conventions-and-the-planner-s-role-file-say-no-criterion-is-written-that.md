---
id: T-4544
type: task
nature: remediation
title: The conventions and the planner's role file say no criterion is written that only review, the lane, or the acceptance can meet
status: done
parent: S-1067
owner: alex
created: 2026-12-24T17:24:22Z
updated: 2026-12-29T21:40:33Z
transitions:
  - to: ready
    at: 2026-12-29T21:03:32Z
    by: agent-S-1067
  - to: in-progress
    at: 2026-12-29T21:03:32Z
    by: agent-S-1067
  - to: done
    at: 2026-12-29T21:40:33Z
    by: agent-S-1067
stream: S-1067
tags: [conventions, template]
touches: [design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, design/workflows/roles/planner.md, template/root/design/workflows/roles/planner.md, flai/internal/roles/baseline/planner.md, template/CHANGELOG.md]
usage:
  source: log
  seconds: 2221
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 47
      output: 270
      cache_read: 1429844
      cache_write: 76295
      cost: 0.6238
---
# T-4544 The conventions and the planner's role file say no criterion is written that only review, the lane, or the acceptance can meet

## Work

Criterion 4. It waits for nothing and shares no path with the code tasks.

- `design/conventions/work-management.md` § Rules: a bullet of its own. No criterion is written that only review, the lane, or the acceptance can meet, such as "the operator accepts", "passes in validate", or "lands on main". Every story passes those gates anyway. Threads are settled while the story is in progress, and the move to review is refused while one is open.
- `design/conventions/strategic-agents.md`: the same rule in § As the planner. In § Accepting a story, the orchestrator's only thread on a story in review is a finding, which the operator's reply sends back to the story's agent.
- The planner's role file, in its three copies (`design/workflows/roles/planner.md`, `template/root/design/workflows/roles/planner.md`, `flai/internal/roles/baseline/planner.md`): the same rule, in a sentence of its own.
- Write the same convention text in each template copy, and add a line to `template/CHANGELOG.md`. Keep each change apart, since S-1061, S-1062, S-1064, and S-1065 change these files too.

## Done when

- The copies agree, and `flai check --strict` and the markdown lint pass on them, including the role file checks.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045.
