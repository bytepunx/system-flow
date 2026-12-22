---
id: ADR-0400
title: "A story's rebase that stops on conflicts flai cannot settle becomes a rebase merge on ADR-0398's block, decision, and conversation model, which the merger settles in the story's worktree behind the rebase-merge host action, and the rebase continues once every file is approved, while each place that rebases keeps today's behaviour when the merger cannot run"
status: accepted
date: 2026-12-22
supersedes: []
superseded_by: []
refines: [ADR-0248, ADR-0313, ADR-0398]
topics: [flai, cli, template, workflow, acceptance]
---

# ADR-0400 A story's rebase that stops on conflicts flai cannot settle becomes a rebase merge on ADR-0398's block, decision, and conversation model, which the merger settles in the story's worktree behind the rebase-merge host action, and the rebase continues once every file is approved, while each place that rebases keeps today's behaviour when the merger cannot run

## Context

S-1027 asks that a story reach review only once its branch has rebased onto main cleanly, and that the merger agent resolve a rebase's conflicts. A story's rebase onto main stops on conflicts in four places:

| Place | What it does on a stop |
|-------|------------------------|
| The story's agent's `flai stream sync`, and `task_done`'s sync | Leaves the rebase waiting in the worktree; the agent resolves each path, `git add`s it, and syncs again ([ADR-0294](0294-flai-stream-sync-continues-a-rebase-whose-stop-the-agent-resolved-and-staged.md)) |
| Rebase and resolve, a flai serve job | Aborts the rebase and sends the story back through ADR-0248's thread ([ADR-0313](0313-rebase-and-resolve-runs-as-a-flai-serve-job-that-rebases-a-review-story-s.md) §3, §6) |
| The validating lane's state job | Aborts the rebase and sends the story back with the lane's send-back ([ADR-0394](0394-a-validating-lane-a-state-of-the-waiting-kind-after-review-with-a-wip-limit-of.md)) |
| `flai accept` | Aborts the rebase and sends the story back ([ADR-0248](0248-every-acceptance-commits-the-main-checkout-s-uncommitted-files-under-wip-design.md)) |

Before any of them stops, `resolvable` in `flai/internal/storygit/sync.go` settles what flai can: generated files, issue files, and markdown merged by sections. What is left needs judgement. Each send-back starts the story's agent on a thread to resolve it, which spends an agent's session and a trip back through review on a merge.

[ADR-0398](0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md) built, for a template upgrade, what such a merge needs: three copies of each file, blocks classed from them, a decision and a conversation per block, and the merger, a role that settles blocks in a worktree and records each with `flai upgrade resolve` and a note, or answers on a block with `flai upgrade block --say`. All of it is bound to the one upgrade session under `.flai-cache/upgrade/`, to the upgrade's worktree, and to the `template-upgrade` host action.

TH-1567 asked the operator how the merger takes over a story's rebase conflicts. The orchestrator recommended option A, approval B, all four places, and the dashboard's merge page as a story of its own. The operator confirmed the recommendation on 2026-12-22.

## Decision

**A story's rebase that stops on conflicts flai cannot settle becomes a rebase merge on ADR-0398's block, decision, and conversation model. The merger settles it in the story's worktree, behind a host action of its own, `rebase-merge`. Once every file is approved, the rebase continues as ADR-0294's resume does. While the merger cannot run, each place that rebases keeps today's behaviour.** This refines ADR-0398, whose session model and merger now serve a story's rebase too; ADR-0313, whose send-back on conflicts becomes starting the merger; and ADR-0248, whose acceptance no longer aborts such a rebase while the merger can run.

### 1. What starts a rebase merge

- A story's rebase onto main stops on conflicts that `resolvable` cannot settle, in any of the four places above (TH-1567, all four places).
- The place records a rebase merge only while the merger can run for the project: flai serve runs, the `rebase-merge` host action is on, and the merger's agent, `roles.merger.agent`, is not disabled. Otherwise §6 applies.
- It leaves the rebase waiting at the stop in the story's worktree, and does not abort it.

### 2. The rebase merge

- flai records it in the main checkout under `.flai-cache/merge/S-nnnn/`, git-ignored and never committed, as it keeps an upgrade's state under `.flai-cache/upgrade/` (ADR-0398 §5; TH-1567, option A).
- It records the story, its worktree, its branch, the commit of main the rebase is onto, and the story's commit being replayed.
- For each conflicting path it keeps three copies, taken from the stop's index stages:

