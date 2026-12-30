---
id: ADR-0412
title: "A run has read a reply on a thread its agent owns when the agent's last look at its inbox, made before the run ended, passed the reply, and a reply its owner's run ended without reading starts the owner once"
status: accepted
date: 2026-12-30
supersedes: []
superseded_by: []
refines: [ADR-0407]
topics: [threads, orchestration, cli]
---

# ADR-0412 A run has read a reply on a thread its agent owns when the agent's last look at its inbox, made before the run ended, passed the reply, and a reply its owner's run ended without reading starts the owner once

## Context

[ADR-0407](0407-a-thread-on-a-started-story-is-its-agent-s-and-any-other-its-opener-s-and-an.md) §3 starts the owner of a thread on a reply when the owner is not running, and says that a running owner learns of the reply from `wait_for_events` and `inbox`. It does not say what becomes of a reply written during a run that never looks again.

S-1063 built the start of a story's agent and of a planner to compare the reply with the end of the owner's last run. A reply written before that end started nothing. A run that ended without looking at its inbox after the reply lost it: the answer stayed on the thread, unread, with nothing left to start its owner.

The orchestrator found this while it accepted S-1063, and proposed closing it on TH-1709. The operator finalized S-1081, which closes it, on 2026-12-30.

flai already keeps what an agent last read. Each look an agent takes at its inbox, by `inbox`, `wait_for_events`, or `task_done`, writes its cursor, `.flai-cache/mcp/<agent>.json` (`CatchUp` in `flai/internal/inbox/inbox.go`): `seen`, the second of the look, and `keys`, the changes stamped with that second that it reported. The cursor is the agent's, not the run's: the next run's look replaces it.

## Decision

**A run has read a reply on a thread its agent owns when the agent's last look at its inbox, made before the run ended, passed the reply. A reply its owner's run ended without reading starts the owner once, as a reply written after the run does.** This refines ADR-0407 §3 for a story's agent and a planner. The rest of it stands.

1. **What counts as read.** These are judged in order, for an ended run and a reply. Times are kept to the second.

   | Case | The reply is |
   |------|--------------|
   | It was written in or before the second the run started | read |
   | It was written after the run ended | unread, whatever the cursor says |
   | The run has a look on record, later than the reply's second | read |
   | The run has a look on record, in the reply's second, that reported it | read |
   | The run has a look on record, in the reply's second, that did not report it, or before it | unread |
   | The run has no look on record | unread |

2. **Which look is the run's.** The agent's last look, when it is no later than the run's end. A look later than the end is a later run's, and the run then has no look on record. Neither has it one when the cursor is missing, is not JSON, or has a `seen` that is no time.
3. **What cannot be read counts as unread.** A run whose end cannot be read has no look on record, since no look can be shown to be its own. A run whose start cannot be read is judged by its end and its look alone. A reply whose time cannot be read starts nothing, as before.
4. **Once.** The run an unread reply starts begins after the reply, so the reply is read by the first case from then on. A run that never looks is not started again and again.
5. **What stays.** Every other condition of a start on a reply stands. For both owners these are the open thread and the host action. For a planner they also include `orchestration.coalesce`, and for a story's agent no block written by hand, and no run the operator stopped. A planner run that failed still holds its item's replies back for an hour (`planRetry`), and is no record of having read them, though it looked. After the hour the reply is judged by the runs on the item that did not fail.
6. **Who is not changed.** The orchestrator compares a reply with its run's start, and a project role queues each reply once. Neither loses a reply written during a run.

## Consequences

- An answer written while its owner runs reaches the owner: in the run, when it looks again, or in one more run, when it does not.
- No run is spent on a reply the owner had read, while its look is on record.
- One extra run may be spent on a reply that had been read: when the cursor was lost, when a later run's look replaced it, as after a failed planner run, or when the agent looked under another name.
- A look says the reply was listed for the agent, not that the agent acted on it. A run that looked and did nothing about the reply is not started again for it.
- flai serve reads the cursor of the agent and never writes it, so what the agent is told next does not change.

## Alternatives considered

- **Compare with the run's start alone**, as the orchestrator does. Rejected: every reply a run read and answered in its work, but not on the thread, would start one more run with nothing to do. A story's agent reads its inbox at each task, so that is the common case. It is kept as the fallback, for a run with no look on record.
- **Compare with the run's end**, as S-1063 built it. Rejected: that is the gap. The reply is lost whenever the run ends without looking again.
- **Keep the last look on the run's record.** Rejected: the looks are taken in the MCP server's process and in `flai task done`, which do not write flai serve's runs. The cursor holds the look already, and the run's end tells whose it is.
- **Refuse to let a run end while a reply is unread.** Rejected: flai cannot hold a harness's process open, and a run that crashes or meets its usage limit ends whatever it is told.
