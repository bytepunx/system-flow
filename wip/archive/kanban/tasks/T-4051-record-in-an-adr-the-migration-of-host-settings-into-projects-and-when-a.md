---
id: T-4051
type: task
nature: feature
title: Record in an ADR the migration of host settings into projects and when a release retires the host setting
status: done
parent: S-0957
owner: alex
created: 2026-12-12T00:23:48Z
updated: 2026-12-12T08:40:48Z
transitions:
  - to: ready
    at: 2026-12-12T08:28:33Z
    by: agent-S-0957
  - to: in-progress
    at: 2026-12-12T08:28:33Z
    by: agent-S-0957
  - to: done
    at: 2026-12-12T08:40:48Z
    by: agent-S-0957
stream: S-0957
tags: [cli]
touches: [design/adrs/README.md, design/adrs/0371-flai-migrate-settings-copies-a-host-setting-that-a-project-now-holds-into-each.md]
usage:
  source: log
  seconds: 735
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 15
      output: 5161
      cache_read: 735130
      cache_write: 34763
      cost: 0.4672
---
# T-4051 Record in an ADR the migration of host settings into projects and when a release retires the host setting

## Work

Write an ADR with `flai adr new`, refining ADR-0368 (S-0950) and ADR-0108 §3. It records:

- `flai migrate settings` lists the host settings a project now holds and copies one into each served project's manifest that does not set it, through the code `flai manifest set` runs, one commit of `system-flow.yaml` per project. It leaves a project's own value alone.
- The registry: a setting that moves from the host to the project is one entry, and the first is `agent.auto_restarts`.
- The host setting keeps working as the fallback default after the migration.
- Whether a later release retires the host setting, with a major version bump, as the operator decides on the plan's thread on S-0957. Until they answer, write the planner's recommendation there and say it awaits them.
- That `flai guard` refuses the command's writes to every sub-agent and every session `flai serve` started, as ADR-0220 refuses the host writes.

The file's number is predicted from S-0950's ADR-0368; use the number `flai adr new` gives. It waits for no task: it records the decision the command carries out, and the documents link it.

## Done when

The ADR is accepted, the index in `design/adrs/README.md` lists it, and `flai check --strict` passes on it.

## Notes
