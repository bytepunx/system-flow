---
id: T-4046
type: task
nature: feature
title: Add the assistant's page under the rail's Agents group on the AgentPage layout, with Overview, Settings, Prompt, and Activity tabs
status: backlog
parent: S-0956
owner: alex
created: 2026-12-11T19:17:11Z
updated: 2026-12-11T19:17:11Z
transitions: []
stream: S-0956
tags: [dashboard]
touches: [flaiover/src/routes/workflow/assistant/+page.svelte, flaiover/src/routes/workflow/assistant/page.svelte.test.ts, flaiover/src/lib/sitemenu.ts, flaiover/src/lib/sitemenu.test.ts]
after: [T-4044, T-4045]
---
# T-4046 Add the assistant's page under the rail's Agents group on the AgentPage layout, with Overview, Settings, Prompt, and Activity tabs

## Work

Add `/workflow/assistant` on S-0947's `AgentPage`: Overview (whether it is enabled, its host action, its conversations' count, and a link to the Assistant page), Settings (T-4045's `AssistantSettings`), Prompt (T-4044's `PromptEditor`), and Activity, its runs paged twenty at a time, newest first. List Assistant in the Agents group of `sitemenu.ts`. Waits for T-4044 and T-4045, whose components it holds.

## Done when

The page test covers each tab and the read-only state, `sitemenu.test.ts` covers the entry, and the flaiover tiers pass under `flai test` on the files.

## Notes
