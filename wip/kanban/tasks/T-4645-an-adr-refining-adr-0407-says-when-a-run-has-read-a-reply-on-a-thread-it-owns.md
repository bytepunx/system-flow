---
id: T-4645
type: task
nature: remediation
title: An ADR refining ADR-0407 says when a run has read a reply on a thread it owns
status: backlog
parent: S-1081
owner: alex
created: 2026-12-29T22:00:24Z
updated: 2026-12-29T22:00:24Z
transitions: []
stream: S-1081
tags: [cli]
touches: [design/adrs/README.md]
---
# T-4645 An ADR refining ADR-0407 says when a run has read a reply on a thread it owns

## Work

Write an ADR with `flai adr new` that refines ADR-0407 §3. It decides when a reply written during its owner's run counts as read, for a story's agent and a planner:

- The reply is read when the agent's last look at its inbox is later than the reply's second, or was in that second and reported the reply. The look is the agent's cursor, `.flai-cache/mcp/<agent>.json`, which `inbox`, `wait_for_events`, and `task_done` advance (`CatchUp` in `flai/internal/inbox/inbox.go`). Its `keys` name what it reported in its last second.
- With no cursor, or a damaged one, the reply is read only when it was written before the run started.
- A reply written before the run started stays read, as today, so that a run that never looks is not started again and again.
- An unread reply starts the owner once, since the next run starts after the reply.

Give the alternatives and why each was not taken: the run's start alone, as the orchestrator does (an extra run whenever the run had already read the reply), and the run's end, as S-1063 built it (the reply is lost). Name the orchestrator and project roles as unchanged. Cite the answer on TH-1709.

It waits for nothing. The ADR's own file has no name yet, so only the index is in the touches.

## Done when

- The ADR is accepted, refines ADR-0407, has topics, and is in `design/adrs/README.md`.
- It answers each case above, the missing and the damaged cursor among them.
- `flai check --strict` passes on it.

## Notes
