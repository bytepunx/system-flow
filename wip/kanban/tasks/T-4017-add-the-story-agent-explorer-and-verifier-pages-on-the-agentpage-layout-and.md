---
id: T-4017
type: task
nature: feature
title: Add the Story agent, Explorer, and Verifier pages on the AgentPage layout and list them in the rail's Agents group
status: backlog
parent: S-0950
owner: alex
created: 2026-12-11T19:14:43Z
updated: 2026-12-11T19:14:43Z
transitions: []
stream: S-0950
tags: [dashboard]
touches: ["flaiover/src/routes/agents/[agent]/+page.svelte", "flaiover/src/routes/agents/[agent]/+page.ts", "flaiover/src/routes/agents/[agent]/page.svelte.test.ts", flaiover/src/lib/components/StoryAgentsPage.svelte, flaiover/src/lib/components/StoryAgentsPage.svelte.test.ts, flaiover/src/lib/sitemenu.ts, flaiover/src/lib/sitemenu.test.ts, design/components/flaiover/src/lib/components/StoryAgentsPage.examples.json]
after: [T-4016]
---
# T-4017 Add the Story agent, Explorer, and Verifier pages on the AgentPage layout and list them in the rail's Agents group

## Work

Write `StoryAgentsPage.svelte` on S-0947's `AgentPage`: for the story's agent, tabs for its runs, its Settings (the manifest keys that change its behaviour, such as `agent.auto_restarts`, through `flai manifest set`, read-only while `settings` is off with the command), and its paged Activity; for the explorer and the verifier, the stories that used them, their harness and model shown with a link to the Agents settings page, and Activity. Route it at `/agents/[agent]` and add the three pages to the Agents group in `sitemenu.ts`. Add its examples. Waits for T-4016, whose endpoint it reads.

## Done when

Tests cover each page's tabs, the settings save and read-only state, and the rail's entries, the examples check passes, and the flaiover tiers pass under `flai test` on the files.

## Notes
