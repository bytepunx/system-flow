---
id: T-4016
type: task
nature: feature
title: "Serve the story agent's, the explorer's, and the verifier's runs and activity, paged, from /api/agents/[agent]"
status: backlog
parent: S-0950
owner: alex
created: 2026-12-11T19:14:36Z
updated: 2026-12-11T19:14:36Z
transitions: []
stream: S-0950
tags: [dashboard]
touches: ["flaiover/src/routes/api/agents/[agent]/+server.ts", flaiover/src/lib/server/activity.ts, flaiover/src/lib/server/activity.test.ts]
---
# T-4016 Serve the story agent's, the explorer's, and the verifier's runs and activity, paged, from /api/agents/[agent]

## Work

Add `flaiover/src/routes/api/agents/[agent]/+server.ts` for `story`, `explore`, and `verify`: the story agent's runs under way and its last runs from `agent.status` and the stream records, each with its story, state, and start; for the explorer and verifier, the stories whose runs used them as the stream records show; each paged with `offset` and `limit`, 20 by default and bounded, as S-0947's activity paging is; any other name is not found. Work the reads out in `flaiover/src/lib/server/activity.ts`. First layer: the page builds on it.

## Done when

Tests cover the three agents, the paging, and an unknown name, and the flaiover tiers pass under `flai test` on the files.

## Notes
