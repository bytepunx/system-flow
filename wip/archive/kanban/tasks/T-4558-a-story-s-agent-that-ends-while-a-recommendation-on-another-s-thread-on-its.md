---
id: T-4558
type: task
nature: improvement
title: A story's agent that ends while a recommendation on another's thread on its story awaits the operator is judged asked, not failed
status: done
parent: S-1063
owner: alex
created: 2026-12-28T19:46:24Z
updated: 2026-12-29T11:06:28Z
transitions:
  - to: ready
    at: 2026-12-29T10:53:56Z
    by: agent-S-1063
  - to: in-progress
    at: 2026-12-29T10:53:56Z
    by: agent-S-1063
  - to: done
    at: 2026-12-29T11:06:28Z
    by: agent-S-1063
stream: S-1063
tags: [cli]
touches: [flai/internal/serve/agents_activity.go, flai/internal/serve/agents_test.go, flai/internal/serve/agents_launch.go]
after: [T-4522]
usage:
  source: log
  seconds: 752
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 84
      output: 13353
      cache_read: 2029596
      cache_write: 143005
      cost: 1.4375
---
# T-4558 A story's agent that ends while a recommendation on another's thread on its story awaits the operator is judged asked, not failed

## Work

I-0515, which criterion 5 has this story close. It waits for T-4522, which changes `agents_activity.go` too and starts the agent on the reply.

S-1026's agent ended with nothing left to do but wait on a thread its planner had opened, on which the orchestrator's recommendation awaited the operator. flai serve judged the run failed and started it again at once, spending an automatic restart. `awaitsAnswer` in `flai/internal/serve/agents_activity.go` counts a pending recommendation only on a thread the agent opened.

- Count a pending recommendation on any open thread on the agent's story, a task of it, or its narrative, whoever opened it. The run is then `asked` on that thread, and the confirmation or another answer starts it again.
- Count no other thread the agent did not write last on. A plan thread often stays open with no question in it, and an agent that ended early would then wait on it instead of being restarted.
- Keep the agent's own question first when it has one. Keep a crash a failure: a run that ended on another exit than 0, with no question of its own, still failed (ADR-0347).
- `judgePlan` uses `awaitsAnswer` too. Its answer for a planner stays as it is.

## Done when

- Tests in `agents_test.go` cover the success path: a run that exits 0 while a recommendation on its planner's thread is pending is `asked`, spends no automatic restart, and is started again on the confirmation. They also cover the failure paths:
  - a run that crashed is still `failed`
  - a run whose story has only an open plan thread with no pending recommendation is still `failed`
  - the pending recommendation starts nothing at the next look
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-S-1063.
