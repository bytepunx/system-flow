---
id: T-4990
type: task
nature: remediation
title: An acceptance whose worktree removal fails after the fast-forward still ends done, and one that stopped there before finishes when run again
status: backlog
parent: S-1151
owner: alex
created: 2027-01-02T10:48:48Z
updated: 2027-01-02T10:59:22Z
transitions: []
stream: S-1151
tags: [cli, go, acceptance, tests]
touches: [flai/cmd/branch.go, flai/cmd/accept_remote.go, flai/cmd/accept_test.go, flai/cmd/accept_remote_test.go, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go]
after: [T-4989]
---
# T-4990 An acceptance whose worktree removal fails after the fast-forward still ends done, and one that stopped there before finishes when run again

## Work

- `mergeStoryBranch` in `flai/cmd/branch.go` and `removeStoryCheckout` in `flai/cmd/accept_remote.go` remove the worktree with T-4989's function. A folder that stays is a logged warning naming it and why it stays, and the acceptance goes on to delete the branch, move the story to done, archive, and commit.
- The removal's error stops the acceptance as today, and the folder is kept. It comes when git still lists the worktree, because something was changed in it after the acceptance's own check, or when git cannot say whether it does. Say that main holds the branch already, and carry **Accept** as the step beside it does (`acceptAgain`).
- `mergeStoryBranch` opens with `os.Stat` and then reads `git status` in the folder, which reads the main checkout when the folder has no `.git`. Judge the folder with `storygit.IsWorktree` first. When it says the folder is no worktree, ask T-4989's first function whether git lists it:
  - Git does not list it, and the main branch holds the story's branch already: an earlier acceptance stopped here. Finish it, with T-4989's removal. That run's check of the folder is not known to have passed, so the folder goes only when it holds nothing but files under `.flai-cache`. Otherwise keep it, and have the warning name it and say that it may hold work.
  - Git does not list it, and main does not hold the branch: refuse, name the folder, and carry **Open the narrative**, since the branch cannot be rebased without a worktree.
  - Git lists it, or cannot answer: refuse, name the folder, and delete nothing. Say which of the two it is, and give git's words when it could not answer.
- The worktree check in `flai/internal/preview/accept.go` runs `git rev-parse --git-dir`, which also answers for the main checkout there, and then lists main's changes as the story's. Give it the same cases, so that the preview and the acceptance agree. The `git status` in `flai/cmd/accept_remote.go` needs the same test.

It waits for T-4989, whose functions it calls.

## Done when

- A test with real git reproduces I-0540: an acceptance whose runner writes a file into the worktree as git's removal fails, after the fast-forward, ends with the story done and archived, its acceptance commit on main, the branch deleted, and no folder left. It fails on the code before the fix.
- A test starts from what I-0540's acceptances left, main at the branch's head and a folder with only `.flai-cache` in it, with uncommitted files in the main checkout. Accepting again finishes and removes the folder, and the preview lists no blocker for it.
- A test starts from the same state with one other file in the folder. Accepting again finishes, the folder and the file are still there, and the warning names the folder and says that it may hold work.
- Tests cover the failure cases:
  - a folder that cannot be deleted gives the warning, and the acceptance still commits;
  - a worktree changed between the check and the removal is kept and stops the acceptance with **Accept**;
  - a worktree whose removal fails while git cannot list its worktrees is kept whole and stops the acceptance with **Accept**;
  - a folder that is no worktree, with a branch main does not hold, is refused with **Open the narrative**, names none of main's paths, and merges nothing;
  - a folder git cannot answer for before the merge is refused, and nothing in it is deleted.
- The removal under pull-request acceptance has the same tests. `TestCatchUpAndRemoveFailuresCarryAcceptT4404` states today's words for a failed removal: change what the new behavior changes, and keep the rest.
- `flai test` passes on the changed paths, and `flai test --suite integration-changed` on the changed Go files.

## Notes
