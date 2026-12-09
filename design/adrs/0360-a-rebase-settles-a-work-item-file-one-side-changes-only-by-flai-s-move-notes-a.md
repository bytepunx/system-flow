---
id: ADR-0360
title: "A rebase settles a work item file one side changes only by flai's move notes, a send-back commits what it wrote to the main checkout and asks the operator when it repeats over flai's own commits, and flai verify's sync step trial-merges the branch over the main checkout's pending shared files"
status: accepted
date: 2026-12-09
supersedes: []
superseded_by: []
refines: [ADR-0248, ADR-0313]
topics: [flai, cli, acceptance, stream-sync, verify, git]
---

# ADR-0360 A rebase settles a work item file one side changes only by flai's move notes, a send-back commits what it wrote to the main checkout and asks the operator when it repeats over flai's own commits, and flai verify's sync step trial-merges the branch over the main checkout's pending shared files

## Context

[ADR-0248](0248-every-acceptance-commits-the-main-checkout-s-uncommitted-files-under-wip-design.md) has every acceptance commit the main checkout's shared set, its uncommitted files under `wip`, `design`, and `claims.shared`, before it rebases the story's branch. When the rebase stops on conflicts that flai's merges do not settle, the acceptance sends the story back to its agent: it moves the story to in-progress as `flai` and opens a thread. [ADR-0313](0313-rebase-and-resolve-runs-as-a-flai-serve-job-that-rebases-a-review-story-s.md)'s rebase and resolve job sends a story back the same way, and so does the merge queue's batch.

A move with a reason appends a line to the end of the item's body, under `## Notes`: `- <time>: moved to in-progress: <reason>`. The send-back's move writes that line after the acceptance has committed the shared set, or with no acceptance at all. So the line stayed uncommitted in the main checkout. The story's agent synced onto a main without it, and moved the story to review again. The next acceptance committed the line with the shared set. Its rebase then stopped on the story file, because the branch's own change sat at the same place, at the end of the file. The story was sent back again, and that send-back wrote another line.

In one project on 2026-12-09 a story was sent back nine times this way, each time on its own story file alone, until the operator rewrote its branch by hand (S-0922). Three things let the loop run:

- No rebase settled a work item file, although one side's change was only flai's own move notes.
- `flai verify`'s sync step checked only that the branch contains main. It did not check main with what the acceptance commits first, so every close-out passed.
- Nothing noticed that the story was sent back over the same conflict with nothing new on main.

## Decision

A rebase settles a work item file one side changes only by flai's move notes. A send-back commits what it wrote to the main checkout, and asks the operator when it repeats over flai's own commits. `flai verify`'s sync step trial-merges the branch over the main checkout's pending shared files.

1. **The work item merge.** Every rebase that settles a stop on the generated files, the issue files, the shared markdown files, and the Go files ([ADR-0098](0098-flai-stream-sync-and-flai-accept-regenerate-design-issues-summary-md-when-a.md), [ADR-0126](0126-a-rebase-of-a-story-branch-merges-an-issue-file-both-sides-changed-by-its.md), [ADR-0175](0175-a-rebase-that-stops-on-a-markdown-file-inside-the-manifest-s-shared-paths.md), [ADR-0326](0326-a-rebase-that-stops-on-a-go-file-merges-it-by-top-level-declarations-when-each.md)) also settles a stop on a work item file. A work item file is a markdown file directly in the `epics`, `stories`, or `tasks` folder of `kanban` under the manifest's `wip` folder.
   - **When it settles.** One side's body must be the merge base's with only move notes appended at its end. A move note is a line `- <RFC 3339 UTC time>: moved to <state>: <reason>`. When the base has no `## Notes` heading, the heading the first note adds counts as part of the append, but then the other side's body must be the base's. Otherwise the other side's body may change in any way.
   - **The body.** The bodies merge by lines. At one place, main's lines come first, then the story's.
   - **The front matter.** It merges key by key. A key one side changes takes that side's value. `updated`, when both sides change it, takes the later time. Any other key both sides change differently, `transitions` included, leaves the file unsettled.
   - **The result.** It must parse as a work item with an `id`. A file that does not settle leaves the stop to the agent, as any other path does.
   - **The trial merge.** The trial merge between two open stories still reports a work item file, since this merge can fail.
2. **The committed send-back.** The acceptance's send-back, the rebase and resolve job's, and the merge queue's commit what they wrote to the main checkout.
   - **Before.** Before the send-back writes, flai reads the main checkout's uncommitted paths under the `wip` folder.
   - **After.** Once the move and the thread are written, flai commits on the main branch, by path, each path under `wip` that is uncommitted now and was not before. It commits the story's file and its thread's file too, even when they were uncommitted before. The subject is `chore: [S-nnnn] send back to its agent`, and the main checkout's hooks run.
   - **The rest.** Every other uncommitted file stays as it was, staged or not.
   - **When it does not commit.** While a rebase is unfinished in the main checkout it commits nothing. A commit that fails is logged as a warning, and the send-back stands. The next acceptance then commits the files as ADR-0248 has it.
