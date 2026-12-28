---
id: S-1036
type: story
nature: improvement
title: "Every dashboard page that shows a refusal draws its actions as buttons: Turn on, Accept again, Upgrade flai, and Reload"
status: done
parent: E-0043
owner: alex
created: 2026-12-23T03:55:12Z
updated: 2026-12-24T23:52:42Z
transitions:
  - to: ready
    at: 2026-12-23T04:26:08Z
    by: alex
  - to: in-progress
    at: 2026-12-24T22:34:59Z
    by: agent-S-1036
  - to: review
    at: 2026-12-24T23:51:48Z
    by: agent-S-1036
  - to: validate
    at: 2026-12-24T23:52:30Z
    by: flai
  - to: done
    at: 2026-12-24T23:52:42Z
    by: alex
tags: [dashboard]
topics: [dashboard, acceptance]
touches: [flaiover/src/lib/refusal.ts, flaiover/src/lib/refusal.test.ts, flaiover/src/lib/components/Refusal.svelte, flaiover/src/lib/components/Refusal.svelte.test.ts, design/components/flaiover/src/lib/components/Refusal.examples.json, "flaiover/src/routes/merge/[id]/+page.svelte", flaiover/src/routes/template-upgrade/+page.svelte, flaiover/src/routes/template-upgrade/template-upgrade.svelte.test.ts, flaiover/src/routes/ops/tests/+page.svelte, flaiover/src/routes/ops/tests/tests.svelte.test.ts, flaiover/src/routes/ops/images/+page.svelte, flaiover/src/routes/ops/images/images.svelte.test.ts, flaiover/src/routes/ops/klusters/+page.svelte, flaiover/src/routes/ops/klusters/klusters.svelte.test.ts, flaiover/src/routes/assistant/+page.svelte, flaiover/src/routes/assistant/page.svelte.test.ts, flaiover/src/routes/api/assistant/prompt/+server.ts, flaiover/src/routes/api/assistant/prompt/prompt.test.ts, flaiover/src/lib/components/AssistantSettings.svelte, flaiover/src/lib/components/AssistantSettings.svelte.test.ts, flaiover/src/lib/components/StrategicSettings.svelte, flaiover/src/lib/components/StrategicSettings.svelte.test.ts, flaiover/src/lib/components/HarnessesPanel.svelte, flaiover/src/lib/components/HarnessesPanel.svelte.test.ts, flaiover/src/lib/harnesses.ts, flaiover/src/lib/harnesses.test.ts, flaiover/src/lib/components/PromptEditor.svelte, flaiover/src/lib/components/PromptEditor.svelte.test.ts, flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/settings.ts, flaiover/src/lib/settings.test.ts, flaiover/src/lib/components/HostAddresses.svelte, flaiover/src/lib/components/HostAddresses.svelte.test.ts, flaiover/src/lib/components/AgentsPanel.svelte, flaiover/src/lib/components/AgentsPanel.svelte.test.ts, flaiover/src/lib/components/StoryAgentsPage.svelte, flaiover/src/lib/components/StoryAgentsPage.svelte.test.ts, flaiover/src/lib/components/AcceptFindings.svelte, flaiover/src/lib/components/AcceptFindings.svelte.test.ts, "flaiover/src/routes/api/items/[id]/accept/+server.ts", "flaiover/src/routes/api/items/[id]/accept/accept.test.ts", design/system/flaiover-dashboard.md, docs/users/flaiover.md, flaiover/src/routes/merge/merge.svelte.test.ts, flaiover/src/routes/workflow/assistant/page.svelte.test.ts, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, "flaiover/src/routes/agents/[agent]/page.svelte.test.ts", flaiover/src/routes/board/+page.svelte, "flaiover/src/routes/items/[id]/+page.svelte"]
after: [S-1032, S-1035]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4622
  priced_by: harness
  turns:
    - day: 2026-12-24
      ceremony: 3
      work: 97
  subagents:
    - type: general-purpose
      runs: 5
      calls: 293
      cost: 15.8452
      last: 2026-12-24T23:39:01Z
  models:
    - model: claude-opus-5-5
      input: 2555
      output: 280029
      cache_read: 53611079
      cache_write: 1299532
      cost: 24.3586
  strategic:
    - kind: orchestrator
      seconds: 11
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 3
          output: 17
          cache_read: 104986
          cache_write: 16976
          cost: 0.0457
        - model: claude-opus-5-6
          input: 1
          output: 5
          cache_read: 39387
          cache_write: 11969
          cost: 0.0461
forecast:
  duration: 2h
  delivery: 2026-12-25T00:54:00Z
  basis: "Its own forecast of 2h; 2nd in the pull order with an in-progress limit of 4, behind S-1014, S-1039, S-1040, S-1041 and S-0241."
  by: flai
  at: 2026-12-24T21:54:41Z
