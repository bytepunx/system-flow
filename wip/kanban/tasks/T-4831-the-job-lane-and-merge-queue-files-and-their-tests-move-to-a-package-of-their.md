---
id: T-4831
type: task
nature: improvement
title: The job, lane, and merge queue files and their tests move to a package of their own
status: backlog
parent: S-1127
owner: agent
created: 2026-12-31T13:03:31Z
updated: 2026-12-31T13:04:18Z
transitions: []
stream: S-1127
tags: [cli]
touches: [flai/internal/serve/autoresolve.go, flai/internal/serve/autoresolve_test.go, flai/internal/serve/jobwait.go, flai/internal/serve/jobwait_test.go, flai/internal/serve/jobwatch.go, flai/internal/serve/jobwatch_test.go, flai/internal/serve/landrebase_test.go, flai/internal/serve/landsync.go, flai/internal/serve/landsync_test.go, flai/internal/serve/lane.go, flai/internal/serve/lane_land.go, flai/internal/serve/lane_land_test.go, flai/internal/serve/lane_restart.go, flai/internal/serve/lane_restart_test.go, flai/internal/serve/lane_rework_test.go, flai/internal/serve/lane_test.go, flai/internal/serve/mergequeue.go, flai/internal/serve/mergequeue_test.go, flai/internal/serve/requests.go, flai/internal/serve/requests_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/restart.go, flai/internal/serve/review_wait_test.go, flai/internal/serve/serve.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_flai_test.go, flai/internal/serve/statejob_test.go, flai/internal/serve/suites_e2e_test.go, flai/internal/serve/upgrade.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_container.go, flai/internal/serve/verifyjob_test.go, flai/domains.yaml]
after: [T-4830]
---
# T-4831 The job, lane, and merge queue files and their tests move to a package of their own

## Work

Criteria 1, 3, 4, and 5. Its place in the plan: after no job file names a role.

Move the files and their tests with `git mv`, export the interface the first task settled, and point `serve`, the roles, the upgrade, and the restart at the package. Job files on disk keep their paths and their fields, since a job an older flai serve wrote is read after an upgrade.

A test that follows a story from the lane to its landing through `serve`'s look stays in `serve`, as the boundary test. The rest moves.

## Done when

- `go list -deps` on the package shows neither `serve` nor a role.
- The narrative holds the count of test functions before and after, equal but for the boundary test.
- The boundary test covers a story landed, one sent back on a failed suite, one whose rebase conflicts, and a job interrupted by a restart and asked again once.
- The tests of `./internal/serve`, the new package, `./internal/mcpserver`, and `./cmd` pass, those that need real git too.

## Notes
