---
id: I-0520
title: A story kept in review on a rebase's stop can still reach a send-back or a stall in three edge cases ADR-0401 leaves open
class: defect
status: closed
count: 1
cost: 30m
first_reported: 2026-12-23T07:11:09Z
last_reported: 2026-12-23T07:11:09Z
updated: 2026-12-31T13:03:36Z
---

# I-0520 A story kept in review on a rebase's stop can still reach a send-back or a stall in three edge cases ADR-0401 leaves open

## Description
A story kept in review on a rebase's stop can still reach a send-back or a stall in three edge cases ADR-0401 leaves open

## Instances

### 2026-12-23T07:11:09Z
Story: S-1029.
Found by S-1029's verifier review and not fixed in S-1029. (1) A rebase merge recorded while the merger could run, whose merger then cannot run (action turned off, run ended unsettled), meets the next rebase and resolve job as a rebase found waiting: flai/internal/serve/resolvejob.go hands it to the merger or to an agent whose thread is already open, and otherwise sends the story back without trying the agent; the agent could not sync anyway while the merge stays open (ADR-0400 §4). (2) A second stop while a Rebase stopped thread is open replies on that thread, but startRebaseStopped compares a run's start with the thread's creation, so an agent run started since then is not started again for the new stop (restartEnded now restarts an agent that ended failed). (3) A story's agent in a container may not be able to run flai stream sync itself for a story in review with no open task, since no MCP tool syncs. Also: flai serve's sync of an in-progress worktree runs git rebase there; an agent editing a tracked file during those seconds can have the edit reset by the abort of a stopped sync.

## Remediation

Story S-1102 remediates this issue, created from it at 2026-12-30T12:33:08Z.
Closed 2026-12-31T13:03:36Z: Fixed by S-1102, as ADR-0428 decides. Case 1: a merge the merger can no longer settle goes to the story's agent, with the story kept in review (T-4752, TestMergeStallGoesToTheStorysAgentWithTheStoryInReview). Case 2: flai serve starts the agent once for each stop on its thread, not once for the thread (T-4753, TestLaterStopOnTheOpenThreadStartsTheAgentOnceMore). Case 3: a close-out asked for while the rebase waits stages what the agent settled and continues the rebase on the host, so an agent in a container needs no git write (T-4755, TestCloseOutContinuesTheRebaseTheAgentSettled). The lost edit: a sync of a story in progress that is aborted puts back the edits its agent made meanwhile (T-4754, TestLandSyncKeepsTheAgentsEditsAcrossTheAbort).
