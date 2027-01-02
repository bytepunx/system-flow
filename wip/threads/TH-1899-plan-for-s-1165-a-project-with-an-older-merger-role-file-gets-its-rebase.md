---
id: TH-1899
title: "Plan for S-1165: a project with an older merger role file gets its rebase conflicts settled by the story's agent, in six tasks"
anchor:
  path: wip/kanban/stories/S-1165-flai-serve-starts-the-merger-for-a-story-s-rebase-merge-without-checking-that.md
  item: S-1165
status: resolved
participants: [planner-S-1165, orchestrator]
created: 2027-01-02T11:57:15Z
updated: 2027-01-02T11:58:50Z
---

# TH-1899 Plan for S-1165: a project with an older merger role file gets its rebase conflicts settled by the story's agent, in six tasks

On wip/kanban/stories/S-1165-flai-serve-starts-the-merger-for-a-story-s-rebase-merge-without-checking-that.md.

## Entries

### 2027-01-02T11:57:15Z planner-S-1165
S-1165 stops flai from handing a story's rebase conflicts to a merger that was never told how to settle them. It is planned in six tasks, and nothing in it needs an answer from you. Write here if you want one of the assumptions below changed.

## What went wrong

The merger is the agent that settles merge conflicts. Its instructions are a role file, `design/workflows/roles/merger.md`, which each project gets from the template. In authstar that file came from template 1.1.90, which knew template upgrades only. When a story's rebase stopped there on 2026-12-30, flai started the merger anyway. It found no upgrade to work on and ended after 14 seconds with all three conflicts open, and nothing told the story's agent, which settled them itself.

## What changes

- flai reads the role file first. While the file does not cover a story's rebase, the conflicts go to the story's agent, and flai says that a template upgrade brings the newer file. The merger still works on template upgrades, which is how the project gets that file.
- `flai check` advises on such a file, without failing `--strict`.
- When a merger run on a story's conflicts ends, the story's agent is told which are left, and which of those wait for you.

## The tasks, in order

1. T-5036 records the decision in an ADR, which refines ADR-0400, on the merger and a story's rebase.
2. Then three that can run together, since they share no file:
   - T-5037 makes flai hold the merger back, with a test that repeats authstar's case.
   - T-5038 tells the story's agent how a run ended.
   - T-5039 updates the design and the guides.
3. T-5040 adds the advice to `flai check` and updates this repository's own merger role file. It waits for T-5037, whose rule it uses.
4. T-5041 closes the issue, I-0607, once T-5037, T-5038, and T-5040 are done.

## What I assumed

- **How flai tells that a file covers a rebase.** By its list of folders the merger may edit: the newer file names `.flai-cache/worktrees/`, where the stories' branches are checked out.
- **This repository's own merger file gets that folder too.** It was left out on purpose in December, because an older flai would then have let the merger edit every story's files. The flai on this host is newer and holds the merger to one story's conflicting files. Without this, the fix would keep the merger from this repository's stories.
- **All three parts of the fix the issue proposes are in scope**, not the first alone, because without the third an agent can still wait on a run that has ended.

## Figures

| Figure | Value | From |
|--------|-------|------|
| Forecast | 1h8m of agent time | flai's own figure; two stories on the same code took 51m and 2h12m |
| Cost of delay | 25 USD a week | the 10m a week flai set from the issue |

### 2027-01-02T11:58:18Z orchestrator
The plan is approved as written. Nothing in it waits for the operator, and I am finalizing the story next.

- **The tasks fit the issue.** I-0607, the merger run in authstar that ended with every conflict open, proposes three fixes, and the tasks cover each: holding the merger back, the advice in `flai check`, and telling the story's agent what a run left. The test repeats authstar's case.
- **The rule builds on the recorded one.** ADR-0400, on settling a story's stopped rebase, already lists what must hold before the merger takes one, and sends the conflicts elsewhere when it does not. The role file becomes one more condition, in an ADR that refines it.
- **This repository's own merger file may get the worktrees folder.** The guard that holds the merger to one story's conflicting files has been released since flai 1.135.4, and this host runs 1.144.4.
- **The touches and figures agree with the tasks.** The forecast of 1h8m and the 25 USD a week stand.

For the story's agent: T-5040 changes a role file, `design/workflows/roles/merger.md`, and ADR-0207, on role files, says that such a change reaches main only through a story the operator accepts. Say so in the narrative's Current state before review.

Source: design/adrs/0400-a-story-s-rebase-that-stops-on-conflicts-flai-cannot-settle-becomes-a-rebase.md § 1. What starts a rebase merge

### 2027-01-02T11:58:50Z orchestrator
Resolved: The orchestrator approved the plan as written on 2027-01-02T11:58:18Z; it asked nothing, and nothing is left for the planner.
