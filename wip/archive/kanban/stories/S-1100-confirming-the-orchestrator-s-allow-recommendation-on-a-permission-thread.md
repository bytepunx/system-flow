---
id: S-1100
type: story
nature: remediation
title: Confirming the orchestrator's allow recommendation on a permission thread refuses the write, since permission_prompt reads the confirmation's first word
status: done
owner: alex
created: 2026-12-30T12:33:05Z
updated: 2026-12-31T07:13:46Z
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
  - to: in-progress
    at: 2026-12-31T06:35:46Z
    by: agent-S-1100
  - to: review
    at: 2026-12-31T06:51:47Z
    by: agent-S-1100
  - to: validate
    at: 2026-12-31T07:04:33Z
    by: flai
  - to: done
    at: 2026-12-31T07:13:46Z
    by: alex
blocked:
  - from: 2026-12-30T14:56:37Z
    until: 2026-12-30T15:05:59Z
    reason: awaiting the operator on TH-1778
tags: [cli]
topics: [orchestration]
touches: [design/adrs/README.md, flai/internal/threads/permission.go, flai/internal/threads/permission_test.go, flai/internal/threads/threads.go, flai/internal/ask/ask.go, flai/internal/ask/ask_test.go, flai/internal/mcpserver/permission.go, flai/internal/mcpserver/permission_test.go, docs/users/flai.md, design/system/strategic-agents.md, design/system/flai-cli.md, design/issues/I-0571-confirming-the-orchestrator-s-allow-recommendation-on-a-permission-thread.md, design/issues/summary.md, design/adrs/0420-the-owner-s-confirmation-of-a-recommendation-on-a-permission-thread-is-their.md, design/system/agent-adapters.md, docs/users/flai-reference.md, flai/cmd/thread.go, flai/internal/mcpserver/server.go, design/issues/I-0616-a-thread-entry-whose-text-holds-a-line-like-an-entry-heading-is-read-back-as.md, design/issues/I-0617-confirming-a-recommendation-on-a-thread-confirms-the-newest-one-at-that-moment.md]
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
  seconds: 1736
  priced_by: harness
  turns:
    - day: 2026-12-30
      hand_edits: 1
      work: 21
    - day: 2026-12-31
      hand_edits: 1
      work: 21
  subagents:
    - type: verifier
      runs: 2
      calls: 20
      cost: 1.0075
      last: 2026-12-31T06:47:04Z
  models:
    - model: claude-opus-5-6
      input: 1833
      output: 61786
      cache_read: 7821497
      cache_write: 688061
      cost: 8.3118
    - model: claude-sonnet-5-6
      input: 48
      output: 26019
      cache_read: 1708813
      cache_write: 230533
      cost: 1.0075
  strategic:
    - kind: planner
      seconds: 497
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 84
          output: 48456
          cache_read: 7243357
          cache_write: 575597
          cost: 7.0229
    - kind: orchestrator
      seconds: 334
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 56
          output: 342
          cache_read: 2595881
          cache_write: 367330
          cost: 3.7633
cost_of_delay:
  inputs:
    time_lost_per_cycle: 45m
    by: flai
    at: 2026-12-30T12:33:05Z
  value: 112.5
  by: planner-S-1100
  at: 2026-12-30T13:30:02Z
forecast:
  duration: 1h4m
  delivery: 2026-12-31T07:54:00Z
  basis: "Its own forecast of 1h4m; 1st in the pull order with an in-progress limit of 1, behind S-1106."
  by: flai
  at: 2026-12-31T06:14:42Z
finalized:
  by: alex
  at: 2026-12-30T14:55:50Z
evidence:
  - criterion: The cause I-0571 describes no longer occurs, with a test that reproduces it where one fits
    commit: 4b6de128c163975c260d05e5dc6eac2963655d14
    files: [flai/internal/ask/ask.go, flai/internal/ask/ask_test.go, flai/internal/threads/permission.go, flai/internal/threads/permission_test.go, flai/internal/threads/threads.go]
    test: "TestTheOwnersConfirmationAnswersAsTheRecommendationBegins reproduces TH-1687, held and made again; close-out S-1100-20261231T064659Z passed"
    by: agent-S-1100
    at: 2026-12-31T06:51:38Z
  - criterion: "I-0571 is closed with `flai issue close I-0571 --reason` saying what fixed it"
    commit: 4b6de128c163975c260d05e5dc6eac2963655d14
    files: [design/issues/I-0571-confirming-the-orchestrator-s-allow-recommendation-on-a-permission-thread.md, design/issues/summary.md]
    test: I-0571 is closed with its reason, and flai check passed in close-out S-1100-20261231T064659Z
    by: agent-S-1100
    at: 2026-12-31T06:51:39Z
