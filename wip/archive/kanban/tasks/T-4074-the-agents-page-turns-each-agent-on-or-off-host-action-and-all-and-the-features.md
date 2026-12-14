---
id: T-4074
type: task
nature: feature
title: The Agents page turns each agent on or off, host action and all, and the Features page lists no agent's action
status: done
parent: S-0963
owner: alex
created: 2026-12-14T20:32:36Z
updated: 2026-12-14T20:47:01Z
transitions:
  - to: ready
    at: 2026-12-14T20:32:52Z
    by: agent-S-0963
  - to: in-progress
    at: 2026-12-14T20:32:52Z
    by: agent-S-0963
  - to: done
    at: 2026-12-14T20:47:01Z
    by: agent-S-0963
stream: S-0963
tags: []
touches: [flaiover/src/lib/agents.ts, flaiover/src/lib/agents.test.ts, flaiover/src/lib/settings.ts, flaiover/src/lib/components/AgentsPanel.svelte, flaiover/src/lib/components/AgentsPanel.svelte.test.ts, flaiover/src/lib/components/AssistantSettings.svelte, flaiover/src/lib/components/AssistantSettings.svelte.test.ts, flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/routes/assistant/+page.svelte, flaiover/src/routes/assistant/page.svelte.test.ts, docs/users/flaiover.md, design/system/flaiover-dashboard.md]
usage:
  source: log
  seconds: 849
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 83
      output: 29633
      cache_read: 7452942
      cache_write: 154408
      cost: 3.0167
---
# T-4074 The Agents page turns each agent on or off, host action and all, and the Features page lists no agent's action

## Work

Uses the `action` and `action_on` fields T-4073 adds to `settings.get`'s `host.agent.agents[]`; it can be written beside T-4073, since the shape is fixed in T-4073's Work, and an older flai that sends neither keeps today's behaviour.

- `agents.ts`: a tile carries its agent's `action` and `actionOn`. It is `enabled` only when its block's `enabled` is on and, where it has an action, that action is on.
- Turning a tile on while its action is off posts `{kind: 'action', action, on: true}` to `/api/settings` first, then the manifest change that sets its enabled key on. That change also sets `enabled: false` on each other tile that names the same action and whose own block is on, so that turning one agent on turns on no other. Turning a tile off sets only its enabled key off and leaves the action alone. `enablementRequest` becomes a list of requests, and `agentSave` puts the action first when the pane turns the agent on. `AgentsPanel.svelte` and `AssistantSettings.svelte` post each in order and stop at the first refusal.
- `SettingsPanel.svelte`, the Features page's actions section, leaves out every action some agent names as its `action`. It says, with a link, that agents are turned on and off on the Agents page.
- `routes/assistant/+page.svelte`'s off notice says that Enabled on the Agents page, or on the assistant's Settings tab, turns it on, host action included.
- Docs: `docs/users/flaiover.md` (Configuration pages, Features, Agents, Assistant) and `design/system/flaiover-dashboard.md` § The Agents page (S-0949), § The Assistant page (S-0955), and § The assistant's page (S-0956).

## Done when

- A tile whose block is on but whose action is off shows off. Turning it on posts the action and then the key, with a test.
- The Features page shows no checkbox for an action that an agent names, with a test.
- `flai test` on the changed paths passes.

## Notes
