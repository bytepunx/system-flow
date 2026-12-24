---
id: S-1037
type: story
nature: improvement
title: Each page notice that says a host action is off is one component with a Turn on button, in place of flai serve enable to type
status: ready
parent: E-0043
owner: alex
created: 2026-12-23T03:56:08Z
updated: 2026-12-23T21:03:16Z
transitions:
  - to: ready
    at: 2026-12-23T04:26:10Z
    by: alex
tags: [dashboard]
topics: [dashboard]
touches: [flaiover/src/lib/components/HostActionNotice.svelte, flaiover/src/lib/components/HostActionNotice.svelte.test.ts, design/components/flaiover/src/lib/components/HostActionNotice.examples.json, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/components/MergeQueue.svelte, flaiover/src/lib/components/MergeQueue.svelte.test.ts, flaiover/src/lib/components/PublishBanner.svelte, flaiover/src/lib/components/PublishBanner.svelte.test.ts, flaiover/src/lib/components/AgentPage.svelte, flaiover/src/lib/components/AgentPage.svelte.test.ts, flaiover/src/lib/components/PlannerPanel.svelte, flaiover/src/lib/components/PlannerPanel.svelte.test.ts, flaiover/src/lib/storyagents.ts, flaiover/src/lib/storyagents.test.ts, flaiover/src/lib/components/HostCleanup.svelte, flaiover/src/lib/components/HostCleanup.svelte.test.ts, flaiover/src/lib/components/HostProcesses.svelte, flaiover/src/lib/components/HostProcesses.svelte.test.ts, flaiover/src/lib/components/HostPanel.svelte, flaiover/src/lib/components/HostPanel.svelte.test.ts, flaiover/src/lib/components/HostAddresses.svelte, flaiover/src/lib/components/HostAddresses.svelte.test.ts, flaiover/src/routes/design/components/+page.svelte, flaiover/src/routes/design/components/components.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md, flaiover/src/lib/components/HostAgentNotice.svelte, flaiover/src/lib/components/HostAgentNotice.svelte.test.ts, design/components/flaiover/src/lib/components/HostAgentNotice.examples.json]
after: [S-1032]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 8
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 4
          output: 19
          cache_read: 115390
          cache_write: 17901
          cost: 0.0499
forecast:
  duration: 1h30m
  delivery: 2026-12-25T15:53:00Z
  basis: "Raised from flai forecast's 1h2m and from the earlier 1h15m: one component and eleven hard-coded notices, each with its own test, plus HostAgentNotice's two buttons that TH-1582 group 2f added."
  by: planner-E-0043
  at: 2026-12-23T21:03:16Z
finalized:
  by: alex
  at: 2026-12-23T04:25:21Z
---
# S-1037 Each page notice that says a host action is off is one component with a Turn on button, in place of flai serve enable to type

## Goal

Every notice the dashboard writes itself to say that a host action is off, and to tell the operator to run `flai serve enable <action>` on the host, becomes one component: `HostActionNotice.svelte`. It names the host action, shows **Turn on** through `settings.action` while `settings` is on, and gives the operators guide's reason while it is not. A page adds a notice only through it, so no page can add the command text back.

This is the "turn on" half of section C of E-0043's inventory: the notices that are hard-coded rather than taken from a refusal, which S-1036 covers.

## Acceptance criteria

- [ ] `HostActionNotice.svelte` takes a host action and draws the notice: which action is off, **Turn on** while `settings` is on, and the operators guide's reason while it is off. It draws no **Turn on** for `settings`, `auto-approve`, or `auto-upgrade`. It uses `Actions.svelte`'s gate rather than a second copy of it.
- [ ] Each hard-coded notice uses it: `Review.svelte` (checks), `MergeQueue.svelte`, `PublishBanner.svelte`, `AgentPage.svelte`'s `enableCommand` snippet and `PlannerPanel.svelte`, which imports it, `lib/storyagents.ts`, `HostCleanup.svelte`, `HostProcesses.svelte`, `HostPanel.svelte`, `HostAddresses.svelte`, and `routes/design/components`. None of them names `flai serve enable` any longer.
- [ ] `HostAgentNotice.svelte`, which TH-1582 group 2f added (inventory rows C47 and C48 in `design/system/flaiover-dashboard.md`), draws **Set the agent** through `settings.agent`, or links to the page that sets it, and **Stop the agent** through `agent.stop`, with `Actions.svelte`, in place of telling the operator to do either on the host. Group 2f's other rows (C42, C51, C53) are in files criterion 2 already changes, and name no command once they are done.
- [ ] `SettingsPanel.svelte`'s `flai serve disable settings` stays, since turning `settings` off is a shell step (ADR-0039).
- [ ] Component tests cover the notice with `settings` on, with it off, and for a shell-only host action, and each changed component's test finds **Turn on**, or the button it draws. `docs/users/flaiover.md` says what the notice does.

## Tasks
- T-4413 HostActionNotice names a host action that is off and offers Turn on through Actions' gate
- T-4414 The review page, the merge queue, the publish banner, and the agent pages draw HostActionNotice in place of flai serve enable
- T-4415 The Host page's panels and the Components page draw HostActionNotice in place of flai serve enable
- T-4416 The dashboard user guide says what the host action notice shows and what Turn on does
- T-4497 HostAgentNotice draws Set the agent and Stop the agent through Actions in place of what to do on the host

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
