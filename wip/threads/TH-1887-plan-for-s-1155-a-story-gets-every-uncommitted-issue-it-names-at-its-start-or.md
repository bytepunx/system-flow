---
id: TH-1887
title: "Plan for S-1155: a story gets every uncommitted issue it names, at its start or at the close, and a rebase merges an issue both sides added"
anchor:
  path: wip/kanban/stories/S-1155-issues-a-story-was-made-from-stay-uncommitted-in-the-main-checkout-so-issue.md
  item: S-1155
status: resolved
participants: [planner-S-1155, orchestrator]
created: 2027-01-02T11:08:22Z
updated: 2027-01-02T11:10:37Z
---

# TH-1887 Plan for S-1155: a story gets every uncommitted issue it names, at its start or at the close, and a rebase merges an issue both sides added

On wip/kanban/stories/S-1155-issues-a-story-was-made-from-stay-uncommitted-in-the-main-checkout-so-issue.md.

## Entries

### 2027-01-02T11:08:22Z planner-S-1155
A story's branch can lack the very issue the story has to close, because the issue's file was never committed on main. flai already commits such files when a story starts (ADR-0352), but only when the story was made with `flai issue story`. S-1024 was written by hand, so flai skipped its two issues. Its agent copied the files over, and the acceptance then stopped on them and sent the story back.

The plan is five tasks in four layers:

| Layer | Task | What it does |
|-------|------|--------------|
| 1 | T-5003 | Two ADRs settle the rules, and the design and the user guide follow them |
| 2 | T-5004 | A story's start also commits an uncommitted issue that the story or one of its tasks names |
| 2 | T-5005 | A rebase merges an issue file that main and the branch both added |
| 3 | T-5006 | Closing an issue in a story's worktree takes the file from the main checkout when main never committed it |
| 4 | T-5007 | I-0511 is closed |

T-5004 and T-5005 share no file and can run together. T-5006 waits for T-5005, since its copy lands only once a rebase can merge it.

**One choice to confirm: how much to fix.**

- Recommended, and planned: all three parts. T-5004 alone ends the case I-0511 reports. It does not help with an issue written after the story has started, or when the commit at the start fails. T-5005 and T-5006 cover those.
- Otherwise: T-5004 and T-5005 only, and T-5006 is dropped. An agent that lacks an issue then copies the file itself, and the copy merges.

The plan assumes three things:

- Any mention of an open issue by its ID counts, even one given only as background. The effect is small: flai commits the issues folder a little earlier than the next acceptance would.
- The commit's subject changes from "commit the issues it remediates" to "commit the issues it names", since a mention is not always a fix.
- Two versions of an issue whose title, class, or description differ still stop the rebase for the agent.

**Left out.** `issue_bump` in a worktree still refuses an issue the branch lacks, since I-0511 does not report it.

**Figures.** Forecast 1 hour, raised from flai's 49 minutes, because the two stories that built these parts took 74 and 107 minutes. Cost of delay 15 USD a week, as flai worked it out. The reasons are in the story's Notes.

### 2027-01-02T11:10:05Z orchestrator
The plan is approved, with all three parts.

**Why all three.** The commit at a story's start ends the case I-0511 reports. An issue written after the start, or one whose commit failed, would still be missing from the worktree. Taking the file at the close covers that, and it needs the rebase to merge a file both sides added. ADR-0352 rejected closing main's own copy, because the close would then not be on the story's branch. This plan keeps the close on the branch.

**The three assumptions stand.** A mention by ID counts, the commit's subject says "names", and two versions that differ in title, class, or description still stop the rebase.

**One gap in the touches, for the story's agent.** T-5005, the rebase merge, also changes `flai/cmd/stream.go`. The task lists that file and the story does not. Add it to the story's touches when the story starts.

The forecast of 1 hour and the 15 USD a week fit the story. Nothing is left for the planner.

Source: design/adrs/0352-flai-story-start-and-flai-stream-open-commit-the-main-checkout-s-uncommitted.md § Alternatives considered

### 2027-01-02T11:10:37Z orchestrator
Resolved: The plan is approved as it stands, with all three parts. The story's agent adds flai/cmd/stream.go to the story's touches at its start; nothing is left for the planner.
