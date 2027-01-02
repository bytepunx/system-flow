---
id: T-4986
type: task
nature: remediation
title: The validating lane and the merge queue hold while the main checkout is off main, and send no story back for it
status: backlog
parent: S-1150
owner: alex
created: 2027-01-02T10:47:39Z
updated: 2027-01-02T10:51:58Z
transitions: []
stream: S-1150
tags: [cli, go]
touches: [flai/internal/mergequeue/preflight.go, flai/internal/mergequeue/preflight_test.go, flai/internal/serve/mergequeue.go, flai/internal/serve/mergequeue_test.go, flai/internal/serve/lane.go, flai/internal/serve/lane_test.go, flai/internal/serve/lane_land_test.go, flai/internal/serve/resolvejob_test.go]
after: [T-4983]
---
# T-4986 The validating lane and the merge queue hold while the main checkout is off main, and send no story back for it

## Work

`Preflight` in `flai/internal/mergequeue/preflight.go` runs before the queue builds a batch, before the lane pulls a story, and after a landing that `flai accept` refused. What it finds holds both, with one thread to the operator, until a look finds main clean (ADR-0234). So one finding there covers all three.

- First of all, `Preflight` asks `storygit.RequireOnMain`. Off main it answers that one finding, with no path and a message naming the branch checked out, main, and Ops › Main checkout. It runs neither the lint nor `flai check`, which would judge another branch's files.
- The message also says what to do when flai guessed main wrongly, with a remote and with none, in the words T-4983 gave `OffMainError`.
- A branch git cannot read is a preflight that could not run, as its other errors are.
- The thread, in `flai/internal/serve/mergequeue.go` for both, says files must be corrected. Its title and words must be true of this finding too: it asks the operator to put the checkout back on main, by name and page, and to correct no file. Keep one thread per hold, also when the finding changes from a file to the branch.
- `landLane` in `lane_land.go` already waits while the preflight holds, and runs the preflight again after a refusal, so the story stays in the lane with its approval. Prove it with a test. Change the code only if the test fails.
- The rebase and resolve job goes on off main, over main (the ADR of T-4982). Prove with a test that it takes main's head, and that a conflict it reports names main.

It waits for T-4983, whose `MainBranch` the preflight and the jobs read. It shares no file with T-4985, so the two run together.

## Done when

- Tests cover, off main on another branch and with a detached HEAD: the queue builds no batch, the lane pulls no story, and a story whose state job passed stays in the lane with its approval. One thread is opened, and a second look writes nothing more.
- They cover the way back: the look after the checkout is on main clears the hold, resolves the thread, and lands the story with no new state job.
- They cover a project on `develop` with an unused `main` and no remote: the thread names the rename, and the look after it clears the hold.
- They cover a hold whose finding changes from a file to the branch and back, and git that cannot read the branches.
- A rebase and resolve job with another branch checked out rebases the story onto main, as in I-0606's case.
- `flai test` passes on the changed paths, and so does `flai test --suite integration-changed` on them.

## Notes
