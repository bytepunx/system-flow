---
id: T-4410
type: task
nature: improvement
title: The settings, harness, prompt, and host address panels draw a refusal with Refusal.svelte
status: done
parent: S-1036
owner: alex
created: 2026-12-23T03:55:36Z
updated: 2026-12-24T23:20:03Z
transitions:
  - to: ready
    at: 2026-12-24T23:02:28Z
    by: agent-S-1036
  - to: in-progress
    at: 2026-12-24T23:02:35Z
    by: agent-S-1036
  - to: done
    at: 2026-12-24T23:20:03Z
    by: agent-S-1036
stream: S-1036
tags: [dashboard]
touches: [flaiover/src/lib/components/AssistantSettings.svelte, flaiover/src/lib/components/AssistantSettings.svelte.test.ts, flaiover/src/lib/components/StrategicSettings.svelte, flaiover/src/lib/components/StrategicSettings.svelte.test.ts, flaiover/src/lib/components/HarnessesPanel.svelte, flaiover/src/lib/components/HarnessesPanel.svelte.test.ts, flaiover/src/lib/harnesses.ts, flaiover/src/lib/harnesses.test.ts, flaiover/src/lib/components/PromptEditor.svelte, flaiover/src/lib/components/PromptEditor.svelte.test.ts, flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/settings.ts, flaiover/src/lib/settings.test.ts, flaiover/src/lib/components/HostAddresses.svelte, flaiover/src/lib/components/HostAddresses.svelte.test.ts, flaiover/src/routes/workflow/assistant/page.svelte.test.ts]
after: [T-4409]
usage:
  source: log
  seconds: 1048
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 495
      output: 54302
      cache_read: 10396048
      cache_write: 252000
      cost: 4.7235
---
# T-4410 The settings, harness, prompt, and host address panels draw a refusal with Refusal.svelte

## Work

Criterion 2, the settings panels. It waits for T-4408, whose component it draws.

- Replace the `enable` text from a refusal with `Refusal.svelte` in `AssistantSettings.svelte` (about lines 118–133), `StrategicSettings.svelte` (205–206, 354–355), `HarnessesPanel.svelte` (438–444, 557–558) and `lib/harnesses.ts` (540–547, "Turn it on with: …"), `PromptEditor.svelte` (263–264, 314–317), `SettingsPanel.svelte` (478–479, 865, 902) and `lib/settings.ts` (`allowed()`, 1014–1024), and `HostAddresses.svelte` (155).
- `SettingsPanel.svelte`'s `flai serve disable settings` (about line 485) stays: turning `settings` off is a shell step by ADR-0039. `flai serve checks move`/`clear` and `flai serve project add` there are left to their own stories.

## Done when

- Each component's test finds the buttons for a refusal with actions and no `flai serve enable` text.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
