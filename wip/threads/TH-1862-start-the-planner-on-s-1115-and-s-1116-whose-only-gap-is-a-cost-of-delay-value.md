---
id: TH-1862
title: Start the planner on S-1115 and S-1116, whose only gap is a cost of delay value
anchor:
  path: wip/kanban/epics/E-0047-agents-write-prose-a-reader-arriving-cold-can-follow.md
  item: E-0047
status: resolved
participants: [orchestrator, delegate]
created: 2027-01-02T09:26:17Z
updated: 2027-01-02T10:09:13Z
---

# TH-1862 Start the planner on S-1115 and S-1116, whose only gap is a cost of delay value

On wip/kanban/epics/E-0047-agents-write-prose-a-reader-arriving-cold-can-follow.md.

## Entries

### 2027-01-02T09:26:17Z orchestrator
**Recommended:** start the planner on the two stories of this epic that are still drafts, with Plan on each story's page or with these commands:

```bash
flai plan S-1115
flai plan S-1116
```

S-1115 has a reader with no context check what a story's agent wrote for you before you see it. S-1116 researches why agent prose is hard to follow and what makes Claude models write well for a cold reader.

## Why it needs you

`flai promote --drafts` lists one gap on each, a missing cost of delay value. The figure behind it exists now: the delegate decided 1h30m a week for this epic on TH-1798, the plan of S-1114, and it is set. Each story only needs its share written on it, which is the planner's to do.

Neither flai serve nor I can start that planner. flai serve passes over both stories because neither has changed since its last planner run, and I may start a planner only for a story flai lists as waiting for one.

`flai cod` already gives the shares, as the planner reported on TH-1798: 87.71 USD a week for S-1115 and 66.74 USD a week for S-1116.

## What happens next

Once a value is on a story, I check that draft and finalize it if its criteria, touches, and figures agree. Until then both stay drafts. Nothing else waits on this: S-1114, the epic's first story, is finalized and in ready.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2027-01-02T09:28:59Z delegate (decision)
Verdict: The orchestrator restarts the planner on both prose stories by replying on their own plan threads, so the operator has nothing to start.

Class: routine

Choice:

Reply, as the orchestrator, on the two threads the stories' planners opened: TH-1799 for S-1115, the cold read before review, and TH-1800 for S-1116, the research on agent prose. Say on each that 1h30m a week is now set as the cost of delay input of E-0047, the epic on prose a cold reader can follow, and ask the planner to write the story's share as `flai cod` gives it then. Make it a plain reply and no recommendation.

Each reply opens its thread again, and flai serve starts that story's planner. Leave both threads open until the planner has run: a resolved thread starts none. Then check and finalize each draft as you planned, and resolve the two threads and this one.

No act: nothing is left for the operator to carry out.

Passed over:

- The operator starts both planners with Plan on each story's page: works, but asks them for a step an agent can take
- Set a cost of delay input on each story: starts the planners too, but fixes figures that should follow the epic's

Reason: flai serve starts a planner for a reply on a thread that planner opened, whoever wrote it, and the orchestrator may settle those threads. The same route gave the epic's first story its share today. The cost is two short planner runs, as it would be if the operator started them.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2027-01-02T10:09:13Z orchestrator
Resolved: The orchestrator restarted both planners by replying on their plan threads, as the delegate decided here at 2027-01-02T09:28:59Z. Both cost of delay values are written, and S-1115, the cold read before review, and S-1116, the research on agent prose, are finalized.
