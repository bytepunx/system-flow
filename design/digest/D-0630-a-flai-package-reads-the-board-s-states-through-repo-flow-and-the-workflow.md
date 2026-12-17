---
id: D-0630
title: A flai package reads the board's states through repo.Flow() and the workflow package's lookups, Kind, OfKind, Find, WithEffect, and Permits, not through a workitem helper
kind: decision
sources: [S-0746, S-0749, S-0750, S-0752]
topics: [flai, go, code]
paths: [flai/internal/workflow, flai/internal/workitem/repo.go, flai/internal/mcpserver, flai/internal/storystart, flai/internal/taskdone, flai/internal/inbox, flai/internal/itemedit, flai/internal/storygit, flai/internal/guard, flai/internal/messages, flai/internal/planning, flai/internal/metrics, flai/internal/statsread]
date: 2026-11-15
status: compacted
absorbed_by: ""
asked_again: []
cited: [S-0749, S-0750, S-0752]
---

# D-0630 A flai package reads the board's states through repo.Flow() and the workflow package's lookups, Kind, OfKind, Find, WithEffect, and Permits, not through a workitem helper