finalized:
  by: alex
  at: 2026-12-23T04:25:19Z
---
# S-1036 Every dashboard page that shows a refusal draws its actions as buttons: Turn on, Accept again, Upgrade flai, and Reload

## Goal

Wherever the dashboard shows a refusal from the host API, it draws the refusal's actions as buttons through S-1032's `Actions.svelte`, in place of the command it shows today. About twenty places take the command from a refusal's `enable` field and show "or on the host, in the project, run `flai serve enable <action>`". Each of them shows **Turn on** while `settings` is on. A refused acceptance shows **Accept again** or **Upgrade flai**, and the accept route's "reload the board, or run `flai board` there" becomes **Reload**. A test or verify result shows the command's own output that S-1035 returns.

This is section B of E-0043's inventory, the dashboard's half, together with the C rows that come from a refusal.

## Acceptance criteria

- [x] `lib/refusal.ts` reads a refusal's actions from the response the API routes return (`respond()` in `lib/server/respond.ts` keeps `data`). `Refusal.svelte` draws its message and its actions with `Actions.svelte`. Against a flai older than S-1035, with only `enable`, it says which host action is off, with no command to type, and **Upgrade flai**.
- [x] Each place that shows a refusal's `enable` text draws `Refusal.svelte` instead: `routes/merge/[id]`, `routes/template-upgrade`, `routes/ops/tests`, `routes/ops/images`, `routes/ops/klusters`, `routes/assistant` and `routes/api/assistant/prompt`, `AssistantSettings.svelte`, `StrategicSettings.svelte`, `HarnessesPanel.svelte` and `lib/harnesses.ts`, `PromptEditor.svelte`, `SettingsPanel.svelte` and `lib/settings.ts` (`allowed()`), `HostAddresses.svelte`, `AgentsPanel.svelte`, and `StoryAgentsPage.svelte`. None of them shows `flai serve enable` any longer.
- [x] A refused acceptance (`AcceptFindings.svelte`, `routes/api/items/[id]/accept`) draws **Accept again** or **Upgrade flai** from the refusal. The accept route's "reload the board, or run `flai board` there" becomes a **Reload** button.
- [x] Ops › Tests shows a failed run's standard error where it said to run `flai test --json` on the host.
- [x] Component and route tests cover each place: a refusal with actions, an older flai's refusal with only `enable`, and `settings` off. `docs/users/flaiover.md` says what a refusal shows.

## Tasks
- T-4408 lib/refusal.ts reads a refusal's actions, and Refusal.svelte draws its message and buttons, with an older flai's enable as a fallback
- T-4409 The merge, template upgrade, Ops, and Assistant pages draw a refusal with Refusal.svelte, and Ops › Tests shows a failed run's output
- T-4410 The settings, harness, prompt, and host address panels draw a refusal with Refusal.svelte
- T-4411 The agents panels draw a refusal with Refusal.svelte, and a refused acceptance shows Accept again, Upgrade flai, or Reload
- T-4412 The dashboard user guide says what a refusal shows and what its buttons do

## Notes

The epic's proposed story 3, the dashboard's half.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flaiover/src/lib/refusal.ts`, `Refusal.svelte`, their tests, and the examples file (new) | Criterion 1. Design: `design/components/README.md` gives every component an examples file. |
| The six route pages and `routes/api/assistant/prompt`, with their tests; `lib/merge.test.ts` covers the merge page, which has no test of its own | Criteria 2 and 4. Layout: the explorer found each `enable` text by line. |
| `AssistantSettings.svelte`, `StrategicSettings.svelte`, `HarnessesPanel.svelte`, `lib/harnesses.ts`, `PromptEditor.svelte`, `SettingsPanel.svelte`, `lib/settings.ts`, `HostAddresses.svelte`, and their tests | Criterion 2. Layout, as above. |
| `AgentsPanel.svelte`, `StoryAgentsPage.svelte`, `AcceptFindings.svelte`, `routes/api/items/[id]/accept/+server.ts`, and their tests | Criteria 2 and 3. |
| `docs/users/flaiover.md` | Criterion 5. |
| `design/system/flaiover-dashboard.md` | Co-change, 72%: the pages are described there. |

Not taken: `docs/users/flai.md` (36%) and `design/system/flai-cli.md` (33%), flai's side, which S-1035 changes. No folder touch.

`after`:

- S-1032: this story reads its `Actions.svelte`, which draws each refusal's buttons.
- S-1035: this story reads the actions S-1035 puts in a refusal's data, and the standard error a test result returns.

Figures:

- Forecast 2h, raised from `flai forecast`'s 1h35m. There are sixteen places across routes and panels, each with its own test, after one shared component. The edits are mechanical, but each page's refusal handling is its own.
- Cost of delay: waiting for the epic's input on TH-1580.
- 2026-12-24T23:52:30Z: moved to validate: approved by alex at 2026-12-24T23:51:55Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
