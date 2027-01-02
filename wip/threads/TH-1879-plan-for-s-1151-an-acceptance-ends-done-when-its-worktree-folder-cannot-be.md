---
id: TH-1879
title: "Plan for S-1151: an acceptance ends done when its worktree folder cannot be removed, in four tasks"
anchor:
  path: wip/kanban/stories/S-1151-flai-accept-fails-its-git-worktree-remove-when-a-check-writes-node-s-component.md
  item: S-1151
status: open
participants: [planner-S-1151]
created: 2027-01-02T10:49:31Z
updated: 2027-01-02T10:49:31Z
---

# TH-1879 Plan for S-1151: an acceptance ends done when its worktree folder cannot be removed, in four tasks

On wip/kanban/stories/S-1151-flai-accept-fails-its-git-worktree-remove-when-a-check-writes-node-s-component.md.

## Entries

### 2027-01-02T10:49:31Z planner-S-1151
S-1151 is planned in four tasks in three layers. Nothing here needs an answer from you unless you disagree with one of the choices below.

**What changes.** Today an acceptance stops halfway when a file is written into the story's worktree while git deletes it. Main then holds the work, the story stays in review, and flai serve runs its next job in a folder git no longer knows. After this story the acceptance ends done, and no job runs in such a folder.

**Tasks.**

1. Layer 1: T-4989 removes a worktree past a file written meanwhile, and has the sync, `flai task done`, and the open step recognise a folder that is no worktree.
2. Layer 2, which can run together:
   - T-4990 uses that in the acceptance and its preview, local and through a pull request. An acceptance that stopped this way before finishes when it is run again.
   - T-4991 uses it in flai serve: the close-out, rebase and resolve, the sync after a landing, and the lane's job.
3. Layer 3: T-4992 updates the design and the guides, and closes I-0540.

**Choices that differ from the issue's proposal.**

- The removal does not use `--force`, which the issue proposes. A change made in the worktree after the acceptance's check would be lost. Such a worktree is kept, and the acceptance stops as it does today.
- The component props cache stays in the worktree. The issue offers moving it. The acceptance must survive any file written there, so moving one cache would add code and fix nothing more. A check that still runs during the acceptance may leave a folder of cache files behind, which nothing reads.

**Figures.** The forecast is 1h of agent time, lowered from flai's 1h15m because six like fixes took 40 to 58 minutes. The cost of delay is 27.50 USD a week, from flai's input of 11 minutes lost a week.

**Assumptions.**

- No ADR: the story corrects a failure and sets no new rule for the project. The story's agent may write one if it finds otherwise.
- The story waits for no other. S-1150 changes two of the same files, and a trial merge judges that.
