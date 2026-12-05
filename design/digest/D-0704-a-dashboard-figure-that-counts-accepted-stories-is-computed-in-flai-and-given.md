---
id: D-0704
title: A dashboard figure that counts accepted stories is computed in flai and given on board.get, since an accepted story is archived and leaves the board the dashboard reads
kind: decision
sources: [S-0870]
topics: [flaiover, dashboard, flai, go, code]
paths: [flai/internal/workitem/boardview.go, flaiover/src/lib/components/BoardCard.svelte, design/system/flaiover-dashboard.md]
date: 2026-12-05
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0704 A dashboard figure that counts accepted stories is computed in flai and given on board.get, since an accepted story is archived and leaves the board the dashboard reads

S-0870 put an epic's child stories on its board card as `N: r|p|d`: every story but a cancelled one, then those ready, those in progress or in review, and those done. Its narrative's Decisions (`wip/archive/agents/S-0870.md`) say where the counts are made:

> The counts are computed in flai, not the dashboard: done stories are archived on acceptance and are not on the board, so only flai's item list (archived included) can count them.

The code is `storySummaries` in `flai/internal/workitem/boardview.go`, which counts the items by epic, archived ones included, and sets `stories` on the epic's card in `board.get`. `BoardCard.svelte` only formats it (`storiesLine`, `storiesTitle`). The counts read a state's kind, never its name (D-0637).

So a later card or view that counts or sums done stories, such as an epic's accepted stories or their cost, adds the figure to the card in `boardview.go` rather than counting the board's cards in flaiover, which never sees an accepted story once it is archived.

Source: S-0870's narrative, `wip/archive/agents/S-0870.md`, § Decisions; [flaiover-dashboard.md](../system/flaiover-dashboard.md).
