---
id: S-1164
type: story
nature: remediation
title: permission_prompt takes the dashboard's own Resolved. entry as the owner's refusal, though the owner replies allow after it, since the first entry after the ask is the answer
status: backlog
owner: alex
created: 2027-01-02T08:59:23Z
updated: 2027-01-02T12:28:32Z
transitions: []
tags: [cli]
touches: [design/adrs/README.md, flai/internal/ask/ask.go, flai/internal/ask/ask_test.go, flai/internal/threads/permission.go, flai/internal/threads/permission_test.go, flai/internal/mcpserver/permission.go, flai/internal/mcpserver/permission_test.go, docs/users/flai.md, design/system/flai-cli.md, design/system/agent-adapters.md, design/issues/I-0597-permission-prompt-takes-the-dashboard-s-own-resolved-entry-as-the-owner-s.md, design/issues/summary.md]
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
      seconds: 353
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 80
          output: 25266
          cache_read: 11195470
          cache_write: 312794
          cost: 5.2471
    - kind: orchestrator
      seconds: 128
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 20
          output: 125
          cache_read: 940790
          cache_write: 171890
          cost: 1.4005
    - kind: delegate
      seconds: 31
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 10
          output: 51
          cache_read: 337100
          cache_write: 146112
          cost: 0.6425
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2027-01-02T08:59:23Z
  value: 25
  by: planner-S-1164
  at: 2027-01-02T11:50:59Z
forecast:
  duration: 35m
  delivery: 2027-01-04T11:32:00Z
  basis: "Its own forecast of 35m; 40th in the pull order with an in-progress limit of 2, behind S-1148, S-1167, S-1159, S-1166, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127, S-1128, S-1129, S-1151, S-1154, S-1155, S-1157, S-1158, S-1161, S-1162 and S-1163."
  by: flai
  at: 2027-01-02T12:28:32Z
finalized:
  by: orchestrator
  at: 2027-01-02T11:54:23Z
---
# S-1164 permission_prompt takes the dashboard's own Resolved. entry as the owner's refusal, though the owner replies allow after it, since the first entry after the ask is the answer

## Goal

This story remediates [I-0597](../../../design/issues/I-0597-permission-prompt-takes-the-dashboard-s-own-resolved-entry-as-the-owner-s.md), "permission_prompt takes the dashboard's own Resolved. entry as the owner's refusal, though the owner replies allow after it, since the first entry after the ask is the answer". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0597 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0597 is closed with `flai issue close I-0597 --reason` saying what fixed it

## Tasks
- T-5032 An ADR says what an owner's resolve of a permission thread answers: nothing without a reason, and what the reason says with one
- T-5033 permission_prompt passes over an owner's resolve with no reason and takes the allow that follows it
- T-5034 The flai guide and the design say what resolving a permission thread answers
- T-5035 I-0597 is closed with what fixed it

## Notes

Cost of delay inputs set by flai from I-0597. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T09:39:02Z, 3 days before this story; under one cycle counts as one).

### Planning

Solution, decided on TH-1897 at 2027-01-02T11:53:13Z, where the delegate confirmed the orchestrator's recommendation. An owner's resolve with no reason is no answer to a held write, since flai wrote its words and the owner did not. The owner's first entry after it that does answer is the answer, so the `allow` on TH-1765 would have let the write through. A resolve with a reason is read by the reason, as a reply is. While the write is held, the agent asks once more on the same thread after a resolve with no reason, as it does after a confirmation that is no answer (ADR-0420 § 8).

It is the first of the two remedies I-0597 names. The second, taking the owner's newest entry, would also change which answer wins between an owner and the delegate (ADR-0433 § 5), so it is left out. ADR-0420 § Consequences says that what a bare resolve means needs a decision of its own, which T-5032 writes.

Touches. The story declared none. No folder is kept.

- Design, from I-0597, ADR-0420, and the code it names: `flai/internal/ask/ask.go`, which reads the answer, with `ask_test.go`; `flai/internal/threads/permission.go`, which holds the rules of a permission thread, with its test.
- Co-change with `ask.go` in `flai touches suggest`: `flai/internal/mcpserver/permission.go` and its test, for the tool's description; `docs/users/flai.md` and `design/system/flai-cli.md`, whose text says what answers a write.
- Design: `design/system/agent-adapters.md`, which holds the contract of the hold-and-ask, and `design/adrs/README.md`, for the ADR. The ADR's own file has no name yet, and `task_done` adds it.
- The issue's file and `design/issues/summary.md`, which closing it changes.
- Left out of what co-change lists: `flai/internal/threads/threads.go`, where a resolve is written, since what it writes stays; `flai/internal/serve/agents_restart_test.go`, since what starts an agent again does not change; `flai/cmd/ledger.go` and its test, which came with S-1140; `docs/users/flai-reference.md`, since no command's help changes; and `design/system/strategic-agents.md`, which says how the orchestrator recommends. The dashboard's Resolve button stays as it is.

It waits for no other story.

Forecast 35m, flai's figure from the twelve touches, unadjusted. S-1100, which changed the same function for a confirmation with an ADR, tests, and the same guides, took 29m of agent time.

Cost of delay 25.00 USD a week, the figure `flai cod` gives for the 10m a cycle flai set from the issue, unadjusted. It counts one occurrence. D-0843 tells agents how to work round the defect, so a low count does not show it gone.
