---
id: T-3990
type: task
nature: feature
title: Let the manifest's agents name a harness with spaces and capitals and carry enabled, and check each name against the project's harnesses
status: done
parent: S-0944
owner: alex
created: 2026-12-11T19:12:17Z
updated: 2026-12-12T20:10:17Z
transitions:
  - to: ready
    at: 2026-12-12T19:12:35Z
    by: agent-S-0944
  - to: in-progress
    at: 2026-12-12T19:12:35Z
    by: agent-S-0944
  - to: done
    at: 2026-12-12T20:10:17Z
    by: agent-S-0944
stream: S-0944
tags: [cli]
touches: [flai/internal/manifest/agent.go, flai/internal/manifest/agent_test.go, flai/internal/manifest/manifest.go, flai/internal/manifest/manifest_roles.go, flai/internal/manifest/manifest_test.go, flai/internal/manifest/settings.go, flai/internal/manifest/settings_test.go, flai/internal/check/check_layout.go, flai/internal/check/hostchecks.go, flai/internal/check/providers_test.go, flai/internal/check/analysis_test.go, flai/internal/check/digest_agent_test.go, flai/internal/check/orchestration_test.go, flai/internal/check/planning_test.go, flai/cmd/agent_test.go, flai/cmd/manifest_test.go, flai/internal/hostapi/writes_test.go, flai/internal/workitem/store_test.go, flai/internal/workitem/front-matter-fields.txt, docs/operators/settings.md, docs/users/flai-reference.md]
after: [T-3989]
usage:
  source: log
  seconds: 3462
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1529
      output: 64445
      cache_read: 13230975
      cache_write: 662058
      cost: 7.7198
---
# T-3990 Let the manifest's agents name a harness with spaces and capitals and carry enabled, and check each name against the project's harnesses

## Work

In `flai/internal/manifest/agent.go`, widen `harnessPattern` to the names the ADR of T-3989 allows and add `Enabled` to `Agent` and `Role`, kept by `With`; read it in `manifest.go` and `manifest_roles.go` for every agent block; add each agent's `enabled` to the `flai manifest set` catalog in `settings.go`. In `flai/internal/check/check_layout.go`, warn of an agent whose harness the host configuration does not list for the project, naming the Harnesses page and `flai serve agent harness add`. Waits for T-3989, whose decision it implements.

## Done when

Tests cover a harness name with spaces, `enabled` on each agent block and its merge, the catalog keys, and the check's warning, and `flai test` passes on `flai/internal/manifest` and `flai/internal/check`.

## Notes
