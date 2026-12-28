---
id: T-4517
type: task
nature: improvement
title: The work-management and strategic-agents conventions tell an agent to resolve each thread it opened once its answer is carried out
status: done
parent: S-1062
owner: alex
created: 2026-12-24T17:18:51Z
updated: 2026-12-28T20:23:42Z
transitions:
  - to: ready
    at: 2026-12-28T19:50:48Z
    by: agent-S-1062
  - to: in-progress
    at: 2026-12-28T19:50:48Z
    by: agent-S-1062
  - to: done
    at: 2026-12-28T20:23:42Z
    by: agent-S-1062
stream: S-1062
tags: [conventions, template]
touches: [design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, template/CHANGELOG.md]
usage:
  source: log
  seconds: 1974
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 101
      output: 7986
      cache_read: 1496013
      cache_write: 86773
      cost: 0.959
---
# T-4517 The work-management and strategic-agents conventions tell an agent to resolve each thread it opened once its answer is carried out

## Work

Criteria 1 and 4. It waits for nothing and shares no path with the code tasks.

- `design/conventions/work-management.md` § Rules: a bullet of its own. Resolve each thread you opened with `thread_resolve`, and a reason naming the answer and what you did, once the answer is carried out. Do it before your next `task_done` or the story's move to review. The move resolves what you left, but resolve it yourself.
- `design/conventions/strategic-agents.md` § As the orchestrator: a bullet of its own. Once a reply on a thread the orchestrator opened leaves nothing for it to do, it resolves the thread with a reason.
- Write the same text in each template copy under `template/root/design/conventions/`, and add a line to `template/CHANGELOG.md`.
- Keep each change in its own bullet: S-1061, S-1064, S-1065, and S-1067 change these files too.

## Done when

- Each pair of copies says the same, and `flai check --strict` and the markdown lint pass on them.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045.
