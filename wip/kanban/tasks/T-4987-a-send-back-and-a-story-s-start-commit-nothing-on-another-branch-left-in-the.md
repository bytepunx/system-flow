---
id: T-4987
type: task
nature: remediation
title: A send-back and a story's start commit nothing on another branch left in the main checkout, and record main's own head
status: backlog
parent: S-1150
owner: alex
created: 2027-01-02T10:47:46Z
updated: 2027-01-02T10:47:46Z
transitions: []
stream: S-1150
tags: [cli, go]
touches: [flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go, flai/internal/issues/stories.go, flai/internal/issues/stories_test.go]
after: [T-4983]
---
# T-4987 A send-back and a story's start commit nothing on another branch left in the main checkout, and record main's own head

## Work

Two steps commit in the main checkout outside an acceptance, on whatever branch is there:

- `Writes.commit` in `flai/internal/sendback/sendback.go` commits what a send-back wrote under `wip` (ADR-0360). Off main it must commit nothing and answer an error naming the files, the branch, main, and Ops › Main checkout, beside its check for an unfinished rebase. The send-back stands, and its caller warns, as for any commit that fails.
- `CommitRemediated` in `flai/internal/issues/stories.go` commits the issue files of the issues a story remediates before its branch is cut (ADR-0352). Off main it must stage and commit nothing. `BeforeNewBranch` warns, and the story still starts, on a branch cut from main. Its warning says "on the main branch", so name the branch checked out there.

Then `MainHead` in `sendback.go` answers `git rev-parse HEAD` of the main checkout as main's head. The conflict log keeps it, and `Repeat` judges by it whether a send-back repeats the last one. Make it the head of the project's main branch.

It waits for T-4983, whose `MainBranch` names main. It shares no file with T-4985 and T-4986, so the three run together.

## Done when

- Tests with real git cover each commit with another branch checked out and with a detached HEAD: no commit is made on any branch, nothing is staged, the files stay as they were, and the warning names the branch and main. The send-back and the start still succeed.
- Tests cover each on main, where it commits as before.
- `MainHead` answers main's head while another branch is checked out, and nothing when git cannot say. `Repeat` finds a repeated send-back while the checkout is off main.
- `flai test` passes on the changed paths.

## Notes
