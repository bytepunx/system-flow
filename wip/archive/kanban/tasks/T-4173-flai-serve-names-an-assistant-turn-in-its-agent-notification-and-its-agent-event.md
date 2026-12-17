---
id: T-4173
type: task
nature: remediation
title: flai serve names an assistant turn in its agent notification and its agent event
status: done
parent: S-0991
owner: alex
created: 2026-12-17T08:31:38Z
updated: 2026-12-17T09:55:05Z
transitions:
  - to: ready
    at: 2026-12-17T09:43:28Z
    by: agent-S-0991
  - to: in-progress
    at: 2026-12-17T09:43:28Z
    by: agent-S-0991
  - to: done
    at: 2026-12-17T09:55:05Z
    by: agent-S-0991
stream: S-0991
tags: [flai]
touches: [flai/internal/serve/serve.go, flai/internal/serve/agent_events.go, flai/internal/serve/role_test.go, flai/internal/serve/agent_events_test.go]
usage:
  source: log
  seconds: 697
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 10
      output: 1408
      cache_read: 1012367
      cache_write: 21304
      cost: 0.3808
---
# T-4173 flai serve names an assistant turn in its agent notification and its agent event

## Work

An assistant turn's run has role `assist`, no story, no item, and no role name (`flai/internal/serve/assistant.go`, `assistantStarter.Run`). Two functions do not name it:

- `agentAbout` in `flai/internal/serve/serve.go` has no case for it, so the dashboard's `agent` notification for a turn is `{project, story: ""}`, which the dashboard drops (I-0472).
- `runConcerns` in `flai/internal/serve/agent_events.go` falls through to `run.Role`, so the `agent` event `inbox` and `wait_for_events` report names the turn `assist`, not the role's name (I-0472's second instance).

Add a case for a run that `assists()` to each, as the curator's run is named:

- `agentAbout` answers `{project, role: conventions.RoleAssist}`.
- `runConcerns` answers the id `assistant` (the constant `assistantName`, or one beside `workitem.ActivityCurator` if that reads better), type `inbox.RoleType`, role `conventions.RoleAssist`.

Add a row for an assistant turn to `agentAbout`'s table test in `flai/internal/serve/role_test.go`, and a test of `runConcerns` or `agentEvent` for it in `flai/internal/serve/agent_events_test.go`.

It waits for no task. It runs beside the dashboard's task: the notification's shape, `role: assist`, is the contract between them, fixed in the story's Notes.

## Done when

- `agentAbout` gives `{project, role: assist}` for an assistant turn, and the new table row fails without the new case.
- `runConcerns` gives the id `assistant`, type `role`, and role `assist` for an assistant turn, and the new test fails without the new case.
- `flai test` passes on the four files.

## Notes
