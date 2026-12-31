---
id: T-4834
type: task
nature: improvement
title: serve holds its loop, its registry, and its wiring, and one test follows an event through its parts
status: backlog
parent: S-1128
owner: agent
created: 2026-12-31T13:03:42Z
updated: 2026-12-31T15:05:48Z
transitions: []
stream: S-1128
tags: [cli]
touches: [flai/internal/serve/base.go, flai/internal/serve/base_test.go, flai/internal/serve/flow.go, flai/internal/serve/launcher_test.go, flai/internal/serve/notify.go, flai/internal/serve/remind.go, flai/internal/serve/serve.go, flai/internal/serve/serve_test.go, flai/domains.yaml]
after: [T-4833]
---
# T-4834 serve holds its loop, its registry, and its wiring, and one test follows an event through its parts

## Work

Criteria 2 and 4, and what is left of criterion 5. Its place in the plan: after the roles have left, when what stays can be read.

Go through each file still in `serve`. Move one whose concern is a part's to that part. Remove the aliases earlier splits left, where nothing uses them. Remove each exception between the parts of `serve` from `flai/domains.yaml` by moving the name it is for.

Add the boundary test: a project's event starts the role whose file names it, through the loop. Keep the loop's own tests short, since they will run for a change to any part.

## Done when

- The narrative lists each file that stays, with its reason.
- The boundary test covers an event that starts a role after the window, two events in one window that start it once, a role whose host action is off, a budget that holds the start, and a refused start that opens its thread.
- The domain check passes with no exception between the parts of `serve`.
- The tests of `./internal/serve` and its parts pass, those that need real git too.

## Notes

Added by planner-S-1128 on 2026-12-31, from a scan of the names each file uses. Nothing was compiled.

- **The boundary test is begun.** `TestServeStartsADefinedRoleOnAnEventAndOnASchedule` in `serve_test.go` already follows an event and a schedule through the loop, with `orchestration.coalesce` at one second. Extend it to the other cases of Done when.
- **What should be left,** by the counts of 2026-12-31: 20 source files with about 6,600 lines, and 174 tests. `serve.go` holds the loop and the registry with `projects.go`, `removed.go`, and `dashboards.go`. `below.go` and `candidates.go` find projects and repositories to import.
- **The host's upkeep is the larger half:** `components.go`, `imagecheck.go`, `imagejob.go`, `mcp.go`, `notify.go`, `releasewait.go`, `remind.go`, `requests.go`, `tier_schedule.go`, `upgrade.go`, `upgradewatch.go`, and `upstream.go`. Criterion 2 names the loop, the registry, and the wiring alone. If `code-domains.md` gives the upkeep no part of its own, ask on a thread whether its files stay.
- **The aliases the commands use stay.** `base.go` holds one line for each name `flai/cmd` calls. Remove only those with no caller.
- **Touches.** Four files named here before go to the launcher or the base in S-1119 and S-1122: `start.go`, `kinds.go`, `handover_test.go`, and `hold_test.go`. Two more, `orchestrate_test.go` and `role_events_test.go`, leave `serve` in T-4833.