| Copy | Index stage | Its part in ADR-0398's model |
|------|-------------|------------------------------|
| base | 1, the common ancestor | base |
| main | 2, ours in a rebase | template: the side laid down first |
| story | 3, the story's commit being replayed | project: the side whose intent is carried over |

- Blocks are classed from the three copies as ADR-0398 §2 and §3 class an upgrade's, so a block's number never changes while the worktree's file is rewritten. Each block has a decision, `open`, `merged`, `restored`, or `approved`, and a conversation, as an upgrade's block does. It is one model, not a second: the code that keeps an upgrade's session keeps a story's merge, over where each keeps its state (TH-1567, option A).
- A rebase that stops again, on a later commit of the story, opens a new round of the same merge, with that stop's paths, copies, and blocks.
- The merge moves under `.flai-cache/merge/finished/` once the rebase completes or is aborted. `git rebase --abort` in the story's worktree stays the way back (ADR-0294).

### 3. The merger

- flai serve starts the merger once for each round of a story's merge, and again for a block whose conversation awaits it, by the rules it starts the merger by for an upgrade: once per message, and one merger run per project at a time ([strategic-agents.md § The merger](../system/strategic-agents.md#the-merger-s-1018); TH-1567, option A).
- Its run is scoped to that story's worktree under `.flai-cache/worktrees/` and to the round's conflicting paths. flai guard refuses its edits to every other file of the story, to every other story's worktree, and its git writes.
- For each open block it rewrites the section in the worktree so that the story's change holds over main. It records the block with `flai upgrade resolve --story S-nnnn <path> <block> --note "<how>"`, or, when only the operator can settle it, with `--open --note "<why>"`. It answers a block's conversation with `flai upgrade block --story S-nnnn <path> <block> --say "<reply>"`.
- It stages, commits, continues, and aborts nothing. It runs `flai upgrade block` with `--say` alone: restoring and approving a block are the operator's, as for an upgrade (ADR-0398 §4).
- Its role file, `merger.md`, names the story's rebase merge as its second action, with the story's worktree among its `files`.

### 4. Approval

- A file whose blocks all have a decision that settles them, with none open, is approved at once. A file the merger settles fully needs no one (TH-1567, approval B).
- An open block waits for the operator. The operator restores it, approves it as it is on disk, or asks the merger on its conversation to merge it otherwise. Once no block of the file is open, the file is approved.
- Once every file of the round is approved, flai stages them with `git add` in the story's worktree. The stop is then resolved as ADR-0294 §1 defines it, and the next `flai stream sync` continues the rebase and settles later stops as its own rebase does. A later stop that `resolvable` cannot settle opens the next round.
- Before then, `flai stream sync` refuses, naming the merge and what still waits.
- The story stays in in-progress, or returns to it, and its agent closes out again over the rebased branch (TH-1567, approval B).

### 5. The four places

| Place | While the merger can run |
|-------|--------------------------|
| The agent's `flai stream sync`, and `task_done`'s sync | Records the merge, leaves the rebase waiting, and reports that the merger has it, naming the merge. `scripts/close-out.sh` stops on that report as it stops on a conflict. |
| Rebase and resolve | Records the merge and leaves the rebase waiting, in place of ADR-0313 §3's abort. It sends the story back as ADR-0313 §6 does, with a thread that says the merger has its conflicts and names the merge. |
| The validating lane's state job | Records the merge and leaves the rebase waiting, and sends the story back with the lane's send-back and the same thread. |
| `flai accept` | Records the merge from its stop and leaves the rebase waiting in the story's worktree, in place of ADR-0248's abort, so that the merger works on the story's branch. It sends the story back as ADR-0248 does, with the same thread. |

So ADR-0313 §6's send-back on conflicts becomes starting the merger: the job's outcome is still `sent back`, its thread names the merge, and the merger settles the conflicts, not the story's agent (TH-1567). Its send-back on a close-out that stops at a step or fails is unchanged.

### 6. The fallback

While the merger cannot run, with no flai serve, the `rebase-merge` action off, or the merger's agent disabled, no merge is recorded, and each place keeps today's behaviour. The agent's sync leaves the rebase for the agent to resolve and sync again. The jobs and `flai accept` abort the rebase and send the story back. ADR-0398 §4 gives an upgrade session the same fallback (TH-1567, all four places).

