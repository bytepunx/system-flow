---
id: I-0407
title: flai stream sync panics while continuing a rebase whose stop the agent resolved, and leaves the rebase stopped at the next commit
class: defect
status: closed
count: 1
cost: 5m
first_reported: 2026-11-18T13:08:06Z
last_reported: 2026-11-18T13:08:06Z
updated: 2026-11-29T01:11:56Z
---

# I-0407 flai stream sync panics while continuing a rebase whose stop the agent resolved, and leaves the rebase stopped at the next commit

## Description
flai stream sync panics while continuing a rebase whose stop the agent resolved, and leaves the rebase stopped at the next commit

## Instances

### 2026-11-18T13:08:06Z
Story: S-0809.
S-0809, sent back by TH-1315: the rebase of story/S-0809 onto main (after S-0807's acceptance) stopped on flai/internal/verify/select.go, story.go, and story_test.go. I took main's side with git checkout --ours, git add-ed the three files, and ran scripts/flai.sh stream sync S-0809 (the tree's flai, built from the branch). It exited with a Go panic: the goroutine trace ran through storygit.Sync (flai/internal/storygit/sync.go:549, its call to Rebase) from newStreamSyncCmd (flai/cmd/stream.go:302); the panic's own message scrolled out of the 15 lines I kept, so its first frame is not recorded. Git was then left mid-rebase, stopped on the next commit's conflicts in design/system/flai-cli.md and design/system/workflow.md, which git rebase had met after the continue. Running flai stream sync again reported those two paths as unresolved, and the sync after they were resolved finished cleanly. So the continue went on, but the panic hid the second stop's message: an agent that reads only the exit sees a crash, not the paths to resolve.

## Remediation

Story S-0848 remediates this issue, created from it at 2026-11-21T17:20:23Z.
Closed 2026-11-29T01:11:56Z: S-0848. The panic was the section merge's: merge3 in flai/internal/storygit/mdmerge.go took ours' hunk first whenever it was an insertion, so an insertion of main's just after the lines the replayed commit changed, or below its insertion, went first and the next hunk sliced base backwards. T-3615 takes the hunk that starts first, and of two at one place the insertion, with four cases of TestMergeMarkdownSettles that reproduce it. T-3616 runs each stop's merge and writing through unpanicked in ContinueOverResolved, so any resolver that panics leaves the stop waiting and the sync reports its paths instead of crashing.
