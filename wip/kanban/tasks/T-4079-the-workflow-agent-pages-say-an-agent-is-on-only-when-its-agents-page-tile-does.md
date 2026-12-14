---
id: T-4079
type: task
nature: feature
title: The Workflow agent pages say an agent is on only when its Agents page tile does, and send the operator there to turn it on
status: backlog
parent: S-0963
owner: alex
created: 2026-12-14T20:34:22Z
updated: 2026-12-14T20:34:22Z
transitions: []
stream: S-0963
tags: [dashboard]
touches: [flaiover/src/lib/components/AgentPage.svelte, flaiover/src/lib/components/AgentPage.svelte.test.ts, flaiover/src/lib/components/RolePage.svelte, flaiover/src/lib/components/RolePage.svelte.test.ts, flaiover/src/lib/components/StoryAgentsPage.svelte, flaiover/src/lib/components/StoryAgentsPage.svelte.test.ts, flaiover/src/routes/workflow/assistant/+page.svelte, flaiover/src/routes/workflow/assistant/page.svelte.test.ts, design/components/flaiover/src/lib/components/AgentPage.examples.json, design/components/flaiover/src/lib/components/StoryAgentsPage.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4073, T-4074]
---
# T-4079 The Workflow agent pages say an agent is on only when its Agents page tile does, and send the operator there to turn it on

## Work

It reads the `action` and `action_on` fields T-4073 adds to `settings.get`'s `host.agent.agents[]`, and the rule T-4074 gives the Agents page's tiles for when an agent is on, so it waits for both. It also changes `docs/users/flaiover.md` and `design/system/flaiover-dashboard.md`, which T-4074 changes.

- `AgentPage.svelte`, `RolePage.svelte`, and `StoryAgentsPage.svelte` say a role is on or off from its host action alone: `role.action.enabled`, which `RoleStates` in `flai/internal/serve/agents_state.go` sets from the action. Once T-4074 lands, an agent whose block is turned off on the Agents page while its action stays on reads Off there and Idle here. That is the disagreement S-0963 is about, turned round.
- Make each page's state follow the agent's tile: on only while the agent's block is enabled and its host action is on, by the rule `agents.ts` gives the Agents page. Read it from `/api/settings`, `host.agent.agents[]` by the agent's key, or carry the block's `enabled` on the role's state; the page's model decides which.
- Where a page says the agent is off, say which of the two is off, and name the agent's tile on the Agents page, `/settings/agents`, as where it is turned on, in place of the shell command alone.
- `routes/workflow/assistant/+page.svelte` gives `AgentPage` the same state, so the assistant's Overview and its Settings tab, `AssistantSettings.svelte`, agree.
- Keep the examples of each component whose props change in step: `design/components/flaiover/src/lib/components/AgentPage.examples.json` and `StoryAgentsPage.examples.json`.
- Docs: in `design/system/flaiover-dashboard.md`, the sections on the strategic agents' pages, the assistant's page (S-0956), and the story agents' pages (S-0950); in `docs/users/flaiover.md`, the sections Planner, Orchestrator, The assistant's page, and Story agent, where they say what Off means.

## Done when

- A role whose block is off while its host action is on shows Off on its Workflow page, as its tile does on the Agents page, and so does one whose action is off, with a test of each.
- The Off line names the Agents page as where the agent is turned on, with a test.
- `flai test` on the changed paths passes.

## Notes
