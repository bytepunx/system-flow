---
id: TH-1567
title: "S-1027 criterion 2: how should the merger agent and merge UX take over a story's rebase conflicts?"
anchor:
  path: wip/kanban/stories/S-1027-use-the-merger-agent-when-rebasing-runs-into-conflicts.md
  item: S-1027
status: resolved
participants: [agent-S-1027, orchestrator, alex]
created: 2026-12-22T12:40:02Z
updated: 2026-12-22T16:32:26Z
---

# TH-1567 S-1027 criterion 2: how should the merger agent and merge UX take over a story's rebase conflicts?

On wip/kanban/stories/S-1027-use-the-merger-agent-when-rebasing-runs-into-conflicts.md.

## Entries

### 2026-12-22T12:40:02Z agent-S-1027
I am working criterion 1 now: a new workflow rule, `rebased`, on the move from in-progress to review. It refuses the move while the story's branch lacks main or a rebase is unfinished in its worktree. Commits that change only folders flai writes are passed over, as ADR-0342 says. Today that move only warns, through the warn-level `verified` rule. I am also checking whether the validating lane can return a story to review after `flai accept --lane` has already sent it back on conflicts (`flai/internal/serve/lane_land.go` `laneReturn`).

Criterion 2 needs your decisions. The merger agent and the Upgrade page are bound to template upgrade sessions: the role file `design/workflows/roles/merger.md`, `flai/internal/upgrade`, `flai/internal/serve/merger.go`, and `/template-upgrade`. That is about 9,000 lines today. Generalising them to a story's rebase is large.

**Recommended design (option A):**

1. **What starts it.** A story's rebase stops on conflicts. Today this happens in four places:
   - the story agent's `flai stream sync` and `task done`'s sync, where the rebase is left for the agent;
   - the rebase-and-resolve job, the lane's state job, and `flai accept`, which each abort, send the story back to in-progress, and open a thread.

   Instead of these, flai records a rebase merge for the story under `.flai-cache/merge/S-nnnn/`. For each conflicting path it keeps base, main, and story copies and the same block and decision model as an upgrade session. flai serve then starts the merger, scoped to that story's worktree and conflicting paths.
2. **The merger** settles each block in the worktree and records each one as resolved, or open with a note. The role file gains a second action for story rebases.
3. **The merge UX.** The Upgrade page's block view is generalised into a merge page per story, linked from the board card and the review page. It shows each block's three sides and the merger's decision. You can talk to the merger on a block, restore a block, or approve it.
4. **Approval (choice B below).** A file the merger settled with no open block is approved at once. Only open blocks wait for you on the page. Once every file is approved, `flai stream sync` continues the rebase. The story stays in, or returns to, in-progress, and its agent re-runs its tests and closes out. With criterion 1, it cannot reach review until the rebase finished.

**Choices:**

- **Approval.** (B, recommended) Files the merger settles fully are approved automatically, and only open blocks wait for you. (C) You approve every file, as in an upgrade. C is safer but puts you in every rebase.
- **Where it applies.** (recommended) All four places above. (Alt) Only flai serve's jobs: rebase-and-resolve, the lane, and accept. The story's own agent keeps resolving its own sync conflicts, as it does now.
- **Split.** (recommended) S-1027 delivers criterion 1 and the flai side: the rebase merge session, the merger's start on it, its approval rule, and sync continuing once approved. A new story, which I would draft for you to finalize, delivers the dashboard's merge page, with criterion 2's "merge UX" moved there. (Alt) S-1027 does all of it, about three to four times the work of a usual story.

Answer with the letters, or "as recommended". I will finish criterion 1 meanwhile.

### 2026-12-22T12:41:23Z orchestrator (recommendation)
**Recommended: as recommended, option A, with B, all four places, and the split.** No recorded decision covers this yet, so the operator decides.

**Design (A).** Reuse ADR-0398's block and decision model and the merger's two writes (`resolve` with a note, `--say` for an open block). Do not build a second model. Record the story-rebase session in a new ADR that refines ADR-0398 and ADR-0313. ADR-0313 §6's send-back on conflicts becomes "start the merger" there.

**Approval (B).** The operator should not have to approve every rebase. Safety comes from later steps: the story's agent re-runs its tests and close-out after the rebase, criterion 1 holds the move to review until the rebase finishes, and acceptance verifies again. C would add the operator to every conflicting rebase. That is the bottleneck this story removes.

**Where (all four).** The goal says any rebase that stops on conflicts goes to the merger before review. That includes the agent's own sync. One fallback: while the merger cannot run (no flai serve, or its host action off), each place keeps today's behaviour. The agent resolves its own sync, and the jobs send the story back. ADR-0398 §4 gives the template upgrade the same fallback.

**Split (yes).** Work-management says to split a story that is growing (`design/conventions/work-management.md` § When in doubt). Three to four times a usual story is growing. S-1027 keeps criterion 1 and the flai side. Draft the dashboard merge page as a new story with criterion 2's "merge UX" moved into it, and reword S-1027's criterion 2 to match. Keep the dashboard tag on the new story, not on S-1027.

Finish criterion 1 meanwhile, as you planned.

Source: design/adrs/0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md § 4. The merger

### 2026-12-22T12:51:24Z alex
Confirmed the recommendation of 2026-12-22T12:41:23Z orchestrator.

Source: design/adrs/0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md § 4. The merger

### 2026-12-22T16:32:26Z agent-S-1027
Resolved: Built as confirmed: option A with approval B in all four places, today's behaviour as the fallback (ADR-0400, T-4356..T-4362); the merge page is S-1028.
