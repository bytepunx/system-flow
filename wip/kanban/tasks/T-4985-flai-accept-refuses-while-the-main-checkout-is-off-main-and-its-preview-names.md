---
id: T-4985
type: task
nature: remediation
title: flai accept refuses while the main checkout is off main, and its preview names the branch and the way back
status: backlog
parent: S-1150
owner: alex
created: 2027-01-02T10:47:31Z
updated: 2027-01-02T10:51:52Z
transitions: []
stream: S-1150
tags: [cli, go]
touches: [flai/internal/preview/accept.go, flai/internal/preview/accept_off_main_test.go, flai/cmd/accept.go, flai/cmd/branch.go, flai/cmd/accept_off_main_test.go]
after: [T-4983]
---
# T-4985 flai accept refuses while the main checkout is off main, and its preview names the branch and the way back

## Work

An acceptance merges and commits in the main checkout: `mergeStoryBranch` in `flai/cmd/branch.go`, `catchUpMain` in `cmd/accept_remote.go` under pull-request acceptance, and the acceptance commit in `cmd/accept.go`. All of them must wait while the checkout is off main.

- Add the blocker `off_main` to the preview in `flai/internal/preview/accept.go`, by `storygit.RequireOnMain`. Its words name the branch checked out, or none, main, and the page Ops › Main checkout (`actions.MainCheckoutPage`). They also say what to do when flai guessed main wrongly, with a remote and with none, in the words T-4983 gave `OffMainError`. `main_update.go` in `flai/internal/hostapi` already words a refusal of this kind.
- It holds every acceptance that lands: the operator's, the orchestrator's among its own blockers with its code, `--batch`, `--lane`, a resumed acceptance whose commit is missing, and a story with no branch, whose commit still goes to the main checkout.
- It does not hold the operator's approval of a story for the validating lane: the approval is kept, and the lane waits.
- `ResolveClears` must not count it: no rebase and close-out puts the checkout back.
- Check again in `mergeStoryBranch` just before the merge, since the branch may change between the preview and the merge.

Put the tests in the two new files named in the touches, apart from the hub `accept_test.go`.

It waits for T-4983: until then `MainBranch` answers the branch checked out, and the preview's other reads are against it.

## Done when

- Tests with real git cover the refusal with another branch and with a detached HEAD. Each finds the story's state, the board, both branches, and the worktree as they were.
- They cover each kind of acceptance above, a checkout that leaves main between the preview and the merge, and git that cannot tell which branch is main.
- A project on `develop` with an unused `main` and no remote is refused with the rename named, and the same acceptance lands on `develop` after it.
- They cover the success path: back on main, the same acceptance lands on main. They cover a lane approval off main, which is kept.
- `flai accept <story> --dry-run --json` carries the code and the words.
- `flai test` passes on the changed paths.

## Notes
