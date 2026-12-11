---
id: T-4006
type: task
nature: feature
title: "Write the shared AgentPage layout: a header with the agent's name, run state, and controls, its sections in Tabs, and the paged Activity tab"
status: done
parent: S-0947
owner: alex
created: 2026-12-11T19:13:43Z
updated: 2026-12-11T19:46:20Z
transitions:
  - to: ready
    at: 2026-12-11T19:40:03Z
    by: agent-S-0947
  - to: in-progress
    at: 2026-12-11T19:40:03Z
    by: agent-S-0947
  - to: done
    at: 2026-12-11T19:46:20Z
    by: agent-S-0947
stream: S-0947
tags: [dashboard]
touches: [flaiover/src/lib/components/AgentPage.svelte, flaiover/src/lib/components/AgentPage.svelte.test.ts, design/components/flaiover/src/lib/components/AgentPage.examples.json]
after: [T-4005]
usage:
  source: log
  seconds: 377
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 68
      output: 309
      cache_read: 2968093
      cache_write: 103799
      cost: 1.2244
---
# T-4006 Write the shared AgentPage layout: a header with the agent's name, run state, and controls, its sections in Tabs, and the paged Activity tab

## Work

Write `flaiover/src/lib/components/AgentPage.svelte`: a header with the agent's name, its run state, and a snippet for its controls, then its sections as tabs through T-4004's `Tabs`, an Activity tab with T-4005's `ActivityLog` given by default. Move what `StrategicAgentPanel.svelte` shares with every strategic page into the layout, leaving the panel the role-specific parts. Add its examples. Waits for T-4004 and T-4005, whose components it holds.

## Done when

`AgentPage.svelte.test.ts` covers the header, the tabs, and the Activity tab's paging, the examples check passes, and the flaiover tiers pass under `flai test` on the files.

## Notes
