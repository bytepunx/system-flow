---
id: T-3990
type: task
nature: feature
title: Let the manifest's agents name a harness with spaces and capitals and carry enabled, and check each name against the project's harnesses
status: backlog
parent: S-0944
owner: alex
created: 2026-12-11T19:12:17Z
updated: 2026-12-11T19:12:17Z
transitions: []
stream: S-0944
tags: [cli]
touches: [flai/internal/manifest/agent.go, flai/internal/manifest/agent_test.go, flai/internal/manifest/manifest.go, flai/internal/manifest/manifest_roles.go, flai/internal/manifest/settings.go, flai/internal/manifest/settings_test.go, flai/internal/check/check_layout.go, flai/internal/check/providers_test.go]
after: [T-3989]
---
# T-3990 Let the manifest's agents name a harness with spaces and capitals and carry enabled, and check each name against the project's harnesses

## Work

In `flai/internal/manifest/agent.go`, widen `harnessPattern` to the names the ADR of T-3989 allows and add `Enabled` to `Agent` and `Role`, kept by `With`; read it in `manifest.go` and `manifest_roles.go` for every agent block; add each agent's `enabled` to the `flai manifest set` catalog in `settings.go`. In `flai/internal/check/check_layout.go`, warn of an agent whose harness the host configuration does not list for the project, naming the Harnesses page and `flai serve agent harness add`. Waits for T-3989, whose decision it implements.

## Done when

Tests cover a harness name with spaces, `enabled` on each agent block and its merge, the catalog keys, and the check's warning, and `flai test` passes on `flai/internal/manifest` and `flai/internal/check`.

## Notes
