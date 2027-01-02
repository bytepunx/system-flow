---
id: D-0703
title: No flai command writes a retired manifest key, so a story that retires one, as S-0868 did orchestration.permissions.keep_removals, removes its line from system-flow.yaml by hand and validates it with flai check
kind: decision
sources: [S-0868, S-0927, S-0931]
topics: [flai, cli, conventions]
paths: [system-flow.yaml, flai/internal/manifest/manifest_roles.go, flai/internal/manifest/settings_list.go, design/system/project-manifest.md]
date: 2026-12-03
status: active
absorbed_by: ""
asked_again: []
cited: [S-0927, S-1169]
---

# D-0703 No flai command writes a retired manifest key, so a story that retires one, as S-0868 did orchestration.permissions.keep_removals, removes its line from system-flow.yaml by hand and validates it with flai check

S-0868 retired `orchestration.permissions.keep_removals` ([ADR-0339](../adrs/0339-flai-no-longer-records-warns-of-or-blocks-on-a-rebased-story-branch-s-removal.md)). The parser keeps reading it, through `retiredPermissions` in `flai/internal/manifest/manifest_roles.go`, so a manifest that still sets it is valid and the key grants nothing. `flai manifest set` no longer lists it among the keys it writes or unsets, so no command takes the line out of this project's own `system-flow.yaml`.

From S-0868's narrative, § Decisions (`wip/archive/agents/S-0868.md`):

> T-3706: system-flow.yaml's keep_removals line removed by hand, since no flai command writes a retired key (as D-0593 records for install blocks).

So a story that retires a manifest key removes this project's line for it by hand, in its last task, keeps every other line as it is, and runs `flai check`. That is one more exception to the rule in `CLAUDE.md` that only `name`, `description`, and `dashboard` are hand-edited, beside D-0593 (`projects[].install`).

S-0927 did the same with the retired `queue` and `when` of the `integration` and `smoke` tiers (`wip/archive/agents/S-0927.md`, § Decisions).

A test tier's key is no longer such an exception. Since S-0931 (flai 1.115.60), `flai manifest set tests=` leaves a tier's unchanged fields on their lines as they were, so giving the list without a tier's retired key takes out that key and requotes nothing else. This is from reading `flai/internal/manifest/settings_list.go`, not from a run. It keeps the comments of a field it takes out in the tier, so delete one that was about the retired key.

Sources: the narratives of S-0868, S-0927, and S-0931, § Decisions; ADR-0339.
