---
id: D-0812
title: A project role's reply on its thread is dropped when the role's start fails after its harness resolves, by S-1063's choice, since keeping it would record a failed run at every look of flai serve
kind: decision
sources: [S-1063, T-4619]
topics: [threads, orchestration, flai]
paths: [flai/internal/serve/role_events.go, flai/internal/serve/orchestrate.go, flai/internal/serve/replan.go]
date: 2026-12-29
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0812 A project role's reply on its thread is dropped when the role's start fails after its harness resolves, by S-1063's choice, since keeping it would record a failed run at every look of flai serve

ADR-0407 §4 says a reply to an owner that cannot be started stays awaiting it, "as when its harness is missing or a usage limit holds it". S-1063's verifier asked about the other failures, and the story's agent left one gap. From its narrative (`wip/archive/agents/S-1063.md`, Decisions):

> One gap is left by choice: when a role's harness resolves but its adapter then refuses the start, the run is recorded failed and the reply is dropped. Keeping it would record a failed run at every look.

It then widened that to any failure after the harness resolves, such as a harness program that is missing: "Only a harness named nowhere and a usage limit keep the reply for a retry".

`start` in `flai/internal/serve/role_events.go` does this for a role the project defines. A start the role's checks refuse, or one the budget state holds, keeps the reply queued. A start that failed and was recorded so takes it out of the queue. The thread stays open and the failure is in the journal, but no later look starts the role for that reply. Fix the cause, then start the role by hand or write on the thread again.

The other owners differ, as the code and the design had it on 2026-12-29:

- The orchestrator's queue keeps its reasons on a start that could not be made (`orchestrate` in `orchestrate.go`), though the narrative speaks of every owner alike.
- A planner's failed start is tried again after an hour ([strategic-agents.md](../system/strategic-agents.md#a-reply-to-its-thread-s-1063)).
- A story's agent's automatic restart may pick the reply up.

Sources: S-1063, T-4619.
