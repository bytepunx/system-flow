---
id: S-0950
type: story
nature: feature
title: The story's agent, the explorer, and the verifier each get a page of their own under the rail's Agents group
status: done
parent: E-0038
owner: alex
created: 2026-12-11T19:10:05Z
updated: 2026-12-12T07:02:35Z
transitions:
  - to: ready
    at: 2026-12-11T21:41:39Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-11T21:41:54Z
    by: agent-S-0950
  - to: review
    at: 2026-12-12T01:30:49Z
    by: agent-S-0950
  - to: in-progress
    at: 2026-12-12T04:38:52Z
    by: flai
  - to: review
    at: 2026-12-12T05:05:24Z
    by: agent-S-0950
  - to: done
    at: 2026-12-12T07:02:35Z
    by: alex
blocked:
  - from: 2026-12-11T22:17:59Z
    until: 2026-12-12T00:16:16Z
    reason: awaiting the operator on TH-1465
tags: [dashboard]
topics: [agents, settings]
touches: ["flaiover/src/routes/api/agents/[agent]/+server.ts", flaiover/src/lib/server/activity.ts, flaiover/src/lib/server/activity.test.ts, "flaiover/src/routes/agents/[agent]/+page.svelte", "flaiover/src/routes/agents/[agent]/+page.ts", "flaiover/src/routes/agents/[agent]/page.svelte.test.ts", flaiover/src/lib/components/StoryAgentsPage.svelte, flaiover/src/lib/components/StoryAgentsPage.svelte.test.ts, flaiover/src/lib/sitemenu.ts, flaiover/src/lib/sitemenu.test.ts, design/components/flaiover/src/lib/components/StoryAgentsPage.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md, flaiover/src/lib/storyagents.test.ts, flaiover/src/lib/storyagents.ts, "flaiover/src/routes/api/agents/[agent]/agents.test.ts", flaiover/src/lib/components/ActivityLog.svelte, flaiover/src/lib/components/NavRail.svelte.test.ts, flaiover/src/routes/layout.svelte.test.ts, design/adrs/0368-a-project-s-manifest-names-agent-auto-restarts-which-flai-serve-reads-over-the.md, design/adrs/README.md, design/system/project-manifest.md, docs/operators/settings.md, docs/users/flai-reference.md, docs/users/flai.md, flai/cmd/serve_actions.go, flai/cmd/serve_agent.go, flai/internal/check/image_test.go, flai/internal/hostapi/hostapi.go, flai/internal/hostapi/hostapi_test.go, flai/internal/hostapi/settings_test.go, flai/internal/hostapi/writes_actions.go, flai/internal/itemedit/itemedit.go, flai/internal/manifest/agent.go, flai/internal/manifest/agent_test.go, flai/internal/manifest/manifest.go, flai/internal/manifest/manifest_accept.go, flai/internal/manifest/manifest_test.go, flai/internal/manifest/settings.go, flai/internal/manifest/settings_test.go, flai/internal/serve/agents.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_test.go, flai/internal/workitem/agent_test.go, flai/internal/workitem/front-matter-fields.txt, flai/internal/workitem/item.go, flai/internal/workitem/store_test.go]
after: [S-0947]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 8212
  priced_by: harness
  turns:
    - day: 2026-12-11
      ceremony: 2
      work: 63
    - day: 2026-12-12
      ceremony: 11
      work: 62
  models:
    - model: claude-haiku-5-5
      input: 56
      output: 20918
      cache_read: 2014743
      cache_write: 111790
      cost: 0.0984
    - model: claude-opus-5-5
      input: 3669
      output: 283631
      cache_read: 64035612
      cache_write: 2179686
      cost: 32.4276
  strategic:
    - kind: orchestrator
      seconds: 263
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 78
          output: 529
          cache_read: 2482635
          cache_write: 560802
          cost: 1.0643
        - model: claude-sonnet-5-5
          input: 18
          output: 161
          cache_read: 232262
          cache_write: 53770
          cost: 0.2416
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

- [x] The rail's Agents group lists Story agent, Explorer, and Verifier beside the strategic agents, each opening its page on the shared agent page layout.
- [x] The story agent's page shows the runs under way and the last runs, each with its story, state, and start, and its Settings tab sets what changes its behaviour that the manifest holds for it, such as `agent.auto_restarts`, through `flai manifest set`.
- [x] The explorer's and the verifier's pages show the stories whose usage records them, and their Settings tabs show the role's harness and model as the Agents settings page sets them, with a link there.
- [x] Each page's Activity tab pages twenty entries by default, newest first.
- [x] Every change needs the `settings` host action for the project, and the page says so and names the command while it is off.
- [x] `design/system/flaiover-dashboard.md` and `docs/users/flaiover.md` describe the three pages, each in a section of its own.

## Tasks
- T-4016 Serve the story agent's, the explorer's, and the verifier's runs and activity, paged, from /api/agents/[agent]
- T-4017 Add the Story agent, Explorer, and Verifier pages on the AgentPage layout and list them in the rail's Agents group
- T-4018 Describe the story agent's, the explorer's, and the verifier's pages in the dashboard design and the user guide
- T-4048 Make agent.auto_restarts a project manifest key that flai serve reads over the host's, and report it with its source in the host API
- T-4049 Set the project's agent.auto_restarts from the Story agent page's Settings tab through flai manifest set

## Notes

The pages' harness and model are shown, not edited, here: the Agents settings page edits them.

### TH-1465

- `agent.auto_restarts` was a host setting. The operator moved it to the project: the project's `system-flow.yaml` value wins, and the host's is the fallback default (ADR-0368, T-4048, T-4049). S-0957 is the migration tool that carries host settings into each project's manifest, starting with this one. It also decides on retiring the host setting and the major bump that goes with it.
- flai records no story's use of the explorer or the verifier. Criterion 3 was reworded from "the stories whose runs used them" to "the stories whose usage records them". Until S-0958 records each story's sub-agent runs in its usage, the Explorer and Verifier pages say flai records no sub-agent use yet.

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
- 2026-12-12T04:38:52Z: moved to in-progress: rebase and resolve job S-0950-20261212T043850Z: the rebase of story/S-0950 onto main stopped on conflicts in design/system/project-manifest.md, docs/operators/settings.md, flai/cmd/serve_agent.go, which flai aborted, so the branch is as it was; its agent settles it in the worktree and syncs it with flai stream sync S-0950
