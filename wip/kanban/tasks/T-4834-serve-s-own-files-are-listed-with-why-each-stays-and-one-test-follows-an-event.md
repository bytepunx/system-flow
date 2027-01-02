---
id: T-4834
type: task
nature: improvement
title: serve's own files are listed with why each stays, and one test follows an event through its parts
status: backlog
parent: S-1128
owner: agent
created: 2026-12-31T13:03:42Z
updated: 2027-01-02T09:49:53Z
transitions: []
stream: S-1128
tags: [cli]
touches: [flai/internal/serve/base.go, flai/internal/serve/base_test.go, flai/internal/serve/flow.go, flai/internal/serve/launcher_test.go, flai/internal/serve/notify.go, flai/internal/serve/remind.go, flai/internal/serve/serve.go, flai/internal/serve/serve_test.go, flai/domains.yaml]
after: [T-4833]
---
# T-4834 serve's own files are listed with why each stays, and one test follows an event through its parts

## Work

Criteria 2 and 4, and what is left of criterion 5. Its place in the plan: after the roles have left, when what stays can be read.

Go through each file still in `serve`. What stays by decision is the loop and the registry of projects, the kluster pass and the checks runs, the jobs with the lane and the merge queue pass, and the host's upkeep. Move a file, or a part of one, whose concern is the forge pass's, the launcher's, or the roles' to that package. Remove the aliases earlier splits left where nothing uses them.

Add the boundary test: a project's event starts the role whose file names it, through the loop. Keep the loop's own tests short, since they will run for a change to any part.

## Done when

- The narrative lists each file that stays, with its reason.
- The boundary test covers an event that starts a role after the window, two events in one window that start it once, a role whose host action is off, a budget that holds the start, and a refused start that opens its thread.
- No part imports another above it: the base, then the forge pass and the launcher, then the roles, then `serve`. `go list -deps` on each shows it, since the domain check allows any import within one domain.
- The tests of `./internal/serve` and its parts pass, those that need real git too.

## Notes

Rewritten by planner-E-0048 on 2027-01-02, as TH-1826 decided: the kluster pass and the jobs stay in `serve`, since S-1126 and S-1127 are dropped.

- **The boundary test is begun.** `TestServeStartsADefinedRoleOnAnEventAndOnASchedule` in `serve_test.go` already follows an event and a schedule through the loop, with `orchestration.coalesce` at one second. Extend it to the other cases of Done when. The tests of a refused start's thread call the roles themselves today.
- **The time of what is left** should be about 29 s, by S-1117's measure: the kluster pass's tests take 7 s and the jobs' 6 s of it.
- **The host's upkeep:** `components.go`, `imagecheck.go`, `imagejob.go`, `mcp.go`, `notify.go`, `releasewait.go`, `remind.go`, `requests.go`, `tier_schedule.go`, `upgrade.go`, `upgradewatch.go`, and `upstream.go`. `below.go` and `candidates.go` find projects and repositories to import.
- **The aliases the commands use stay.** `base.go` holds one line for each name `flai/cmd` calls. Remove only those with no caller.
- **`releasewait.go` stays,** as the list above says, though `code-domains.md` counts it among the roles' files. It watches for releases that were never published, all its methods are on the upgrade, and no role uses it. Added by planner-S-1128 on 2027-01-02.
