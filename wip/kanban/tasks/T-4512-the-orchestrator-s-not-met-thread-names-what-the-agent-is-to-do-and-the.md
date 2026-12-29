---
id: T-4512
type: task
nature: improvement
title: The orchestrator's not-met thread names what the agent is to do, and the orchestrator resolves it once the finding is gone at the new head
status: done
parent: S-1061
owner: alex
created: 2026-12-24T17:17:50Z
updated: 2026-12-28T20:03:07Z
transitions:
  - to: ready
    at: 2026-12-28T19:42:46Z
    by: agent-S-1061
  - to: in-progress
    at: 2026-12-28T19:42:46Z
    by: agent-S-1061
  - to: done
    at: 2026-12-28T20:03:07Z
    by: agent-S-1061
stream: S-1061
tags: [conventions, template]
touches: [design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, template/CHANGELOG.md]
usage:
  source: log
  seconds: 1221
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 180
      output: 12978
      cache_read: 2348441
      cache_write: 142122
      cost: 1.543
---
# T-4512 The orchestrator's not-met thread names what the agent is to do, and the orchestrator resolves it once the finding is gone at the new head

## Work

Criterion 4, the convention part. It waits for nothing and shares no path with the code tasks.

- In `design/conventions/strategic-agents.md` § As the orchestrator › Accepting a story, add a bullet of its own. When the orchestrator leaves a story in review for an unmet criterion, it words the thread so that it names what the story's agent is to change. The operator's reply sends the story back to that agent. Once the story is back in review, the orchestrator checks the finding again at the new head, and resolves its thread with a reason once the finding is gone.
- Write the same text in `template/root/design/conventions/strategic-agents.md`, and add a line to `template/CHANGELOG.md`.
- Keep the change in its own bullet: S-1062 and S-1067 change this file too.

## Done when

- Both copies say the same, and `flai check --strict` and the markdown lint pass on them.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045.
