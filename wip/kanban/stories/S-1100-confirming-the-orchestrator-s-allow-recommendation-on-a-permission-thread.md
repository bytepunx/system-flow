---
id: S-1100
type: story
nature: remediation
title: Confirming the orchestrator's allow recommendation on a permission thread refuses the write, since permission_prompt reads the confirmation's first word
status: ready
owner: alex
created: 2026-12-30T12:33:05Z
updated: 2026-12-30T15:12:22Z
transitions:
  - to: ready
    at: 2026-12-30T14:56:15Z
    by: alex
  - to: in-progress
    at: 2026-12-30T14:56:33Z
    by: agent-S-1100
  - to: ready
    at: 2026-12-30T15:05:49Z
    by: alex
blocked:
  - from: 2026-12-30T14:56:37Z
    until: 2026-12-30T15:05:59Z
    reason: awaiting the operator on TH-1778
tags: [cli]
topics: [orchestration]
touches: [design/adrs/README.md, flai/internal/threads/permission.go, flai/internal/threads/permission_test.go, flai/internal/threads/threads.go, flai/internal/ask/ask.go, flai/internal/ask/ask_test.go, flai/internal/mcpserver/permission.go, flai/internal/mcpserver/permission_test.go, docs/users/flai.md, design/system/strategic-agents.md, design/system/flai-cli.md, design/issues/I-0571-confirming-the-orchestrator-s-allow-recommendation-on-a-permission-thread.md, design/issues/summary.md, design/adrs/0420-the-owner-s-confirmation-of-a-recommendation-on-a-permission-thread-is-their.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: log
  seconds: 764
  priced_by: harness
  turns:
    - day: 2026-12-30
      hand_edits: 1
      work: 21
  models:
    - model: claude-opus-5-6
      input: 1787
      output: 42221
      cache_read: 3487714
      cache_write: 462503
      cost: 5.2491
  strategic:
    - kind: planner
      seconds: 222
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 32
          output: 23883
          cache_read: 3333187
          cache_write: 278573
          cost: 3.373
    - kind: orchestrator
      seconds: 182
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 24
          output: 144
          cache_read: 1044400
          cache_write: 147365
          cost: 1.5104
cost_of_delay:
  inputs:
    time_lost_per_cycle: 45m
    by: flai
    at: 2026-12-30T12:33:05Z
  value: 112.5
  by: planner-S-1100
  at: 2026-12-30T13:30:02Z
forecast:
  duration: 1h9m
  delivery: 2026-12-31T01:29:00Z
  basis: "Its own forecast of 1h9m; 10th in the pull order with an in-progress limit of 2, behind S-1054, S-1091, S-1092, S-1101, S-1103, S-1099, S-1102, S-1096, S-0241, S-1014 and S-1098."
  by: flai
  at: 2026-12-30T15:12:22Z
finalized:
  by: alex
  at: 2026-12-30T14:55:50Z
---
# S-1100 Confirming the orchestrator's allow recommendation on a permission thread refuses the write, since permission_prompt reads the confirmation's first word

## Goal

This story remediates [I-0571](../../../design/issues/I-0571-confirming-the-orchestrator-s-allow-recommendation-on-a-permission-thread.md), "Confirming the orchestrator's allow recommendation on a permission thread refuses the write, since permission_prompt reads the confirmation's first word". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0571 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0571 is closed with `flai issue close I-0571 --reason` saying what fixed it

## Tasks
- T-4745 A recommendation on a permission thread begins with allow or refuse, by an ADR, and threads finds the one a confirmation confirms
- T-4746 permission_prompt takes the owner's confirmation of an allow recommendation as their allow
- T-4747 The guides and the design say that confirming a recommendation answers a permission thread
- T-4748 I-0571 is closed with what fixed it

## Notes

Cost of delay inputs set by flai from I-0571. time_lost_per_cycle 45m: 45m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-29T03:06:16Z, 1.4 days before this story; under one cycle counts as one).

### Planning

Solution proposed on TH-1778 and awaiting the operator's word: the owner's confirmation of a recommendation on a permission thread answers it, by the recommendation's first word, and flai refuses a recommendation there that begins with neither `allow` nor `refuse`.

Reading the recommendation's first word is not enough alone. The one confirmed on TH-1687 began "Recommended for alex: reply `allow`". Of the six posted on permission threads that proposed an allow, one began with the word.

Touches. The story declared none.

- Design, from I-0571, ADR-0097, and the code it names: `flai/internal/ask/ask.go` reads the answer, `flai/internal/ask/ask_test.go` holds its tests, and `flai/internal/mcpserver/permission.go` and `permission_test.go` describe and test the tool.
- Co-change with `ask.go` and `threads.go` in `flai touches suggest`: `docs/users/flai.md` and `design/system/flai-cli.md`, whose text on `permission_prompt` changes, and `design/adrs/README.md`, for the ADR.
- Layout: `flai/internal/threads/threads.go`, where a recommendation is written, and the new `flai/internal/threads/permission.go` with its test.
- Design: `design/system/strategic-agents.md`, § Answering threads (S-0220), which says how the orchestrator recommends.
- The issue's file and `design/issues/summary.md`, which closing it changes.
- The ADR's own file has no touch, since its number is known only once `flai adr new` runs. No folder is kept.
- Left out of what co-change lists: `flai/cmd/thread.go`, `flai/internal/mcpserver/server.go`, and `flai/internal/mcpserver/folder.go`, which pass the recommendation on or serve the tool unchanged, and `docs/users/flai-reference.md`, since no command or flag changes.

Topic `orchestration`, since the story changes what the orchestrator may recommend. It waits for no other story.

Forecast 1h9m, flai's figure as it stands. S-0309 and S-0539, which also changed `permission_prompt`, took 19m and 1h2m of agent time, and this one adds an ADR and a rule in a second package.

Cost of delay 112.50 USD a week, the figure `flai cod` gives for the 45m a cycle, unadjusted. It counts one occurrence. The orchestrator has since posted no recommendation on permission threads, to avoid the defect, so a low count does not show it gone.
