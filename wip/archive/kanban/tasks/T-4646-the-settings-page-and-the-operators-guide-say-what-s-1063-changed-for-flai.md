---
id: T-4646
type: task
nature: remediation
title: The settings page and the operators guide say what S-1063 changed for FLAI_REASONS and for an answered planner
status: done
parent: S-1081
owner: alex
created: 2026-12-29T22:00:28Z
updated: 2026-12-30T04:30:20Z
transitions:
  - to: ready
    at: 2026-12-30T04:27:53Z
    by: agent-S-1081
  - to: in-progress
    at: 2026-12-30T04:27:54Z
    by: agent-S-1081
  - to: done
    at: 2026-12-30T04:30:20Z
    by: agent-S-1081
stream: S-1081
tags: [cli]
touches: [docs/operators/settings.md, docs/operators/index.md]
usage:
  source: log
  seconds: 146
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 95
      output: 3016
      cache_read: 862299
      cache_write: 27837
      cost: 0.4558
---
# T-4646 The settings page and the operators guide say what S-1063 changed for FLAI_REASONS and for an answered planner

## Work

Correct two passages S-1063 left behind:

- `docs/operators/settings.md`, the `FLAI_REASONS` row, says `flai serve` sets it for an orchestrator run alone. `startRoleFor` (`flai/internal/serve/role.go`) also sets it for a run of a role the project defines, when that run is started for a reply on a thread one of the role's runs owns. Say both. Check in the code whether `reasons done` is still the orchestrator's alone, and say so.
- `docs/operators/index.md`, the planner's "Where to look" paragraph, says a planner that ended before you answered is not started again by the answer. Since S-1063 a reply on its thread starts it, with the `plan` action on. Say so, with a link to the user guide's paragraph on it.

It waits for nothing: both passages are wrong whatever the other tasks change. If TH-1709 is answered with the settings row alone, this task is all that is left of the story.

## Done when

- Both passages agree with `flai/internal/serve/role.go` and `flai/internal/serve/replan.go`.
- No other line under `docs/operators/` says that an answer does not start a planner again, or that only the orchestrator gets `FLAI_REASONS`.
- The markdown lint passes on both files.

## Notes
