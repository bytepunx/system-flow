---
id: T-4016
type: task
nature: feature
title: "Serve the story agent's, the explorer's, and the verifier's runs and activity, paged, from /api/agents/[agent]"
status: done
parent: S-0950
owner: alex
created: 2026-12-11T19:14:36Z
updated: 2026-12-11T21:55:24Z
transitions:
  - to: ready
    at: 2026-12-11T21:46:39Z
    by: agent-S-0950
  - to: in-progress
    at: 2026-12-11T21:46:42Z
    by: agent-S-0950
  - to: done
    at: 2026-12-11T21:55:24Z
    by: agent-S-0950
stream: S-0950
tags: [dashboard]
touches: ["flaiover/src/routes/api/agents/[agent]/+server.ts", "flaiover/src/routes/api/agents/[agent]/agents.test.ts", flaiover/src/lib/storyagents.ts, flaiover/src/lib/storyagents.test.ts]
usage:
  source: log
  seconds: 522
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 379
      output: 29329
      cache_read: 6621702
      cache_write: 225394
      cost: 3.3532
---
# T-4016 Serve the story agent's, the explorer's, and the verifier's runs and activity, paged, from /api/agents/[agent]

## Work

Add `flaiover/src/routes/api/agents/[agent]/+server.ts`, a GET for `story-agent`, `explorer`, and `verifier`, with the shapes and the paging worked out in `flaiover/src/lib/storyagents.ts`. Any other name is 404.

- `story-agent`: the story agents' runs from `agent.status` with `finished`: each story's run, under way or ended, with its story, state, outcome, start, end, harness, model, and why. The activity is those runs as log entries, newest first, paged with S-0947's `?page&size` helpers (`activityPageAsked`, `pageActivity`), 20 by default. It also gives the host-wide `agent.auto_restarts` as `settings.get` reports it, and whether the `settings` host action is on for the project, with the command that turns it on.
- `explorer` and `verifier`: the role's harness and model as the project's default agent names them under `agent.roles.explore` and `agent.roles.verify`, and the stories whose usage records the role. flai records none today (TH-1465), so the list is empty, with a line that says so. The activity is an empty paged log.

It is the first layer, because the pages build on it. The activity source is decided on TH-1465 §3. `activity.ts` is left alone: the Activity page's stream windows are not runs.

## Done when

Tests cover the three agents, the paging, and an unknown name, and the flaiover tiers pass under `flai test` on the files.

## Notes
