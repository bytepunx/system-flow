---
id: ADR-0426
title: "A validating lane's state job has flai verify judge the branch over the commit of main its rebase ran over, with --over, and the job alone judges what main brought in since"
status: accepted
date: 2026-12-31
supersedes: []
superseded_by: []
refines: [ADR-0394, ADR-0397]
topics: [cli, workflow, acceptance]
---

# ADR-0426 A validating lane's state job has flai verify judge the branch over the commit of main its rebase ran over, with --over, and the job alone judges what main brought in since

## Context

Two rules judge the same move of main while a story is in the validating lane.

- **The lane's job.** It records `Base`, the commit of main its rebase ran over, and after each step judges what main brought in since. [ADR-0394](0394-a-validating-lane-a-state-of-the-waiting-kind-after-review-with-a-wip-limit-of.md) choice 6 and [ADR-0397](0397-flai-serve-lands-a-story-from-the-validating-lane-with-flai-accept-lane-on-its.md) §4 set the rule: a move that overlaps the story's change set restarts the job, and any other lets it go on.
- **The suite's `flai verify`.** Its sync step stops on a branch that lacks any commit of main that changes a path outside flai's folders ([ADR-0342](0342-the-close-out-s-sync-step-its-last-check-its-reuse-across-a-clean-rebase-and.md)). It reads main's head at the moment the suite starts.

[I-0559](../issues/I-0559-the-validating-lane-s-state-job-sends-a-story-back-when-main-moves-during-its.md) records what that cost. On 2026-12-28 main moved during S-1057's job by paths S-1057 does not change. The job rightly went on, the next suite's sync step stopped, and the job read the stop as a failed suite: it sent the story back and withdrew its approval. A move that does overlap the story has the same fault when it lands just before a suite starts, between the job's last look and the suite's: the story is sent back where it should restart.

## Decision

A validating lane's state job has `flai verify` judge the branch over the commit its rebase ran over, and the job alone judges what main brought in since.

1. **The flag.** `flai verify <story> --over <commit>` names a commit of the main branch. The sync step then asks that the branch contain that commit, in place of main's head, and trial-merges the branch over that commit with the main checkout's pending files laid on it. The report keeps the main branch's name as `base` and has the commit as `base_commit`. A note under the step counts the commits main has after it and says the caller judges them. Every other step, and which tiers run, is as without the flag.
2. **What is refused.** A commit git cannot read, and one main does not contain, are refused with exit status 2, and nothing runs. So is the flag with `--last` or `--job`, which verify nothing here; with `--sync-only`, the last check of a close-out, which must meet main as it is; and with `--as-acceptance`, which judges in `flai verify` the commits this flag leaves to the caller.
3. **Who passes it.** Only the lane's state job, on each suite it runs, on the host and in a story's container, with the `Base` it recorded. When git could not tell that commit, the job passes no flag and the suite judges main's head, as before. A story's own close-out does not pass it: a story still goes to review only with main contained.
4. **Who judges main's moves.** The job, after each step, by ADR-0394 choice 6 and ADR-0397 §4, which stand unchanged. An overlapping move restarts it, whenever in a step it lands. The landing judges main again before it merges.

This refines ADR-0394 and ADR-0397.

### Alternatives considered

- **Pass the existing `--as-acceptance`.** It judges main's moves against the story's last passing report at the worktree's head, which the lane's rebase has just moved, so it would still stop. With such a report it would stop on an overlap that the job restarts for.
- **Read a stop at the sync step as a restart.** The job would run its suites again for moves that cannot reach the story, which ADR-0394 choice 6 rules out, and a busy main would keep a story in the lane.

## Consequences

- A move of main outside the story's change no longer sends a story back from the lane.
- A suite's tiers run on the branch as the job rebased it, so they do not see main's later commits. The job's look after each step and the landing's gate are what stand between such a commit and main, as ADR-0397 §4 already has them.
- An older flai does not know the flag and refuses the command, which fails the suite and sends the story back. Three flais may run a suite:
  - The worktree's `flai.command` ([ADR-0419](0419-when-the-manifest-in-a-story-s-worktree-names-flai-command-the-state-job-runs.md)): one built from the branch knows the flag once the lane's rebase has brought in a main that has it. A project whose `flai.command` runs an older, pinned flai must raise the pin when it upgrades flai serve.
  - The image of a story's container: it is kept at the host's release ([ADR-0295](0295-an-installed-flai-pulls-its-agent-images-by-the-digests-a-signed-list-on-its.md)).
  - flai serve's own flai: it is the one that passes the flag.