3. **The repeat.** A send-back over the same conflict, with only flai's commits on main since the last, asks the operator.
   - **The conflict log.** A line of the conflict log gains `main`, main's head commit when the line was written. The acceptance's line, `where: accept`, records it. The rebase and resolve job's send-back over a rebase that stopped writes a line of its own, with the new `where` value `resolve`, and records it too. The job's own `flai stream sync` already wrote a `sync` line for that stop, so `flai stats` does not count `resolve` lines ([metrics.md](../system/metrics.md#coordination)).
   - **What a repeat is.** A send-back is a repeat when the newest earlier `accept` or `resolve` line of the same story, with the same set of paths, records a `main`, and every commit on main from that head to this one changes only paths under flai's folders ([ADR-0342](0342-the-close-out-s-sync-step-its-last-check-its-reuse-across-a-clean-rebase-and.md)). The story's agent then synced onto nothing new, and its rebase cannot settle the conflict alone. A line written before this decision has no `main`, so the send-back after it is no repeat.
   - **What a repeat does.** flai writes on the send-back's thread an entry that opens `Sent back again over the same conflict: this thread awaits the operator.` It names both send-backs with their times and main's heads, and the paths. The entry is flai's, so the thread awaits the operator ([ADR-0181](0181-a-thread-awaits-an-agent-only-when-the-agent-takes-part-in-it-or-it-is-on-the.md)).
   - **flai serve.** It still starts the story's agent on the thread, and tells it to leave the thread to the operator. It does not resolve the thread when the story is back in review, so the thread holds the orchestrator's next acceptance until the operator resolves it.
   - **The merge queue.** Its send-back writes no conflict line and is never a repeat.
4. **The verify trial.** `flai verify`'s sync step, once the branch contains main as ADR-0342 judges it, trial-merges the branch onto main as the next acceptance will rebase it.
   - **The trial.** flai lays the main checkout's pending shared-set files over main in a scratch commit, as the acceptance commits them before it rebases. It writes that commit through an index of its own in a temporary git folder, so the main checkout's index, files, and refs do not change. It then merges the branch onto it with `git merge-tree --write-tree`, which needs git 2.38 or newer.
   - **What fails the step.** A conflict fails the step and names the paths. The step says to run `flai stream sync S-nnnn` once the pending files are committed, or to move the branch's change off those paths.
   - **What it leaves out.** Generated files, issue files, and work item files the work item merge settles are not reported. Go files and markdown files the section merge takes are reported, since those merges can fail.
   - **When it does not run.** With nothing pending, or a main checkout whose status git cannot read, no trial runs. A git older than 2.38, or a repository whose objects cannot be written, as in a story's container, which mounts `.git` read-only ([ADR-0246](0246-a-container-that-runs-a-story-s-agent-mounts-the-main-checkout-s-git-read-only.md)), passes the step with a note saying so.
   - **Where it runs.** It runs in a full `flai verify`, in `--sync-only`, which is the close-out's last check, and in the acceptance's verify.

This refines ADR-0248, whose send-back now commits what it writes, and ADR-0313, whose job's send-back records its conflict and may ask the operator.

## Consequences

- A send-back's move note no longer stops the next acceptance. It is on main before the agent syncs, and where it is not, the work item merge settles it.
- Main gains one commit for each send-back.
- A loop the merge and the commit do not break reaches the operator on its second round, not its ninth.
- The story's agent learns at its close-out that the acceptance would stop, not from a send-back.
- A repeat's thread holds the orchestrator's acceptance of the story until the operator resolves it.
- The close-out's sync step runs a `git merge-tree` whenever the main checkout has pending shared files.
- A work item file both sides change beyond move notes still stops a rebase, and goes to the agent as before.

## Alternatives considered

- **Write the send-back's reason where the branch never writes.** A move's reason belongs in Notes for every move, and the transition is in the front matter, which the branch's own moves change too. Lost.
- **Only commit the send-back's writes.** A commit that fails, or one skipped during an unfinished rebase, leaves the line uncommitted, and a branch may already hold an older conflict. The merge settles what the commit misses. Lost.
- **Escalate after a count of send-backs.** A count escalates a story whose main moved for real. Comparing main's commits says whether the agent had anything new to sync onto. Lost.
- **Commit the main checkout's pending files from `flai verify`.** Verify runs in the story's worktree, often in a container, and committing the main checkout is the acceptance's work. Lost.
- **Rebase the worktree in `flai verify` to test the acceptance's rebase.** It would change the branch the close-out verifies. A trial merge writes nothing. Lost.
