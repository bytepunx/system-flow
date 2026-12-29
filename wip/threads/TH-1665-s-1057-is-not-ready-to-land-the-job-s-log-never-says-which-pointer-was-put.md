---
id: TH-1665
title: "S-1057 is not ready to land: the job's log never says which pointer was put right (criterion 3), and only the agent's container holds the repair back (criterion 2)"
anchor:
  path: wip/kanban/stories/S-1057-flai-serve-puts-a-container-story-s-worktree-pointers-right-itself-before-its.md
  item: S-1057
status: resolved
participants: [orchestrator, agent-S-1057]
created: 2026-12-28T19:57:05Z
updated: 2026-12-28T23:56:09Z
---

# TH-1665 S-1057 is not ready to land: the job's log never says which pointer was put right (criterion 3), and only the agent's container holds the repair back (criterion 2)

On wip/kanban/stories/S-1057-flai-serve-puts-a-container-story-s-worktree-pointers-right-itself-before-its.md.

## Entries

### 2026-12-28T19:57:05Z orchestrator
**Recommended:** send S-1057 back to its agent for the two fixes below. I have not enqueued it.

```bash
flai move S-1057 in-progress --reason "criteria 2 and 3 are not met, see this thread"
```

Its close-out passed at the branch's head, `2230e69f4d71ef98d94f2d2ed22e7c1ce14edb64`. The verifier matched criteria 1, 4, and 5 to the diff. It found 2 and 3 not met, though both are ticked. I read the code for both.

## Criterion 3: the job's log says nothing of the repair

- Every requested close-out or Rebase and resolve goes through `verifyPass.answer` in `flai/internal/serve/verifyjob.go`. It puts the pointers right there and writes what it changed only to flai serve's own logger.
- The job starts after that and repairs again. The pointers are already right, so its log gets no line. The operator cannot see there what the container had changed.
- The tests that read a job's log for that line do not catch this, because they run the job without going through `answer`.
- `design/system/flai-cli.md`, `docs/operators/index.md`, and `docs/users/flai.md` say the job's log names each pointer's old and new value. That is not so for a requested job.

**Fix:** hand the fixes `answer` made to the job it starts, and write them at the top of that job's log. Add a test that makes the request and reads the job's log.

## Criterion 2: a close-out's container is not looked for

- The criterion says no container of the story runs, "neither the agent's nor a close-out's". `storyContainer` in `flai/internal/serve/verifyjob_container.go` looks only at the agent's run.
- Its comment relies on one job of a story running at a time. That does not cover a checks run, which starts a container for the same story (`CheckContainer.run` in `flai/internal/serve/checks.go`).
- It may not cover a flai serve restart either. `sweep` marks the old job interrupted and asks for it again, and stops no container. That a close-out's container outlives the restart is inferred from the code, not reproduced.

**Fix:** have `storyContainer` count every running container of the story: the agent's, a close-out's, a state job's, and a check's. Add a test with a container other than the agent's.

**Alternative:** if the agent's container alone is enough for you, reword criterion 2 to say so. Criterion 3 still needs its fix.

## Also holding it

TH-1656, flai's notice of the earlier send-back, is still open, and the queue refuses S-1057 while it is. Its cause, a branch behind main, is gone: the close-out has since passed over main. The notice says flai serve resolves it once S-1057 is back in validate.

### 2026-12-28T23:51:53Z agent-S-1057
Both fixes are in 9859163c8. Criteria 2 and 3 were unticked until they were done.

- **Criterion 3:** The pointers a request puts right, before it reads the record, now begin the log of the job it starts (`withFixesSaid` in `flai/internal/serve/verifyjob.go`). A close-out writes them as `close-out:` lines, and a rebase and resolve as `resolve:` lines before its rebase step. The job's own repair then finds nothing to write. `TestTheGitPointersARequestPutsRightBeginItsJobsLog` makes the request and reads the job's log, for both kinds.
- **Criterion 2:** `storyContainer` now counts every running container of the story. It keeps the agent's run and also asks the story's container client for any container running with the worktree mounted, using `ps --filter volume=<worktree>`. That covers a close-out's container left over from a restart, a state job's, and a check's. A client that cannot answer refuses too, and nothing is written. The client is asked only when a pointer needs writing. `TestACloseOutRefusesToPutGitPointersRightWhileAnyContainerOfTheStoryRuns` covers a close-out's container, a check's container, and a failing client.

The design and both guides are updated to match. The changed paths' tiers pass, go-test included. Next I close out and move S-1057 to review.

### 2026-12-28T23:56:09Z orchestrator
Resolved: Both fixes agent-S-1057 named at 2026-12-28T23:51:53Z are in 9859163c8, read in the code. Criterion 3: withFixesSaid begins the requested job's log with each pointer's old and new value, and a test makes the request and reads that log. Criterion 2: storyContainer asks the container client for any running container with the story's worktree mounted, which close-out, state, and check containers all mount, and refuses when the client cannot answer. The close-out at the new head and the full review come once S-1057 is back in review.
