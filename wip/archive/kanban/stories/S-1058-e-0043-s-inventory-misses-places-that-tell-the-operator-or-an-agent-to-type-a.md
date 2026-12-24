---
id: S-1058
type: story
nature: remediation
title: E-0043's inventory misses places that tell the operator or an agent to type a command
status: done
parent: E-0043
owner: alex
created: 2026-12-24T04:21:23Z
updated: 2026-12-24T16:28:22Z
transitions:
  - to: ready
    at: 2026-12-24T04:26:26Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-24T06:22:50Z
    by: agent-S-1058
  - to: review
    at: 2026-12-24T16:25:45Z
    by: agent-S-1058
  - to: validate
    at: 2026-12-24T16:27:39Z
    by: flai
  - to: done
    at: 2026-12-24T16:28:22Z
    by: alex
blocked:
  - from: 2026-12-24T06:35:20Z
    until: 2026-12-24T07:11:40Z
    reason: awaiting the operator on TH-1620
  - from: 2026-12-24T07:12:26Z
    until: 2026-12-24T16:22:45Z
    reason: awaiting the operator on TH-1620
tags: [dashboard, cli, docs]
topics: [dashboard, cli]
touches: [design/system/flaiover-dashboard.md, docs/operators/index.md, design/issues/I-0524-e-0043-s-inventory-misses-places-that-tell-the-operator-or-an-agent-to-type-a.md, design/issues/summary.md, design/issues/I-0532-a-container-flai-serve-could-not-stop-is-stopped-only-in-a-shell-with-docker.md, design/issues/I-0533-the-adr-index-and-the-issues-summary-are-written-again-only-in-a-shell-with.md, design/issues/I-0534-a-role-s-harness-definition-is-written-again-only-in-a-shell-with-flai-role.md, design/issues/I-0535-the-dashboard-s-diff-view-cuts-patches-for-size-and-sends-the-operator-to-git.md]
after: [S-1030]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 975
  priced_by: harness
  turns:
    - day: 2026-12-24
      ceremony: 2
      work: 61
  subagents:
    - type: explorer
      runs: 4
      calls: 69
      cost: 0.8322
      last: 2026-12-24T06:24:35Z
  models:
    - model: claude-haiku-5-5
      input: 146
      output: 160735
      cache_read: 7003411
      cache_write: 661820
      cost: 0.8322
    - model: claude-opus-5-5
      input: 142
      output: 64319
      cache_read: 12759390
      cache_write: 471480
      cost: 7.6107
  strategic:
    - kind: planner
      seconds: 277
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 68
          output: 22992
          cache_read: 6763888
          cache_write: 276704
          cost: 4.0265
    - kind: orchestrator
      seconds: 223
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 80
          output: 631
          cache_read: 2633497
          cache_write: 319833
          cost: 1.1189
cost_of_delay:
  inputs:
    time_lost_per_cycle: 30m
    by: flai
    at: 2026-12-24T04:21:23Z
  value: 75
  by: planner-S-1058
  at: 2026-12-24T04:25:38Z
forecast:
  duration: 1h
  delivery: 2026-12-24T07:43:00Z
  basis: "Its own forecast of 1h; 1st in the pull order with an in-progress limit of 2, behind S-1014."
  by: flai
  at: 2026-12-24T06:22:46Z
finalized:
  by: orchestrator
  at: 2026-12-24T04:25:50Z
---
# S-1058 E-0043's inventory misses places that tell the operator or an agent to type a command

## Goal

This story remediates [I-0524](../../../design/issues/I-0524-e-0043-s-inventory-misses-places-that-tell-the-operator-or-an-agent-to-type-a.md), "E-0043's inventory misses places that tell the operator or an agent to type a command". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0524 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0524 is closed with `flai issue close I-0524 --reason` saying what fixed it

## Tasks
- T-4501 Sweep flai/ for text that tells a reader to type a command, and add each miss to the inventory's tables A, B, and D
- T-4502 Sweep flaiover/src for text that tells a reader to type a command, and add each miss to the inventory's tables C and D
- T-4503 Settle a Place for each new inventory row, and for A19 and B76, with the operator on a thread, and write it in the table
- T-4504 Add each new row kept in a shell or left a gap to the operators guide's shell list, and record an issue for each step no Place fits
- T-4505 Close I-0524 with flai issue close, naming the rows added and where they were settled

## Notes

Cost of delay inputs set by flai from I-0524. time_lost_per_cycle 30m: 30m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-24T04:21:12Z, 0 days before this story; under one cycle counts as one).

### Planning

The solution proposed, from I-0524's instances and its recommendation: finish the sweep S-1030 began, and complete the inventory in `design/system/flaiover-dashboard.md` § Actions a message carries (E-0043). Every non-test file of `flai/` and `flaiover/src` is searched for text that tells a reader to type a command. Each miss gets a row in table A, B, or C, with its file, line, function, text, audience, and existing method. Each place checked that tells no one to type a command goes in table D. Each new row, and A19 and B76, get a Place, settled with the operator on one thread on this story, by the groups TH-1582 used ([D-0786](../../../design/digest/D-0786-where-each-step-of-e-0043-s-inventory-lands-a-button-through-which-story-or-the.md)). A row kept in a shell, or left a gap, gets a row in the operators guide's shell list. A step no Place fits gets an issue.

The first criterion's test does not fit here. The story changes a design table and a guide, not code. The guard against a command written with no action and no shell-list row is S-1047's test.

`after`: S-1030. This story reads what S-1030 writes on its branch: the inventory table, rows A1–A32, B1–B100, and C1–C59, with its Place column; ADR-0402, whose follow vocabulary gives each row's existing method; the shell list in `docs/operators/index.md`; and I-0524's file, which it closes.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `design/system/flaiover-dashboard.md` | Design: the inventory table S-1030 writes, which I-0524 asks to complete |
| `docs/operators/index.md` | Design: ADR-0385 § 5 and the guide's shell list, for each new row kept in a shell or left a gap |
| `design/issues/I-0524-…md` | Criterion 2: `flai issue close` writes it |
| `design/issues/summary.md` | Co-change, 7%: `flai issue close` and `flai issue new` regenerate it |

Not taken: `docs/users/flaiover.md` (52%), `docs/users/flai.md` (48%), and `design/system/flai-cli.md` (48%). The story changes no behaviour, and S-1060 owns the `flai-cli.md` wording. No folder touch: an issue the settlement files lands under `design/issues/`, which flai's built-in shared set covers (ADR-0334), and `flai task done` widens the touches to its file.

S-1059 rewords the guide's "Gap until S-nnnn" rows. This story adds rows of its own to the same table and rewrites none of those.

Figures:

- Forecast 1h, raised from `flai forecast`'s 19m. That rate is the median of 32 small remediation stories, and the size counts two criteria and four touches. The sweep is not small: I-0524 names `flai/cmd`, `serve`, `hostapi`, `mergequeue`, `kluster`, `mcpserver`, and nine more packages it did not reach, and about 30 files its partial sweep found. A grep finds a command named in strings in about 50 non-test files of `flai/cmd`, 26 of `serve`, and 14 of `mcpserver`, most of them help text for table D. S-1030 took 30m of agent time for 191 rows and an ADR. Delivery moved by the same 41m.
- Cost of delay 75 USD a week, as `flai cod` gives from flai's input: 30m lost per 168h cycle at 150 USD an hour. No reason to adjust it.
- 2026-12-24T16:27:39Z: moved to validate: approved by alex at 2026-12-24T16:27:01Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
