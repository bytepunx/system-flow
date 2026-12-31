---
id: T-4834
type: task
nature: improvement
title: serve holds its loop, its registry, and its wiring, and one test follows an event through its parts
status: backlog
parent: S-1128
owner: agent
created: 2026-12-31T13:03:42Z
updated: 2026-12-31T13:04:20Z
transitions: []
stream: S-1128
tags: [cli]
touches: [flai/internal/serve/flow.go, flai/internal/serve/handover_test.go, flai/internal/serve/hold_test.go, flai/internal/serve/kinds.go, flai/internal/serve/notify.go, flai/internal/serve/orchestrate_test.go, flai/internal/serve/remind.go, flai/internal/serve/role_events_test.go, flai/internal/serve/serve.go, flai/internal/serve/serve_test.go, flai/internal/serve/start.go, flai/domains.yaml]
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
