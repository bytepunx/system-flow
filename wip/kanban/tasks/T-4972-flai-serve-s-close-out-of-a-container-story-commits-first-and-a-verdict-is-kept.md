---
id: T-4972
type: task
nature: remediation
title: flai serve's close-out of a container story commits first, and a verdict is kept under a later commit only when that commit adds issue files alone
status: backlog
parent: S-1147
owner: alex
created: 2027-01-02T10:22:40Z
updated: 2027-01-02T10:22:40Z
transitions: []
stream: S-1147
tags: [cli, go, tests]
touches: [flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_container.go, flai/internal/serve/verifyjob_test.go]
after: [T-4969]
---
# T-4972 flai serve's close-out of a container story commits first, and a verdict is kept under a later commit only when that commit adds issue files alone

## Work

- `containerCloseOut.run` in `flai/internal/serve/verifyjob_container.go` mirrors the script's steps for a story whose agent runs in a container. Give it the script's new order: commit what is outstanding before the first round's verify, commit only the recorded issue files after a passing one, and stop, naming the paths, when anything else is outstanding or the head moved. Its git commands keep naming the git dir from the main checkout and running the main checkout's hooks alone (ADR-0274 §3).
- `runJob` in `flai/internal/serve/verifyjob.go` calls `keep` whenever a passed job's head differs from the report's commit. Have it keep the verdict only when the report's run began clean and the commits from the report's commit to the job's change nothing outside the issues folder of the project's design folder. Otherwise keep nothing and log why, so that the next request at that commit runs in place of being answered from the record. This is what protects a project whose worktree still has the older script.

It waits for T-4969, whose ADR gives both rules. It shares no path with the other tasks of its layer. S-1127 moves these files to a package of their own later; it reads nothing from this story.

## Done when

- A test replays I-0519: a job's close-out passes its verify, and its last commit holds an edit made meanwhile. It fails on the code before the fix, and then shows that no verdict is kept at that commit and that the next request starts a job.
- A test shows that a job whose last commit adds only issue files is still answered from the record.
- Tests of the container close-out show the commit before the first verify, the recorded files committed after it, and the stop on an edit made while the verify ran.
- Tests cover the failure cases: a report that began with something uncommitted, and a git that cannot list the paths between the two commits, keep nothing; outstanding work with no message stops before the container starts its verify.
- The tests of the rebase and resolve job and of the state job pass.
- `flai test` passes on the changed paths, and `flai test --suite integration-changed` on the changed Go files.

## Notes
