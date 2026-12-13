---
id: S-0956
type: story
nature: feature
title: The assistant's page under Agents holds its settings and a prompt editor for the project's additions to its baseline
status: done
parent: E-0038
owner: alex
created: 2026-12-11T19:11:26Z
updated: 2026-12-13T02:18:36Z
transitions:
  - to: ready
    at: 2026-12-12T19:10:06Z
    by: alex
  - to: in-progress
    at: 2026-12-13T01:17:31Z
    by: agent-S-0956
  - to: review
    at: 2026-12-13T02:16:29Z
    by: agent-S-0956
  - to: done
    at: 2026-12-13T02:18:36Z
    by: orchestrator
tags: [dashboard]
topics: [agents, assistant, settings]
touches: [flaiover/src/routes/workflow/assistant/+page.svelte, flaiover/src/routes/workflow/assistant/page.svelte.test.ts, flaiover/src/routes/api/assistant/settings/+server.ts, flaiover/src/lib/components/AssistantSettings.svelte, flaiover/src/lib/components/AssistantSettings.svelte.test.ts, flaiover/src/lib/components/PromptEditor.svelte, flaiover/src/lib/components/PromptEditor.svelte.test.ts, flaiover/src/lib/sitemenu.ts, flaiover/src/lib/sitemenu.test.ts, design/components/flaiover/src/lib/components/AssistantSettings.examples.json, design/components/flaiover/src/lib/components/PromptEditor.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/system/strategic-agents.md, flai/internal/serve/agents_state.go, flai/internal/serve/agents_state_test.go, flaiover/src/routes/api/assistant/prompt/+server.ts, flaiover/src/routes/api/assistant/prompt/prompt.test.ts, flaiover/src/lib/agents.test.ts, flaiover/src/lib/agents.ts, flaiover/src/lib/components/AgentsPanel.svelte.test.ts, design/components/flaiover/src/lib/components/AgentPage.examples.json, flaiover/src/lib/components/AgentPage.svelte, flaiover/src/lib/components/AgentPage.svelte.test.ts, flaiover/src/lib/strategic.test.ts, flaiover/src/lib/strategic.ts, "flaiover/src/routes/api/roles/[name]/+server.ts", "flaiover/src/routes/api/roles/[name]/roles.test.ts", design/issues/I-0472-the-assistant-s-page-does-not-read-its-runs-again-when-a-turn-starts-or-ends.md, design/issues/summary.md]
after: [S-0947, S-0953]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 3550
  priced_by: harness
  turns:
    - day: 2026-12-13
      ceremony: 3
      work: 55
  subagents:
    - type: explorer
      runs: 1
      calls: 49
      cost: 0.4417
      last: 2026-12-13T01:18:50Z
    - type: general-purpose
      runs: 4
      calls: 189
      cost: 8.22
      last: 2026-12-13T01:57:09Z
  models:
    - model: claude-haiku-5-5
      input: 100
      output: 36986
      cache_read: 6239787
      cache_write: 189067
      cost: 0.4417
    - model: claude-opus-5-5
      input: 522
      output: 158167
      cache_read: 34796903
      cache_write: 848761
      cost: 15.3708
  strategic:
    - kind: orchestrator
      seconds: 142
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 31
          output: 259
          cache_read: 1332717
          cache_write: 134539
          cost: 0.5157
        - model: claude-sonnet-5-5
          input: 2
          output: 710
          cache_read: 36712
          cache_write: 958
          cost: 0.0324
cost_of_delay:
  value: 40.39
  by: system-flow
  at: 2026-12-12T07:33:24Z
forecast:
  duration: 37m
  delivery: 2026-12-13T02:40:00Z
  basis: "Its own forecast of 37m; 3rd in the pull order with an in-progress limit of 2, behind S-0954 and S-0955."
  by: flai
  at: 2026-12-13T01:17:06Z
finalized:
  by: alex
  at: 2026-12-12T19:09:40Z
---
# S-0956 The assistant's page under Agents holds its settings and a prompt editor for the project's additions to its baseline

## Goal

The assistant is configured like every other agent: its page sits under the rail's Agents group, on the shared agent page layout. There the operator sets what changes how it behaves and edits, in a prompt editor, the project's own instructions to the assistant, which flai adds to the baseline definition of how the assistant works.

## Acceptance criteria

