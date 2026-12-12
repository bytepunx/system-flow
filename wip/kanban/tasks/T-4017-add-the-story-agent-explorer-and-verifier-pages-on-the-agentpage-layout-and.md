---
id: T-4017
type: task
nature: feature
title: Add the Story agent, Explorer, and Verifier pages on the AgentPage layout and list them in the rail's Agents group
status: done
parent: S-0950
owner: alex
created: 2026-12-11T19:14:43Z
updated: 2026-12-11T22:10:45Z
transitions:
  - to: ready
    at: 2026-12-11T21:56:41Z
    by: agent-S-0950
  - to: in-progress
    at: 2026-12-11T21:56:42Z
    by: agent-S-0950
  - to: done
    at: 2026-12-11T22:10:45Z
    by: agent-S-0950
stream: S-0950
tags: [dashboard]
touches: ["flaiover/src/routes/agents/[agent]/+page.svelte", "flaiover/src/routes/agents/[agent]/+page.ts", "flaiover/src/routes/agents/[agent]/page.svelte.test.ts", flaiover/src/lib/components/StoryAgentsPage.svelte, flaiover/src/lib/components/StoryAgentsPage.svelte.test.ts, flaiover/src/lib/sitemenu.ts, flaiover/src/lib/sitemenu.test.ts, design/components/flaiover/src/lib/components/StoryAgentsPage.examples.json, flaiover/src/lib/components/ActivityLog.svelte, flaiover/src/lib/components/NavRail.svelte.test.ts, flaiover/src/lib/storyagents.test.ts, flaiover/src/lib/storyagents.ts, "flaiover/src/routes/api/agents/[agent]/+server.ts", "flaiover/src/routes/api/agents/[agent]/agents.test.ts", flaiover/src/routes/layout.svelte.test.ts]
after: [T-4016]
usage:
  source: log
  seconds: 843
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 825
      output: 62662
      cache_read: 13555745
      cache_write: 459133
      cost: 6.8391
---
# T-4017 Add the Story agent, Explorer, and Verifier pages on the AgentPage layout and list them in the rail's Agents group

## Work

Write `StoryAgentsPage.svelte` on S-0947's `AgentPage`, reading T-4016's `/api/agents/[agent]`. Route it at `/agents/[agent]` for `story-agent`, `explorer`, and `verifier`, and add the three pages to the Agents group in `sitemenu.ts` (Story agent, Explorer, Verifier), after the strategic roles and before Activity. Add its examples.

- **Story agent.** Runs under way and the last runs, each with its story, state, and start. Settings shows the host-wide `agent.auto_restarts`, with `flai serve agent set --auto-restarts N`. While the `settings` host action is off, the tab says so and names the command that turns it on. Whether the tab also saves is TH-1465 §1's answer. Activity is paged 20 a page.
- **Explorer and verifier.** The stories whose usage records the role, which is empty today with a line that says so (TH-1465 §2). Settings shows the role's harness and model and links to the Agents settings page. Activity is paged.

It waits for T-4016, whose endpoint it reads, and both change flaiover (D-0732).

## Done when

Tests cover each page's tabs, the settings' read-only state, and the rail's entries. The examples check passes, and the flaiover tiers pass under `flai test` on the files.

## Notes
