---
id: S-0950
type: story
nature: feature
title: The story's agent, the explorer, and the verifier each get a page of their own under the rail's Agents group
status: in-progress
parent: E-0038
owner: alex
created: 2026-12-11T19:10:05Z
updated: 2026-12-11T21:41:54Z
transitions:
  - to: ready
    at: 2026-12-11T21:41:39Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-11T21:41:54Z
    by: agent-S-0950
tags: [dashboard]
topics: [agents, settings]
touches: ["flaiover/src/routes/api/agents/[agent]/+server.ts", flaiover/src/lib/server/activity.ts, flaiover/src/lib/server/activity.test.ts, "flaiover/src/routes/agents/[agent]/+page.svelte", "flaiover/src/routes/agents/[agent]/+page.ts", "flaiover/src/routes/agents/[agent]/page.svelte.test.ts", flaiover/src/lib/components/StoryAgentsPage.svelte, flaiover/src/lib/components/StoryAgentsPage.svelte.test.ts, flaiover/src/lib/sitemenu.ts, flaiover/src/lib/sitemenu.test.ts, design/components/flaiover/src/lib/components/StoryAgentsPage.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [S-0947]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 20
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 11
          output: 102
          cache_read: 382566
          cache_write: 69288
          cost: 0.1577
        - model: claude-sonnet-5-5
          input: 2
          output: 14
          cache_read: 6826
          cache_write: 17062
          cost: 0.0202
cost_of_delay:
  value: 29.6
  by: planner-E-0038
  at: 2026-12-11T19:21:20Z
forecast:
  duration: 37m
  delivery: 2026-12-12T04:09:00Z
  basis: "Its own forecast of 37m; 8th in the pull order with an in-progress limit of 2, behind S-0943, S-0951, S-0241, S-0935, S-0944, S-0945, S-0946, S-0948 and S-0949."
  by: flai
  at: 2026-12-11T20:20:39Z
finalized:
  by: orchestrator
  at: 2026-12-11T19:21:58Z
---
# S-0950 The story's agent, the explorer, and the verifier each get a page of their own under the rail's Agents group

## Goal

The strategic agents have pages under the rail's Agents group, but the agents that work stories, the story's agent and its explorer and verifier sub-agents, have none: their runs are spread over Activity and each story's card, and their settings over the Settings pages. Give each of the three a page of its own on the shared agent page layout, under the rail's Agents group, with the settings that change what it does and how it behaves, its runs, and its activity paged twenty entries at a time.

## Acceptance criteria

- [ ] The rail's Agents group lists Story agent, Explorer, and Verifier beside the strategic agents, each opening its page on the shared agent page layout.
- [ ] The story agent's page shows the runs under way and the last runs, each with its story, state, and start, and its Settings tab sets what changes its behaviour that the manifest holds for it, such as `agent.auto_restarts`, through `flai manifest set`.
- [ ] The explorer's and the verifier's pages show the stories whose runs used them, and their Settings tabs show the role's harness and model as the Agents settings page sets them, with a link there.
- [ ] Each page's Activity tab pages twenty entries by default, newest first.
- [ ] Every change needs the `settings` host action for the project, and the page says so and names the command while it is off.
- [ ] `design/system/flaiover-dashboard.md` and `docs/users/flaiover.md` describe the three pages, each in a section of its own.

## Tasks
- T-4016 Serve the story agent's, the explorer's, and the verifier's runs and activity, paged, from /api/agents/[agent]
- T-4017 Add the Story agent, Explorer, and Verifier pages on the AgentPage layout and list them in the rail's Agents group
- T-4018 Describe the story agent's, the explorer's, and the verifier's pages in the dashboard design and the user guide

## Notes

The pages' harness and model are shown, not edited, here: the Agents settings page edits them.

### Planning

Touches, and where each came from:

- `flaiover/src/routes/api/agents/[agent]/+server.ts`, `flaiover/src/lib/server/activity.ts` and its test: layout. `activity.ts` reads the streams the Activity page shows today (T-4016).
- `flaiover/src/routes/agents/[agent]/+page.svelte`, `+page.ts`, `page.svelte.test.ts`, `flaiover/src/lib/components/StoryAgentsPage.svelte` and its test and examples, `flaiover/src/lib/sitemenu.ts` and its test: layout. The rail's Agents group is `BUILT_IN_ROLES` and `AGENT_PAGES` in `sitemenu.ts` (T-4017).
- `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`: the criteria name them (T-4018).
- Left out: flai's documents `flai touches suggest` ranks first for these seeds, which this dashboard-only story does not change.

`after`: S-0947. The three pages are built on the `AgentPage` layout, `Tabs`, and `ActivityLog` that S-0947 writes.

Figures:

- Forecast 37m, delivery 2026-12-12T01:08:00Z: `flai forecast` as given, 116 s per unit of size over 164 done feature stories on claude-opus-5-5 in the large band, times size 19. Kept.
- Cost of delay 29.60 USD a week: `flai cod`, the 37m share of E-0038's 500 USD a week penalty over 10h25m forecast for its 14 open stories. Kept as computed.
