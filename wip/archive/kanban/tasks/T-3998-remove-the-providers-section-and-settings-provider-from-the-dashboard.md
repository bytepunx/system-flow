---
id: T-3998
type: task
nature: improvement
title: Remove the Providers section and settings.provider from the dashboard
status: done
parent: S-0945
owner: alex
created: 2026-12-11T19:13:03Z
updated: 2026-12-12T03:58:29Z
transitions:
  - to: ready
    at: 2026-12-12T03:48:08Z
    by: agent-S-0945
  - to: in-progress
    at: 2026-12-12T03:48:09Z
    by: agent-S-0945
  - to: done
    at: 2026-12-12T03:58:29Z
    by: agent-S-0945
stream: S-0945
tags: [dashboard]
touches: [flaiover/src/lib/server/agent.ts, flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/settings.ts, flaiover/src/lib/settingspages.ts, flaiover/src/lib/settingspages.test.ts, flaiover/src/lib/components/AgentFields.svelte, flaiover/src/lib/agent.ts, flaiover/src/lib/agent.test.ts, flaiover/src/lib/components/ItemEditor.svelte, flaiover/src/lib/components/ItemEditor.svelte.test.ts, flaiover/src/lib/components/NewItemForm.svelte, flaiover/src/lib/components/NewItemForm.svelte.test.ts, "flaiover/src/routes/items/[id]/item.svelte.test.ts"]
after: [T-3997]
usage:
  source: log
  seconds: 620
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 338
      output: 24788
      cache_read: 5504203
      cache_write: 213930
      cost: 2.7476
---
# T-3998 Remove the Providers section and settings.provider from the dashboard

## Work

Follow T-3997 in the dashboard:

- Take `settings.provider` out of the method allow-list in `flaiover/src/lib/server/agent.ts`, the `providers` section out of the Agents page (`SettingsPanel.svelte`, `settingspages.ts`), and the `provider` kind and form out of `settings.ts`.
- Where the Agents page edits a harness, its form gains the provider fields (`api`, `base_url`, `key_env`, `spend_key_env`, `models`), sent in `settings.harness` and shown with the key's set state from `settings.get`, as the Providers section showed them.
- Take the provider field out of `AgentFields.svelte`, the story editor and new-item form, and the agent line (`agent.ts`'s `via <provider>`).
- Leave the budget banner's `provider`: it is the budget state's key, which ADR-0369 keeps.

Waits for T-3997, whose host API it follows.

## Done when

The flaiover tiers pass under `flai test` on the changed files, and no page, form, or test names an agent's provider or `settings.provider`.

## Notes
