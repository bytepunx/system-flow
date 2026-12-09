---
id: T-3794
type: task
nature: remediation
title: "Record the fix in an ADR and in workflow.md: a story's own notice awaits no reply, and an error exit with no question of its own is failed"
status: done
parent: S-0895
owner: alex
created: 2026-12-09T00:09:52Z
updated: 2026-12-09T00:18:17Z
transitions:
  - to: ready
    at: 2026-12-09T00:14:32Z
    by: agent-S-0895
  - to: in-progress
    at: 2026-12-09T00:14:37Z
    by: agent-S-0895
  - to: done
    at: 2026-12-09T00:18:17Z
    by: agent-S-0895
stream: S-0895
tags: [design, serve]
touches: [design/adrs/README.md, design/system/workflow.md, design/adrs/0347-a-story-s-own-task-done-notice-makes-its-conversation-await-no-reply-on-that.md]
usage:
  source: log
  seconds: 220
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 44
      output: 213
      cache_read: 1696101
      cache_write: 80877
      cost: 0.6977
---
# T-3794 Record the fix in an ADR and in workflow.md: a story's own notice awaits no reply, and an error exit with no question of its own is failed

## Work

Propose the fix before building it, as the story's goal asks. Write a new ADR, with `flai adr new`, that refines ADR-0154 and ADR-0252 from I-0452's instance:

1. A conversation whose newest story entry is the story's own `(notice)` awaits no reply on that story's side. It makes no run `asked`, ends no `wait_for_events` with `end: true`, and a run already recorded `asked` on it is answered and started again at the next look. The recipient's side is unchanged: the notice still awaits its reply.
2. A story's agent's run that ends on a non-zero exit with no question of its own open on a thread is judged `failed`, whatever conversations are open, and restarted under `agent.auto_restarts` (ADR-0108). An exit nobody saw keeps today's judgement.

Add it to `design/adrs/README.md`. Rewrite the bullet "An answered agent" in `design/system/workflow.md` to say both rules. The ADR's number and slug are predicted in the touches; `task_done` widens them to the file written. This task waits for none: it is the first layer.

## Done when

- The ADR is written with its context, decision, and consequences, and listed in `design/adrs/README.md`.
- `design/system/workflow.md` says when a notice and an error exit make a run `asked` or `failed`.
- `flai check --strict` and the markdown lint pass on the changed files.

## Notes
