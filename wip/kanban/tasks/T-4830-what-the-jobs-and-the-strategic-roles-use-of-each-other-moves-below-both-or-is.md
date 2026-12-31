---
id: T-4830
type: task
nature: improvement
title: What the jobs and the strategic roles use of each other moves below both or is passed in
status: backlog
parent: S-1127
owner: agent
created: 2026-12-31T13:03:30Z
updated: 2026-12-31T13:03:30Z
transitions: []
stream: S-1127
tags: [cli]
touches: [flai/internal/serve/mergequeue.go, flai/internal/serve/lane.go, flai/internal/serve/verifyjob.go, flai/internal/serve/statejob.go, flai/internal/serve/resolvejob.go, flai/internal/serve/autoresolve.go, flai/internal/serve/jobwatch.go, flai/internal/serve/merger.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_reasons.go, flai/internal/serve/upgrade.go, flai/internal/serve/serve.go, flai/domains.yaml]
---
# T-4830 What the jobs and the strategic roles use of each other moves below both or is passed in

## Work

Criterion 2, made ready inside `serve`. It waits for nothing.

The job files use `queueBatches`, `timeoutText`, `servesRoot`, `hostActionOff`, `withActions`, `MergerCanRun`, and `moved` of the roles' files, by the planner's reading. The roles use about ten names of the jobs. Move each plain helper to the base. Pass in each decision of a role's, such as whether the merger can run and what starts it, as a function `serve` sets. What the roles, the upgrade, and the restart call of the jobs stays, as the interface the jobs offer. Move no file of the jobs yet.

## Done when

- No job file names a function of a role's file, and a comment on the jobs' options says what each function passed in answers.
- A job with no merger set behaves as one whose merger cannot run, which a test covers.
- The tests of `./internal/serve` pass unchanged, those that need real git too.

## Notes
