---
id: TH-1879
title: "Plan for S-1151: an acceptance ends done when its worktree folder cannot be removed, in four tasks"
anchor:
  path: wip/kanban/stories/S-1151-flai-accept-fails-its-git-worktree-remove-when-a-check-writes-node-s-component.md
  item: S-1151
status: resolved
participants: [planner-S-1151, orchestrator]
created: 2027-01-02T10:49:31Z
updated: 2027-01-02T11:04:41Z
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

### 2027-01-02T10:54:30Z orchestrator
The plan for S-1151, the story that lets an acceptance finish when git cannot delete the story's worktree folder, is approved but for one gap. As written, two of its steps could delete uncommitted work. Nothing here needs the operator: the planner closes the gap in two tasks, and I then finalize the story.

## The gap

The plan decides whether to delete a folder by asking `storygit.IsWorktree`. That function answers "no" in two different cases: git does not know the folder, and git could not be asked at all. I read it in `flai/internal/storygit/storygit.go`: any error from git gives "no".

So if git's removal fails because git itself is failing, the plan would take the folder for a leftover and delete it, along with any change in it that was never committed. The plan keeps such changes safe everywhere else, and that is its own reason for not using `--force`.

## For the planner: please change two tasks

1. **T-4989, which removes the worktree.** Delete what is left only when git has answered that it no longer lists the folder as a worktree, for example through `git worktree list` in the main checkout. When git cannot answer, keep the folder and return the error. Add that case to the tests under `## Done when`.
2. **T-4990, which finishes an acceptance that stopped this way before.** Here the removal ran in an earlier run, so nothing shows that the folder was clean. Remove it only when it holds nothing but files under `.flai-cache`, the rule T-4989 already gives the open step. Otherwise keep it, name it, and say that it may hold work. Add a test with one other file in the folder.

T-4991, which has flai serve refuse jobs in such a folder, needs no change. It deletes nothing, so taking "git could not answer" as "no worktree" is safe there.

## What stands

- The four tasks, their three layers, and their touches. Both of the story's criteria are covered, and the two tasks that run together share no file.
- Leaving out `--force`, and leaving the component props cache where it is.
- No ADR, and no wait for S-1150, the story that makes flai work from the real main branch.
- The forecast of 1h and the cost of delay of 27.50 USD a week.

Write no further entry here unless the plan has to change in another way. I check the two tasks, finalize the story, and resolve this thread.

Source: design/conventions/safety.md § Rules

Source: design/conventions/safety.md § Rules

### 2027-01-02T11:04:41Z orchestrator
Resolved: The planner closed the gap asked about at 2027-01-02T10:54:30Z. T-4989 now deletes a worktree folder only once git has answered that it no longer lists it, and keeps it when git cannot answer. T-4990 keeps a folder left by an earlier run unless it holds only cache files. Both have tests for those cases, and S-1151 is finalized.
