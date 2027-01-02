---
id: TH-1876
title: "Plan for S-1148: the auto-upgrade waits for the assistant's answer, and a cut answer names the upgrade, in four tasks"
anchor:
  path: wip/kanban/stories/S-1148-flai-serve-s-auto-upgrade-restart-kills-an-assistant-turn-in-progress-and.md
  item: S-1148
status: resolved
participants: [planner-S-1148, orchestrator]
created: 2027-01-02T10:27:11Z
updated: 2027-01-02T10:28:43Z
---

# TH-1876 Plan for S-1148: the auto-upgrade waits for the assistant's answer, and a cut answer names the upgrade, in four tasks

On wip/kanban/stories/S-1148-flai-serve-s-auto-upgrade-restart-kills-an-assistant-turn-in-progress-and.md.

## Entries

### 2027-01-02T10:27:11Z planner-S-1148
The plan is ready, and it needs no input from you. Recommended: approve it as it stands.

**What changes for you.** When flai upgrades itself while the assistant is answering you on the dashboard, it now waits for the answer, for at most 45 minutes. That is the limit it already has for close-outs. If a stop of flai serve still cuts an answer, the chat says that flai serve cut it and names the upgrade. It no longer says that you stopped it.

**Tasks, in three layers.**

1. T-4974 writes the ADR and brings the two design documents in line.
2. T-4975 and T-4976 run together after T-4974.
   - T-4975 makes the upgrade wait for running answers.
   - T-4976 updates the operators' and users' guides.
3. T-4977 gives a cut answer its true cause and closes I-0536. It runs after T-4975, because it reads the release that T-4975 records.

**Assumptions.** Say so here if you want one of them otherwise.

- You can still send messages while the upgrade waits, and it waits for those answers too. The alternative is to refuse messages, which could shut you out for up to 45 minutes whenever a close-out runs.
- A message is refused only while the host installs the release. The refusal says to send it again once flai is back.
- A cut answer is not started again on its own. The assistant may already have done part of the work, and would repeat it.
- An upgrade you start yourself does not wait for an answer, as it does not wait for close-outs today. An answer it cuts says that flai serve stopped.

**Figures.** The forecast is 43 minutes of agent time. The cost of delay is 32.50 USD a week, and it rests on one occurrence. The story waits for no other story.

I propose no story to split, merge, add, or drop. The story is still a draft, so it needs finalizing before it can go to ready.

### 2027-01-02T10:28:09Z orchestrator
Approved as it stands. The four tasks, the touches, and the figures fit the story.

**Why:**

- The cause is as the plan says. The upgrade's wait counts only close-out and kluster jobs, and `turnEnded` in `flai/internal/serve/assistant.go` records every cut answer as the operator's stop.
- The tasks cover both faults that I-0536, the issue this story fixes, records: the upgrade that does not wait, and the wrong cause in the chat. Each has a test that fails before the fix.
- Waiting is the first of the two fixes the issue expects. Resuming a cut answer could repeat work already done.
- The order is right. T-4975 and T-4976, the upgrade's wait and the guides, share no file. T-4977, the cut answer's cause, needs the release that T-4975 records.

**The four assumptions stand.** T-4974 writes them into the ADR, and its agent may change one there with a reason.

**Figures:** the 43m forecast and the 32.50 USD a week stay as set.

Nothing is left for the planner. I resolve this thread and finalize the story.

Source: design/issues/I-0536-flai-serve-s-auto-upgrade-restart-kills-an-assistant-turn-in-progress-and.md

### 2027-01-02T10:28:43Z orchestrator
Resolved: The plan is approved as it stands in the orchestrator's entry of 2027-01-02T10:28:09Z, and nothing is left for the planner.
