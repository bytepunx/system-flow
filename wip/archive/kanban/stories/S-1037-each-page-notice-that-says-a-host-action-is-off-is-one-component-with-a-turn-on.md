---
id: S-1037
type: story
nature: improvement
title: Each page notice that says a host action is off is one component with a Turn on button, in place of flai serve enable to type
status: done
parent: E-0043
owner: alex
created: 2026-12-23T03:56:08Z
updated: 2026-12-24T21:08:42Z
transitions:
  - to: ready
    at: 2026-12-23T04:26:10Z
    by: alex
  - to: in-progress
    at: 2026-12-24T16:28:41Z
    by: agent-S-1037
  - to: review
    at: 2026-12-24T17:13:44Z
    by: agent-S-1037
  - to: in-progress
    at: 2026-12-24T17:29:23Z
    by: alex
  - to: review
    at: 2026-12-24T17:50:29Z
    by: agent-S-1037
  - to: validate
    at: 2026-12-24T17:54:21Z
    by: flai
  - to: in-progress
    at: 2026-12-24T17:54:49Z
    by: flai
  - to: review
    at: 2026-12-24T18:01:51Z
    by: agent-S-1037
  - to: validate
    at: 2026-12-24T21:07:41Z
    by: flai
  - to: done
    at: 2026-12-24T21:08:42Z
    by: alex
blocked:
  - from: 2026-12-24T17:50:40Z
    until: 2026-12-24T17:50:45Z
    reason: awaiting the operator on TH-1628
tags: [dashboard]
topics: [dashboard]
touches: [flaiover/src/lib/components/HostActionNotice.svelte, flaiover/src/lib/components/HostActionNotice.svelte.test.ts, design/components/flaiover/src/lib/components/HostActionNotice.examples.json, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/components/MergeQueue.svelte, flaiover/src/lib/components/MergeQueue.svelte.test.ts, flaiover/src/lib/components/PublishBanner.svelte, flaiover/src/lib/components/PublishBanner.svelte.test.ts, flaiover/src/lib/components/AgentPage.svelte, flaiover/src/lib/components/AgentPage.svelte.test.ts, flaiover/src/lib/components/PlannerPanel.svelte, flaiover/src/lib/components/PlannerPanel.svelte.test.ts, flaiover/src/lib/storyagents.ts, flaiover/src/lib/storyagents.test.ts, flaiover/src/lib/components/HostCleanup.svelte, flaiover/src/lib/components/HostCleanup.svelte.test.ts, flaiover/src/lib/components/HostProcesses.svelte, flaiover/src/lib/components/HostProcesses.svelte.test.ts, flaiover/src/lib/components/HostPanel.svelte, flaiover/src/lib/components/HostPanel.svelte.test.ts, flaiover/src/lib/components/HostAddresses.svelte, flaiover/src/lib/components/HostAddresses.svelte.test.ts, flaiover/src/routes/design/components/+page.svelte, flaiover/src/routes/design/components/components.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md, flaiover/src/lib/components/HostAgentNotice.svelte, flaiover/src/lib/components/HostAgentNotice.svelte.test.ts, flaiover/src/lib/components/Actions.svelte, flaiover/src/lib/components/AnalyzerPanel.svelte, flaiover/src/lib/components/AnalyzerPanel.svelte.test.ts, flaiover/src/lib/components/OrchestratorPanel.svelte, flaiover/src/lib/components/OrchestratorPanel.svelte.test.ts, flaiover/src/lib/components/RolePage.svelte, flaiover/src/lib/components/RolePage.svelte.test.ts, flaiover/src/lib/components/StoryAgentsPage.svelte.test.ts, "flaiover/src/routes/agents/[agent]/page.svelte.test.ts", "flaiover/src/routes/api/agents/[agent]/agents.test.ts", flaiover/src/routes/workflow/assistant/page.svelte.test.ts, flaiover/src/lib/components/StoryAgentsPage.svelte, "flaiover/src/routes/agents/[agent]/+page.svelte", "flaiover/src/routes/workflow/[role]/+page.svelte", flaiover/src/routes/workflow/analyzer/+page.svelte, flaiover/src/routes/workflow/assistant/+page.svelte, flaiover/src/routes/workflow/orchestrator/+page.svelte, flaiover/src/routes/workflow/planner/+page.svelte]
after: [S-1032]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4435
  priced_by: harness
  turns:
    - day: 2026-12-24
      ceremony: 8
      work: 147
  subagents:
    - type: general-purpose
      runs: 6
      calls: 258
      cost: 9.6642
      last: 2026-12-24T17:36:59Z
  models:
    - model: claude-opus-5-5
      input: 2599
      output: 245153
      cache_read: 55876414
      cache_write: 1250062
      cost: 24.1623
  strategic:
    - kind: orchestrator
      seconds: 399
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 72
          output: 390
          cache_read: 2741940
          cache_write: 272487
          cost: 1.1456
        - model: claude-opus-5-6
          input: 1
          output: 5
          cache_read: 39387
          cache_write: 11969
          cost: 0.0461
        - model: claude-sonnet-5-6
          input: 52
          output: 245
          cache_read: 1948088
          cache_write: 412152
          cost: 1.2054