- [x] The rail's Agents group lists Assistant, opening its page on the shared agent page layout, with tabs for Overview, Settings, Prompt, and Activity.
- [x] The Settings tab sets the assistant's settings that `flai manifest set` holds for it, and shows its harness and model with a link to the Agents settings page that sets them.
- [x] The Prompt tab shows the baseline definition read-only and, below it, an editor for the text below the marker of `design/workflows/roles/assistant.md`, which saves only that text and is committed through flai with the markdown lint flai applies, a refusal said beside the editor.
- [x] The Activity tab pages the assistant's runs twenty entries at a time, newest first.
- [x] Every change needs the `settings` host action for the project, and the page says so and names the command while it is off.
- [x] `design/system/flaiover-dashboard.md` and a section of its own in `docs/users/flaiover.md` describe the page.

## Tasks
- T-4044 Write the PromptEditor: the baseline read-only and the project's text below the marker editable, saved alone through flai
- T-4045 Write the AssistantSettings component: the assistant's manifest settings and its harness and model with a link to the Agents settings page
- T-4046 Add the assistant's page under the rail's Agents group on the AgentPage layout, with Overview, Settings, Prompt, and Activity tabs
- T-4047 Describe the assistant's page and its prompt editor in the dashboard design and the user guide
- T-4062 Report every conversation's newest assistant turn in agent.status, not twenty of them, so the Activity tab can page them

## Notes

The role file's text above its marker is flai's baseline and is never edited from the page.

### Planning

Touches, and where each came from:

- `flaiover/src/lib/components/PromptEditor.svelte` and its test and examples, `flaiover/src/routes/api/assistant/settings/+server.ts`: layout. The document editor already lints as the operator types and saves through `doc.save` (ADR-0145); the route writes only the text below the marker (T-4044).
- `flaiover/src/lib/components/AssistantSettings.svelte` and its test and examples: layout, over `StrategicSettings.svelte` as the other agents' pages use it (T-4045).
- `flaiover/src/routes/workflow/assistant/+page.svelte`, `page.svelte.test.ts`, `flaiover/src/lib/sitemenu.ts` and its test: layout. The strategic agents' pages live under `/workflow/<role>`, listed in the Agents group of `sitemenu.ts` (T-4046).
- `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`: the criteria name them (T-4047).
- Left out: flai's documents `flai touches suggest` ranks first for these seeds, which this dashboard-only story does not change.

`after`:

- S-0947: the page is built on the `AgentPage` layout, `Tabs`, and `ActivityLog` that S-0947 writes.
- S-0953: the prompt editor edits the role file `design/workflows/roles/assistant.md` and shows the baseline `flai/internal/roles/baseline/assistant.md` that S-0953 ships, and the Settings tab sets the assistant's manifest keys S-0953 adds.

Figures:

- Forecast 37m, its delivery kept current by flai serve with the pull order: `flai forecast` as given on 2026-12-12, 116 s per unit of size over 167 done feature stories on claude-opus-5-5 in the large band, times size 19. Kept.
- Cost of delay 40.39 USD a week: `flai cod`, the 37m share of E-0038's 500 USD a week penalty over 7h38m forecast for its 10 open stories without inputs, recomputed on 2026-12-12 after S-0952 was cancelled (the operator deferred the testing and close-out agents on TH-1464). Kept as computed.

### Accepted by the orchestrator

- Verified: 89f8c90b48da68e50c8fb25ad89dc39dc137985e
- At: 2026-12-13T02:18:36Z

Verdict: passed. The diff meets all six criteria; the close-out passed every step at 89f8c90b48da.
- 1: flaiover/src/routes/workflow/assistant/+page.svelte, flaiover/src/lib/sitemenu.ts, flaiover/src/lib/components/AgentPage.svelte, flaiover/src/lib/strategic.ts
- 2: flaiover/src/lib/components/AssistantSettings.svelte, flaiover/src/lib/agents.ts, flaiover/src/routes/workflow/assistant/+page.svelte
- 3: flaiover/src/lib/components/PromptEditor.svelte, flaiover/src/routes/api/assistant/prompt/+server.ts, flaiover/src/routes/api/roles/[name]/+server.ts
- 4: flaiover/src/routes/workflow/assistant/+page.svelte, flaiover/src/lib/strategic.ts, flai/internal/serve/agents_state.go
- 5: flaiover/src/routes/workflow/assistant/+page.svelte, flaiover/src/lib/components/AssistantSettings.svelte, flaiover/src/lib/components/PromptEditor.svelte
- 6: design/system/flaiover-dashboard.md, docs/users/flaiover.md
