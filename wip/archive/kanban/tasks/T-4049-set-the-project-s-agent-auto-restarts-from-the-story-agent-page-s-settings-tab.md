---
id: T-4049
type: task
nature: feature
title: Set the project's agent.auto_restarts from the Story agent page's Settings tab through flai manifest set
status: done
parent: S-0950
owner: alex
created: 2026-12-12T00:19:30Z
updated: 2026-12-12T01:12:45Z
transitions:
  - to: ready
    at: 2026-12-12T01:04:25Z
    by: agent-S-0950
  - to: in-progress
    at: 2026-12-12T01:04:25Z
    by: agent-S-0950
  - to: done
    at: 2026-12-12T01:12:44Z
    by: agent-S-0950
stream: S-0950
tags: []
touches: [flaiover/src/lib/storyagents.ts, flaiover/src/lib/storyagents.test.ts, "flaiover/src/routes/api/agents/[agent]/+server.ts", "flaiover/src/routes/api/agents/[agent]/agents.test.ts", flaiover/src/lib/components/StoryAgentsPage.svelte, flaiover/src/lib/components/StoryAgentsPage.svelte.test.ts, "flaiover/src/routes/agents/[agent]/+page.svelte", design/components/flaiover/src/lib/components/StoryAgentsPage.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md, "flaiover/src/routes/agents/[agent]/page.svelte.test.ts"]
after: [T-4048]
usage:
  source: log
  seconds: 499
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 269
      output: 20761
      cache_read: 4687135
      cache_write: 159544
      cost: 2.3736
---
# T-4049 Set the project's agent.auto_restarts from the Story agent page's Settings tab through flai manifest set

## Work

Carry out ADR-0368 §4 in the dashboard. `/api/agents/story-agent` answers the limit in effect and its source, from what T-4048 adds to the host API. The Story agent page's Settings tab sets and unsets the project's `agent.auto_restarts` through `/api/settings` `{kind: 'manifest'}`, which runs `flai manifest set`, as `StrategicSettings` writes the strategic agents' settings. While the `settings` host action is off, the tab shows the value read-only and names the command. Update the two documents' Story agent sections.

It waits for T-4048, whose host API answer it reads.

## Done when

Tests cover the read with each source, the save, the unset, and the read-only state. The flaiover tiers pass under `flai test` on the files.

## Notes
