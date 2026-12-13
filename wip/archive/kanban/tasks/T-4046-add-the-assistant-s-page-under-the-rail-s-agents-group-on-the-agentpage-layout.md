---
id: T-4046
type: task
nature: feature
title: Add the assistant's page under the rail's Agents group on the AgentPage layout, with Overview, Settings, Prompt, and Activity tabs
status: done
parent: S-0956
owner: alex
created: 2026-12-11T19:17:11Z
updated: 2026-12-13T01:55:43Z
transitions:
  - to: ready
    at: 2026-12-13T01:46:47Z
    by: agent-S-0956
  - to: in-progress
    at: 2026-12-13T01:46:48Z
    by: agent-S-0956
  - to: done
    at: 2026-12-13T01:55:43Z
    by: agent-S-0956
stream: S-0956
tags: [dashboard]
touches: [flaiover/src/routes/workflow/assistant/+page.svelte, flaiover/src/routes/workflow/assistant/page.svelte.test.ts, flaiover/src/lib/sitemenu.ts, flaiover/src/lib/sitemenu.test.ts, flaiover/src/lib/components/AgentPage.svelte, flaiover/src/lib/components/AgentPage.svelte.test.ts, "flaiover/src/routes/api/roles/[name]/+server.ts", "flaiover/src/routes/api/roles/[name]/roles.test.ts", flaiover/src/lib/strategic.ts, flaiover/src/lib/strategic.test.ts, design/components/flaiover/src/lib/components/AgentPage.examples.json]
after: [T-4045, T-4062]
usage:
  source: log
  seconds: 535
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 129
      output: 38962
      cache_read: 8571750
      cache_write: 209081
      cost: 3.7864
---
# T-4046 Add the assistant's page under the rail's Agents group on the AgentPage layout, with Overview, Settings, Prompt, and Activity tabs

## Work

Add `/workflow/assistant` on S-0947's `AgentPage`, with the tabs Overview, Settings, Prompt, and Activity, in that order:

- **Overview**: the `assistant` host action and the command that turns it on, and the turn running now.
- **Settings**: T-4045's `AssistantSettings`.
- **Prompt**: T-4044's `PromptEditor`.
- **Activity**: the assistant's runs, one per conversation's newest turn, paged twenty at a time, newest first, with the activity log's pager. The assistant logs no activity document, so there are no entries to show.

`AgentPage` gains what the page needs and keeps the other pages as they are: a way to leave out the Runs tab, which would repeat Activity, and an Activity panel a page gives in place of `ActivityLog`.

`/api/roles/assistant` fails today: it asks `activity.document` for the assistant, which flai refuses (`workitem.NoActivity`). Answer an empty document for such a role instead. The rail lists Assistant at `/workflow/assistant` already, from `agent.status`; keep it in `sitemenu.ts` after the three built-in pages, and cover it in the test.

Left out of the planner's Overview: the conversations' count and a link to the Assistant page, which S-0954 and S-0955 build and which do not exist on this branch yet.

Waits for T-4045 and T-4044, whose components it holds, and T-4062, whose runs it pages.

## Done when

The page test covers each tab, their order, the paging, and the read-only state; the roles route test covers the assistant's empty document; `sitemenu.test.ts` covers the entry; and the flaiover tiers pass under `flai test` on the files.

## Notes