---
# S-1100 Confirming the orchestrator's allow recommendation on a permission thread refuses the write, since permission_prompt reads the confirmation's first word

## Goal

This story remediates [I-0571](../../../design/issues/I-0571-confirming-the-orchestrator-s-allow-recommendation-on-a-permission-thread.md), "Confirming the orchestrator's allow recommendation on a permission thread refuses the write, since permission_prompt reads the confirmation's first word". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0571 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0571 is closed with `flai issue close I-0571 --reason` saying what fixed it

## Tasks
- T-4745 A recommendation on a permission thread begins with allow or refuse, by an ADR, and threads finds the one a confirmation confirms
- T-4746 permission_prompt takes the owner's confirmation of an allow recommendation as their allow
- T-4747 The guides and the design say that confirming a recommendation answers a permission thread
- T-4748 I-0571 is closed with what fixed it

## Notes

Cost of delay inputs set by flai from I-0571. time_lost_per_cycle 45m: 45m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-29T03:06:16Z, 1.4 days before this story; under one cycle counts as one).

### Planning

Solution, confirmed by alex on TH-1778 at 2026-12-31T04:39:02Z: the owner's confirmation of a recommendation on a permission thread answers it, by the recommendation's first word, and flai refuses a recommendation there that begins with neither `allow` nor `refuse`. The confirmation takes in the orchestrator's two points, which T-4746 and T-4748 hold: a confirmation that is no answer sets the thread back to `open`, and the reason that closes I-0571 names D-0828. I-0597, a bare `Resolved.` read as a refusal, stays out of this story.

Reading the recommendation's first word is not enough alone. The one confirmed on TH-1687 began "Recommended for alex: reply `allow`". Of the six posted on permission threads that proposed an allow, one began with the word.

Where it stands. T-4745 is done, and T-4746's code and tests are committed on `story/S-1100`; its Notes say how to close it. What the confirmation leaves to do is accept ADR-0420, now in T-4747, then the guides and I-0571.

Touches. The story declared none when it was first planned. All it has now are kept.

- Design, from I-0571, ADR-0097, and the code it names: `flai/internal/ask/ask.go` reads the answer, `flai/internal/ask/ask_test.go` holds its tests, and `flai/internal/mcpserver/permission.go` and `permission_test.go` describe and test the tool.
- Co-change with `ask.go` and `threads.go` in `flai touches suggest`: `docs/users/flai.md` and `design/system/flai-cli.md`, whose text on `permission_prompt` changes, and `design/adrs/README.md`, for the ADR.
- Layout: `flai/internal/threads/threads.go`, where a recommendation is written, and `flai/internal/threads/permission.go` with its test.
- Design: `design/system/strategic-agents.md`, § Answering threads (S-0220), which says how the orchestrator recommends.
- The issue's file and `design/issues/summary.md`, which closing it changes.
- ADR-0420's file, declared when T-4745 was closed. T-4747 changes it and the index again to accept it. No folder is kept.
- Left out of what co-change lists: `flai/cmd/thread.go`, `flai/internal/mcpserver/server.go`, and `flai/internal/mcpserver/folder.go`, which pass the recommendation on or serve the tool unchanged; `docs/users/flai-reference.md`, since no command or flag changes; and `docs/operators/index.md`, which does not say how a permission thread is answered.

Topic `orchestration`, since the story changes what the orchestrator may recommend. It waits for no other story.

Forecast 1h4m, flai's figure as it stands, for the whole story. It was 1h9m at the first plan. S-0309 and S-0539, which also changed `permission_prompt`, took 19m and 1h2m of agent time, and this one adds an ADR and a rule in a second package. About 12m of it is spent, from the story's start to the commit of T-4746's code. The confirmation adds no code, so it does not raise the figure.

Cost of delay 112.50 USD a week, the figure `flai cod` gives for the 45m a cycle, unadjusted. It counts one occurrence. The orchestrator has since posted no recommendation on permission threads, to avoid the defect, so a low count does not show it gone.
- 2026-12-31T07:04:33Z: moved to validate: approved by alex at 2026-12-31T06:55:32Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
