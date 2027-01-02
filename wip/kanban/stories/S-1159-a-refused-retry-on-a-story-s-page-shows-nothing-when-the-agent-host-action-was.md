---
id: S-1159
type: story
nature: remediation
title: A refused Retry on a story's page shows nothing when the agent host action was turned off after the page loaded
status: backlog
owner: alex
created: 2027-01-02T08:59:18Z
updated: 2027-01-02T11:38:52Z
transitions: []
tags: [flaiover]
topics: [agents, dashboard]
touches: [flaiover/src/lib/components/StoryAgent.svelte, flaiover/src/lib/components/StoryAgent.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/issues/I-0582-a-refused-retry-on-a-story-s-page-shows-nothing-when-the-agent-host-action-was.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 134
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 24
          output: 15488
          cache_read: 2144613
          cache_write: 242571
          cost: 2.6793
    - kind: orchestrator
      seconds: 18
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 1
          output: 3
          cache_read: 104066
          cache_write: 10180
          cost: 0.1441
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2027-01-02T08:59:18Z
  value: 25
  by: planner-S-1159
  at: 2027-01-02T11:22:47Z
forecast:
  duration: 32m
  delivery: 2027-01-04T08:55:00Z
  basis: "Its own forecast of 32m; 37th in the pull order with an in-progress limit of 2, behind S-0997, S-1148, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127, S-1128, S-1129, S-1151, S-1154, S-1155, S-1157 and S-1158."
  by: flai
  at: 2027-01-02T11:38:52Z
finalized:
  by: orchestrator
  at: 2027-01-02T11:26:39Z
---
# S-1159 A refused Retry on a story's page shows nothing when the agent host action was turned off after the page loaded

## Goal

This story remediates [I-0582](../../../design/issues/I-0582-a-refused-retry-on-a-story-s-page-shows-nothing-when-the-agent-host-action-was.md), "A refused Retry on a story's page shows nothing when the agent host action was turned off after the page loaded". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0582 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0582 is closed with `flai issue close I-0582 --reason` saying what fixed it

## Tasks
- T-5018 The story page's Agent pane keeps a refused Retry's words and steps when flai no longer shows the agent, the guide says so, and I-0582 is closed

## Notes

Cost of delay inputs set by flai from I-0582. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-29T23:00:36Z, 3.4 days before this story; under one cycle counts as one).

### Planning

**Proposed solution.** The fix I-0582's instance proposes: `StoryAgent.svelte` draws the Agent section for any refusal, not only a refused start, so a refused Retry keeps its words and its **Turn on agent** button. The cause still stands on main.

**What the issue does not say.** Two things follow from that fix, and the task covers both.

- The section's line says flai serve has started no agent for the story. That is untrue of a story whose agent failed, so a refused Retry needs another line.
- Once **Turn on agent** passes, the failed agent and Retry come back, and the old refusal would be drawn beside them with a new **Turn on agent**. So the refusal goes when the action is on again.

**Left out.**

- The Activity page: it keeps every story's agent whether the action is on or off, so a refused Retry stays there.
- The board: its notice holds the refusal, whatever the card shows.
- `flaiover/src/lib/activity.ts`, which hides the agents while the action is off: the board's cards rely on it.
- An ADR: ADR-0402 already says that a message's steps ride beside its words.

**Tasks.** One, T-5018, so one layer. The change is a few lines in one component, and its tests, the two documents, and the issue's close belong with it.

**Touches.** The story declared none.

- `flaiover/src/lib/components/StoryAgent.svelte`: the component the issue names.
- `flaiover/src/lib/components/StoryAgent.svelte.test.ts`: layout, the component's tests.
- `design/system/flaiover-dashboard.md` and `docs/users/flaiover.md`: co-change, 5 of 30 commits each, and design. Each has a paragraph on a refused start of an agent.
- The issue's file and `design/issues/summary.md`: the second criterion.
- Left out, though co-change lists them: `flaiover/src/lib/activity.ts` and its test, the item and board pages, `ActivityView.svelte`, `HostAgentNotice.svelte`, `BoardCard.svelte`, and flai's Go files, since none of them changes.

No folder touch.

**After.** None. Everything this story reads is on main. S-1149, which adds a step kept to a shell to a failed start, changes the same component and its tests. This story reads nothing of it.

**Forecast.** 32m, flai's figure, unchanged. S-1146, a fix to one dashboard test file, took 27m.

**Cost of delay.** 25 USD a week, flai's figure from the 10m of time lost per cycle at 150 USD an hour, unchanged. It rests on one occurrence, which a review found by reading the code and no operator reported.