forecast:
  duration: 1h30m
  delivery: 2026-12-24T20:28:00Z
  basis: "Its own forecast of 1h30m; 5th in the pull order with an in-progress limit of 4, behind S-1014, S-0241, S-1034, S-1035 and S-1036."
  by: flai
  at: 2026-12-24T16:28:25Z
finalized:
  by: alex
  at: 2026-12-23T04:25:21Z
---
# S-1037 Each page notice that says a host action is off is one component with a Turn on button, in place of flai serve enable to type

## Goal

Every notice the dashboard writes itself to say that a host action is off, and to tell the operator to run `flai serve enable <action>` on the host, becomes one component: `HostActionNotice.svelte`. It names the host action, shows **Turn on** through `settings.action` while `settings` is on, and gives the operators guide's reason while it is not. A page adds a notice only through it, so no page can add the command text back.

This is the "turn on" half of section C of E-0043's inventory: the notices that are hard-coded rather than taken from a refusal, which S-1036 covers.

## Acceptance criteria

- [x] `HostActionNotice.svelte` takes a host action and draws the notice: which action is off, **Turn on** while `settings` is on, and the operators guide's reason while it is off. It draws no **Turn on** for `settings`, `auto-approve`, or `auto-upgrade`. It uses `Actions.svelte`'s gate rather than a second copy of it.
- [x] Each hard-coded notice uses it: `Review.svelte` (checks), `MergeQueue.svelte`, `PublishBanner.svelte`, `AgentPage.svelte`'s `enableCommand` snippet and `PlannerPanel.svelte`, which imports it, `lib/storyagents.ts`, `HostCleanup.svelte`, `HostProcesses.svelte`, `HostPanel.svelte`, `HostAddresses.svelte`, and `routes/design/components`. None of them names `flai serve enable` any longer.
- [x] `HostAgentNotice.svelte`, which TH-1582 group 2f added (inventory rows C47 and C48 in `design/system/flaiover-dashboard.md`), draws **Set the agent** through `settings.agent`, or links to the page that sets it, and **Stop the agent** through `agent.stop`, with `Actions.svelte`, in place of telling the operator to do either on the host. Group 2f's other rows (C42, C51, C53) are in files criterion 2 already changes, and name no command once they are done.
- [x] `SettingsPanel.svelte`'s `flai serve disable settings` stays, since turning `settings` off is a shell step (ADR-0039).
- [x] Component tests cover the notice with `settings` on, with it off, and for a shell-only host action, and each changed component's test finds **Turn on**, or the button it draws. `docs/users/flaiover.md` says what the notice does.

