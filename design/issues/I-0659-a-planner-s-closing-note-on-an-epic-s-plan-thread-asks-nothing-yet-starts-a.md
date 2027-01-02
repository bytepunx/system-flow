---
id: I-0659
title: A planner's closing note on an epic's plan thread asks nothing, yet starts a delegate run and then a planner run, and no agent may resolve the thread
class: efficiency
status: open
count: 3
first_reported: 2027-01-02T09:45:31Z
last_reported: 2027-01-02T10:30:41Z
updated: 2027-01-02T10:30:41Z
---

# I-0659 A planner's closing note on an epic's plan thread asks nothing, yet starts a delegate run and then a planner run, and no agent may resolve the thread

## Description
A planner's closing note on an epic's plan thread asks nothing, yet starts a delegate run and then a planner run, and no agent may resolve the thread

## Instances

### 2027-01-02T09:45:31Z
Shown by TH-1528, the plan of E-0040. The delegate decided it at 2027-01-02T09:04:14Z. The planner then wrote its updated plan at 09:13:55Z, which says "Nothing here needs an answer. This thread and TH-1527 can be resolved." That entry made the thread await the operator again and started a delegate run. The delegate's decision is in turn a reply on a planner's thread, which starts the planner (ADR-0407), so the two can go on starting each other. The planner's entry of 2026-12-29 on the same thread also said that nothing needed an answer.

Nobody but the operator can end it. The planner's role file gives it no thread_resolve. The orchestrator may resolve a story planner's thread and its own, but not an epic planner's, and its log says so for this thread.

What would stop it: let a planner mark an entry that asks nothing, so that the thread stays answered, or let the planner resolve a thread it opened once its answer is carried out. Letting the orchestrator resolve an epic planner's thread under plan_backlog_epics, as it does a story planner's under plan_backlog_stories, would also do.

I-0657 is close but different: there the entry is flai serve's own notice, and the decision is refused.

### 2027-01-02T10:02:05Z
Shown by TH-1799, the plan of S-1115, in another form: the entry was the orchestrator's, not the planner's. At 2027-01-02T09:29:56Z the orchestrator replied there to start the story's planner, as the decision on TH-1862 told it to. The entry asks the planner for a value and the operator for nothing. The planner had not run yet, since flai serve runs one planner at a time and others were ahead. The thread read as awaiting the operator meanwhile, and a delegate run started about 30 minutes later. TH-1800, the plan of S-1116, holds the same kind of reply and also reads as awaiting the operator.

The cause is in `Summarize` in `flai/internal/inbox/inbox.go`. To a reader who takes no part in it, a thread awaits the operator whenever its newest entry is neither the operator's nor a decision, whoever that entry is for.

What would stop this form: a reply to a planner's thread that is waiting to start that planner, as `threads.RepliesToOwners` finds it, makes the thread await the planner and not the operator.

### 2027-01-02T10:30:41Z
Shown by TH-1803, the plan of E-0048. The orchestrator replied there twice, at 2027-01-02T09:48:03Z and 09:59:20Z, to ask the planner for one change each to T-4814 and T-4818, and told it to end without another entry. The planner made both changes and wrote nothing, as asked. The orchestrator checked them and logged that it gave no reply, since one would start the planner again for nothing. The thread still read as awaiting the operator, and a delegate run started for it with nothing left to decide.

So the thread stays with the operator after the planner has carried out the request, and not only while it waits to start. What would stop this form: a reply to a planner's thread awaits the planner until its run has read it, and awaits nobody once that run has ended.

## Remediation