### 7. The host action

- `rebase-merge` is a host action of its own, off by default. It gates the merger's runs on a story's merge and the host write that decides a block of one (TH-1567).
- It is not `template-upgrade`, whose consent text promises the merger works only in the upgrade's worktree. `rebase-merge`'s consent text says the merger edits the conflicting paths of a story's worktree.

### 8. Commands and host methods

The merger and the operator use the upgrade's commands with `--story S-nnnn`, which selects the story's rebase merge in place of the template upgrade session. Output and `--json` keep their shape, with the story added. Without `--story` each command works on the upgrade session as before.

The dashboard's merge page is a story of its own (TH-1567, the split). It reads and writes a story's merge through three host methods:

| Command | Host method | Host action | What it does |
|---------|-------------|-------------|--------------|
| `flai upgrade status --story S-nnnn` | `merge.status` with `{story}` | none | The merge, its round, its files with their status, and its blocks with their decisions |
| `flai upgrade status --story S-nnnn <path>` | `merge.file` with `{story, path}` | none | A file's blocks, with their three copies, decisions, notes, and conversations, and its lines with their classes, as `upgrade.file` answers for an upgrade's file |
| `flai upgrade block --story S-nnnn <path> <block> --restore \| --approve \| --say` | `merge.block` with `{story, path, block, action, text}` | `rebase-merge` | Restores, approves, or says on a block, as `upgrade.block` does (§4); a restore or approve that leaves every file approved stages them |
| `flai upgrade resolve --story S-nnnn <path> <block> --note [--open]` | none | `rebase-merge` | The merger records a block (§3) |

The methods are `merge.*`, not `upgrade.*` with a story: a host method is gated by one host action, and the `upgrade.*` methods keep theirs, `template-upgrade`, and their params.

### 9. What keeps the story out of review

The `rebased` workflow rule refuses the move from in-progress to review while the story's branch lacks a commit of main outside flai's folders, or a rebase is unfinished in its worktree ([workflow.md § Transitions and who makes them](../system/workflow.md#transitions-and-who-makes-them)). A story whose merge is open has an unfinished rebase, so it reaches review only once every file is approved and the rebase has completed.

## Consequences

- A conflict that needs judgement no longer costs the story's agent a session or the story a trip back through review: the merger settles it, and the agent closes out over the result.
- The operator is asked only about the blocks the merger leaves open. Safety comes from the steps after the rebase: the agent's tests and close-out, the `rebased` rule, and the acceptance's verify (TH-1567, approval B).
- One model serves both kinds of merge, so a change to how blocks are classed or decided changes both.
- Nothing changes until the operator turns `rebase-merge` on.
- A story's agent started on a send-back thread while its merge is open can do nothing with the conflicting paths: its sync refuses until every file is approved.
- The operator settles an open block with `flai upgrade block --story` in a shell, or through `merge.block`.
- `.flai-cache/merge/` is lost with the cache. The rebase still waits in the worktree, so `git rebase --abort` and a fresh sync recover.

## Alternatives considered

- **Approval C: the operator approves every file, as in an upgrade.** Safer, but it puts the operator in every conflicting rebase, the bottleneck S-1027 removes (TH-1567).
- **Only flai serve's jobs, not the agent's own sync.** The agent would keep spending its session on merges, and S-1027's goal sends every rebase that stops on conflicts to the merger (TH-1567).
- **One story for the flai side and the dashboard's page.** About three to four times a usual story; work-management says to split a story that grows (TH-1567).
- **A second block model for a story's merge.** Two models would drift, and the merger would learn two sets of commands (TH-1567).
- **The `template-upgrade` host action for both.** Its consent text promises the merger works only in the upgrade's worktree (TH-1567).
- **Commands of their own, such as `flai merge`.** The merger's role file and its guard already know `flai upgrade status`, `resolve`, and `block`; a flag that selects the session keeps one set.
- **`upgrade.*` host methods with an optional story.** Their host action would depend on their params, and their strict params would change for every caller.
- **Abort the rebase and record the merge from the aborted stop's copies.** The merger would have no stopped rebase to settle, and the next sync would stop at the same place again.
