---
id: T-4023
type: task
nature: feature
title: Give the testing and close-out agents their manifest blocks, catalog keys, and reserved names
status: cancelled
parent: S-0952
owner: alex
created: 2026-12-11T19:15:11Z
updated: 2026-12-12T07:29:39Z
transitions:
  - to: cancelled
    at: 2026-12-12T07:29:39Z
    by: alex
stream: S-0952
tags: [cli]
touches: [flai/internal/manifest/manifest_roles.go, flai/internal/manifest/settings.go, flai/internal/manifest/settings_test.go, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go]
after: [T-4022]
---
# T-4023 Give the testing and close-out agents their manifest blocks, catalog keys, and reserved names

## Work

Add each agent's block to `system-flow.yaml`'s model in `flai/internal/manifest/manifest_roles.go`, with a harness, a model, options, and `enabled`, and its keys to the `flai manifest set` catalog in `settings.go`, so the Agents settings page and each harness's `used_by` list it; reserve its name in `flai/internal/roles/roles.go` so no role file takes it. Waits for T-4022, whose decision it implements; runs beside T-4024, with no file in common.

## Done when

Tests cover the blocks, the catalog keys, the agents listed, and a role file refused the reserved name, and `flai test` passes on the changed packages.

## Notes
- 2026-12-12T07:29:39Z: moved to cancelled: S-0952 cancelled: deferring this feature until a later time when it is clearly beneficial