## Tasks
- T-4413 HostActionNotice names a host action that is off and offers Turn on through Actions' gate
- T-4414 The review page, the merge queue, the publish banner, and the agent pages draw HostActionNotice in place of flai serve enable
- T-4415 The Host page's panels and the Components page draw HostActionNotice in place of flai serve enable
- T-4416 The dashboard user guide says what the host action notice shows and what Turn on does
- T-4497 HostAgentNotice draws Set the agent and Stop the agent through Actions in place of what to do on the host
- T-4547 HostAddresses' save message draws Turn on for dashboard, and the Host page's give-up messages draw Check again, in place of text that points elsewhere
- T-4548 AgentPage's host action notice reads the page's state again after Turn on, and the guide and design name no flai serve enable for these pages

## Notes

The epic's proposed story 4, split in two: this story covers the host action notices, and S-1038 covers the "upgrade flai on the host" notices.

### Planning

Revisited by planner-E-0043 on 2026-12-23 for TH-1582 group 2f, which the operator confirmed: this story takes rows C6–C14, C42, C47, C48, C51, and C53, and is widened to `HostAgentNotice.svelte`. Criterion 3 and task T-4497 were added for the rows it did not cover; the other criteria are as they were.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `HostActionNotice.svelte`, its test, and its examples file (new) | Criterion 1. Design: `design/components/README.md` gives every component an examples file. |
| `Review.svelte`, `MergeQueue.svelte`, `PublishBanner.svelte`, `AgentPage.svelte`, `PlannerPanel.svelte`, `lib/storyagents.ts`, and their tests | Criterion 2. Layout: the explorer found each hard-coded `flai serve enable` by line. `PlannerPanel.svelte` imports `AgentPage.svelte`'s `enableCommand` snippet. |
| `HostCleanup.svelte`, `HostProcesses.svelte`, `HostPanel.svelte`, `HostAddresses.svelte`, `routes/design/components/+page.svelte`, and their tests | Criterion 2. Layout, as above. Rows C51 and C53 are in `HostPanel.svelte` and `HostProcesses.svelte`. |
| `HostAgentNotice.svelte`, its test, and its examples file (new) | Declared by TH-1582 group 2f. Criterion 3: rows C47 and C48. The component has no examples file yet; the task adds it if `flai check` asks for it. |
| `docs/users/flaiover.md` | Criterion 5. |
| `design/system/flaiover-dashboard.md` | Co-change, 69%: the pages are described there. |

Not taken: `docs/users/flai.md` (34%) and `design/system/flai-cli.md` (31%), since no flai behaviour changes. No folder touch. `SettingsPanel.svelte` is left out on purpose (criterion 4).

Tasks in three layers: T-4413 and T-4497; then T-4414 and T-4415; then T-4416.

`after`: S-1032. This story reads its `Actions.svelte`, whose gate the notice uses.

Figures:

- Forecast 1h30m, raised from `flai forecast`'s 1h2m and from the 1h15m it had before the widening. The work is one component and eleven hard-coded notices, each with a test to change, plus two buttons in `HostAgentNotice.svelte`.
- Cost of delay: waiting for the epic's input on TH-1580.
- 2026-12-24T17:29:23Z: moved to in-progress: Criterion 2 must be met correctly - add the missing button/action link and do not simply change the text.
- 2026-12-24T17:54:21Z: moved to validate: approved by orchestrator at 2026-12-24T17:53:43Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
- 2026-12-24T17:54:49Z: moved to in-progress: state job S-1037-20261224T175422Z on entering validate: suite smoke failed: flai verify S-1037 --all --suite smoke exited 1: verify: S-1037 stopped at sync (failed); its output is in /home/alex/git/bytepunx/system-flow/.flai-cache/verify/jobs/S-1037.state.log
- 2026-12-24T21:07:41Z: moved to validate: approved by alex at 2026-12-24T21:07:07Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
