---
id: D-0703
title: No flai command writes a retired manifest key, so a story that retires one, as S-0868 did orchestration.permissions.keep_removals, removes its line from system-flow.yaml by hand and validates it with flai check
kind: decision
sources: [S-0868, S-0927]
topics: [flai, cli, conventions]
paths: [system-flow.yaml, flai/internal/manifest/manifest_roles.go, design/system/project-manifest.md]
date: 2026-12-03
status: active
absorbed_by: ""
asked_again: []
cited: [S-0927]
---

# D-0703 No flai command writes a retired manifest key, so a story that retires one, as S-0868 did orchestration.permissions.keep_removals, removes its line from system-flow.yaml by hand and validates it with flai check

S-0868 retired `orchestration.permissions.keep_removals` ([ADR-0339](../adrs/0339-flai-no-longer-records-warns-of-or-blocks-on-a-rebased-story-branch-s-removal.md)). The parser keeps reading it, through `retiredPermissions` in `flai/internal/manifest/manifest_roles.go`, so a manifest that still sets it is valid and the key grants nothing. `flai manifest set` no longer lists it among the keys it writes or unsets, so no command takes the line out of this project's own `system-flow.yaml`.

From S-0868's narrative, § Decisions (`wip/archive/agents/S-0868.md`):

> T-3706: system-flow.yaml's keep_removals line removed by hand, since no flai command writes a retired key (as D-0593 records for install blocks).

So a story that retires a manifest key removes this project's line for it by hand, in its last task, keeps every other line as it is, and runs `flai check`. That is one more exception to the rule in `CLAUDE.md` that only `name`, `description`, and `dashboard` are hand-edited, beside D-0593 (`projects[].install`) and D-0449 (`tests`).

S-0927 did the same with the retired `queue` and `when` of the `integration` and `smoke` tiers (`wip/archive/agents/S-0927.md`, § Decisions).

Sources: the narratives of S-0868 and S-0927, § Decisions; ADR-0339.
