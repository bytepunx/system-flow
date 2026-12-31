---
id: T-4857
type: task
nature: improvement
title: The roles' tests stand on a lab of their own, and those that run a role with the loop or a job stay with serve
status: backlog
parent: S-1128
owner: alex
created: 2026-12-31T15:05:09Z
updated: 2026-12-31T15:05:28Z
transitions: []
stream: S-1128
tags: [cli]
touches: [flai/internal/serve/analysis_schedule_test.go, flai/internal/serve/analyze_test.go, flai/internal/serve/assistant_test.go, flai/internal/serve/assistanthost_test.go, flai/internal/serve/assistantwatch_test.go, flai/internal/serve/confirm_test.go, flai/internal/serve/curate_test.go, flai/internal/serve/curate_schedule_test.go, flai/internal/serve/formula_schedule_test.go, flai/internal/serve/merger_test.go, flai/internal/serve/orchestrate_test.go, flai/internal/serve/orchestrate_hold_test.go, flai/internal/serve/plan_test.go, flai/internal/serve/planner_triggers_test.go, flai/internal/serve/readyempty_test.go, flai/internal/serve/refused_thread_test.go, flai/internal/serve/replan_test.go, flai/internal/serve/role_test.go, flai/internal/serve/role_events_test.go, flai/internal/serve/role_schedule_test.go, flai/internal/serve/base_test.go, flai/internal/serve/jobs_test.go, flai/internal/serve/launcher_test.go, flai/internal/serve/remind_test.go, flai/internal/serve/serve_test.go, flai/internal/serve/tier_schedule_test.go]
after: [T-4856]
---
# T-4857 The roles' tests stand on a lab of their own, and those that run a role with the loop or a job stay with serve

## Work

Criterion 3, made ready inside `serve`. It waits for T-4856, since the lab sets the roles' options, and changes some of the same test files.

The roles' test files hold 290 test functions. They read unexported parts of the roles, so they must be in the roles' package. Sort them:

- **Tests that run a role and nothing above it** move. Their lab makes a launcher over the project and the stub agent that S-1122 put with the shared test helpers.
- **Tests that run a role through `serve`'s loop, or together with a job,** check that the parts work together. They stay in `serve`: those of the loop in `serve_test.go`, and those of a job and the merger's watch in `jobs_test.go`.
- **Tests that start every role, or a role in a container,** start nothing above the launcher and the roles. They move with the roles.
- **Helpers that files on both sides use** go to the package of test helpers S-1119 made, where they name no type of the roles. Otherwise each side keeps its own copy, because Go refuses the import cycle.

Move no source file.

## Done when

- No test file this story moves names a declaration of a file that stays, or a helper of a test file that stays, but for the shared test helpers.
- No test file that stays reads an unexported field of a role's type.
- The narrative lists each test function that changed file, from which to which, and the count in `serve` is the same before and after.
- `go vet ./internal/serve` and the package's tests pass, those that need real git too. No assertion changed.

## Notes

Written by planner-S-1128 on 2026-12-31, from a scan of the names each file uses. Nothing was compiled. S-1122, S-1126, and S-1127 divide some of these tests first, so scan again at the start.

- **The size.** `serve` had 1,236 test functions on 2026-12-31, and 290 of them are in the 27 test files of the roles. `candidates_test.go`, with 6 more, stays.
- **The lab.** 15 of the 27 files use `agentLab`. S-1122 leaves `serve` its half in `launcher_test.go`, with the tests it sorted there. Take the part the roles need into a test file that moves.
- **Roles' tests on a helper of a part that stays:**
  - All of `confirm_test.go` stands on `newRemindLab` of `remind_test.go`.
  - `curate_test.go` uses `tierActOn` of `tier_schedule_test.go`, and `role_test.go` uses `imageActCarrier` of `imagejob_test.go`.
  - `assistantwatch_test.go` uses `sameLines` of `jobwatch_test.go`, which S-1127 moves.
- **Tests that stay on a helper of the roles':**
  - `newRoleServeLab` in `serve_test.go` uses `roleLab`, `auditorRole`, and `watcherRole`. The boundary test stands on it.
  - `tier_schedule_test.go` uses `formulaRun` of `formula_schedule_test.go`.
  - The merge stall tests, which S-1127 leaves in `jobs_test.go`, use `rebaseLab`, `labClock`, `staysInReviewAsked`, and `staysInReviewGit` of `merger_test.go`, and call the watch's look. Offer them one exported round.
- **Container starts.** Seven tests in five of these files use `roleContainerLab` of `container_test.go`, whose file S-1122 moves with the launcher. It names no role, so it can be a shared helper.
- **Tests that came from the launcher's files.** T-4847 of S-1122 sorts these into the roles' test files or `launcher_test.go`: `TestEveryAgentsFailedStartKeepsItsStepKeptToAShell`, three on a role's container, two on the planner's start, and three on a reply to a planner.
