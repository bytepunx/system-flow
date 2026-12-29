---
id: S-1075
type: story
nature: improvement
title: A thread asking the operator to waive a criterion can be resolved with no waiver recorded, and the story stays held
status: done
owner: alex
created: 2026-12-28T23:35:30Z
updated: 2026-12-29T20:37:16Z
transitions:
  - to: ready
    at: 2026-12-29T08:09:11Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-29T12:59:55Z
    by: agent-S-1075
  - to: review
    at: 2026-12-29T19:54:26Z
    by: agent-S-1075
  - to: validate
    at: 2026-12-29T20:19:32Z
    by: flai
  - to: done
    at: 2026-12-29T20:37:16Z
    by: alex
blocked:
  - from: 2026-12-29T13:38:23Z
    until: 2026-12-29T17:25:30Z
    reason: awaiting the operator on TH-1710
  - from: 2026-12-29T17:53:48Z
    until: 2026-12-29T19:05:28Z
    reason: awaiting the operator on TH-1718
tags: [cli, dashboard, conventions]
topics: [threads, workflow, review]
touches: [design/adrs/README.md, flai/internal/threads/threads.go, flai/internal/threads/waiverask.go, flai/internal/threads/waiverask_test.go, flai/internal/workitem/front-matter-fields.txt, flai/internal/actions/refusal.go, flai/internal/actions/refusal_test.go, flai/cmd/thread.go, flai/cmd/thread_test.go, docs/users/flai-reference.md, docs/operators/settings.md, flai/internal/mcpserver/server.go, flai/internal/mcpserver/folder.go, flai/internal/mcpserver/server_test.go, flai/internal/hostapi/hostapi.go, flai/internal/hostapi/hostapi_test.go, flai/internal/hostapi/writes_streams.go, flai/internal/hostapi/writes_test.go, flai/cmd/hostapi.go, flaiover/src/lib/components/WaiverAsk.svelte, flaiover/src/lib/components/WaiverAsk.svelte.test.ts, design/components/flaiover/src/lib/components/WaiverAsk.examples.json, flaiover/src/lib/components/Threads.svelte, flaiover/src/lib/components/Threads.svelte.test.ts, flaiover/src/lib/server/repo.ts, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/workitem/rules.go, flai/internal/workitem/rules_test.go, flai/internal/guard/guard_rules.go, flai/cmd/criteria.go, flai/internal/context/context.go, design/conventions/work-management.md, template/root/design/conventions/work-management.md, template/CHANGELOG.md, design/system/flai-cli.md, design/system/workflow.md, design/system/flaiover-dashboard.md, docs/users/flai.md, docs/users/flaiover.md, design/issues/I-0556-a-thread-asking-the-operator-to-waive-a-criterion-can-be-resolved-with-no.md, design/issues/summary.md, flai/cmd/criteria_test.go, flai/internal/guard/guard_test.go, design/adrs/0408-a-thread-names-the-criteria-it-asks-the-operator-to-waive-and-resolving-it.md, flaiover/src/lib/waivers.ts, design/issues/I-0543-flaiover-s-writes-test-of-the-built-flai-fails-at-random-with-the-run-could-not.md, flai/internal/serve/agents_restart_test.go]
after: [S-1056]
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
  seconds: 6939
  priced_by: harness
  turns:
    - day: 2026-12-29
      test_runs: 7
      hand_edits: 1
      work: 166
  subagents:
    - type: verifier
      runs: 2
      calls: 16
      cost: 0.8661
      last: 2026-12-29T19:51:20Z
  models:
    - model: claude-opus-5-6
      input: 10956
      output: 119284
      cache_read: 30885134
      cache_write: 1355957
      cost: 19.4542
    - model: claude-sonnet-5-6
      input: 36
      output: 18973
      cache_read: 1103058
      cache_write: 226385
      cost: 0.8661
  strategic:
    - kind: planner
      seconds: 298
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 44
          output: 34953
          cache_read: 5874456
          cache_write: 371801
          cost: 4.8485
    - kind: orchestrator
      seconds: 429
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 77
          output: 521
          cache_read: 2803772
          cache_write: 562721
          cost: 4.0563
        - model: claude-sonnet-5-6
          input: 40
          output: 211
          cache_read: 1493495
          cache_write: 269346
          cost: 0.9431
cost_of_delay:
  inputs:
    time_lost_per_cycle: 20m
    by: flai
    at: 2026-12-28T23:35:30Z
  value: 50
  by: planner-S-1075
  at: 2026-12-28T23:59:05Z
forecast:
  duration: 1h38m
  delivery: 2026-12-29T13:08:00Z
  basis: "Its own forecast of 1h38m; 1st in the pull order with an in-progress limit of 4, behind S-1014, S-1063, S-1065 and S-1071."
  by: flai
  at: 2026-12-29T10:53:22Z
finalized:
  by: orchestrator
  at: 2026-12-29T00:00:36Z
evidence:
  - criterion: The cause I-0556 describes no longer occurs, with a test that reproduces it where one fits
    commit: 1d40bd11dfdb533f29b578bb62d50d3a420080fc
    files: [flai/internal/threads/waiverask.go, flai/internal/threads/threads.go, flai/cmd/thread.go, flai/internal/mcpserver/server.go, flai/internal/hostapi/writes_streams.go, flaiover/src/lib/components/WaiverAsk.svelte, flaiover/src/lib/components/Threads.svelte]
    test: "TestResolvingAnAskWithNothingWaivedIsRefused in flai/internal/threads/waiverask_test.go replays TH-1646; close-out passed at 1d40bd11d"
    by: agent-S-1075
    at: 2026-12-29T19:54:18Z
  - criterion: "I-0556 is closed with `flai issue close I-0556 --reason` saying what fixed it"
    commit: 1d40bd11dfdb533f29b578bb62d50d3a420080fc
    files: [design/issues/I-0556-a-thread-asking-the-operator-to-waive-a-criterion-can-be-resolved-with-no.md, design/issues/summary.md]
    test: "flai issue close wrote status closed and its reason; flai check --strict in the close-out at 1d40bd11d"
    by: agent-S-1075
    at: 2026-12-29T19:54:20Z
---
# S-1075 A thread asking the operator to waive a criterion can be resolved with no waiver recorded, and the story stays held

## Goal

This story remediates [I-0556](../../../design/issues/I-0556-a-thread-asking-the-operator-to-waive-a-criterion-can-be-resolved-with-no.md), "A thread asking the operator to waive a criterion can be resolved with no waiver recorded, and the story stays held". The issue recommends this solution:

When the operator resolves a thread that asks for a waiver, flai says whether the story's criteria were waived. If the asking agent named criteria on the thread and none of them is waived, flai asks the operator to waive them or answer otherwise, rather than resolving it silently. A cheaper first step: the thread's resolve offers **Waive criteria n, m** as an action, and the story's agent reads waivers from `item_get` once I-0565 is fixed.

## Acceptance criteria
- [x] The cause I-0556 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0556 is closed with `flai issue close I-0556 --reason` saying what fixed it

## Tasks
- T-4604 Record the decision that a thread names the criteria it asks to waive, and a resolve that leaves one unsettled needs a reason
- T-4605 The threads package keeps the criteria a thread asks to waive, says at the resolve what became of each, and refuses a silent one
- T-4606 flai thread new names the criteria it asks to waive, and flai thread resolve refuses a silent resolve with exit 4 and its action
- T-4607 The MCP tool thread_open names the criteria it asks to waive, and thread_get says what became of each
- T-4608 The host API serves what a thread asks to waive with its Waive action, and passes a refused resolve's action to the dashboard
- T-4609 Every place that tells an agent to ask for a waiver tells it to name the criteria with ask_waiver
- T-4610 A thread that asks for a waiver shows each criterion with its Waive button, and its resolve takes a reason when one is left unsettled
- T-4611 The designs and the user guides say how a thread asks for a waiver and what its resolve does, and I-0556 is closed

## Notes

Cost of delay inputs set by flai from I-0556. time_lost_per_cycle 20m: 10m per occurrence × 2 occurrences ÷ 1 cycle of 168h (first reported 2026-12-25T22:47:41Z, 3 days before this story; under one cycle counts as one).

### Planning

Planned by planner-S-1075 on 2026-12-28 against the code on main.

What the code does today:

- A thread that asks for a waiver is plain text. `Thread` in `flai/internal/threads/threads.go` has no field for the criteria, so flai cannot tell that a resolve leaves them unwaived. The ask has to become data before the resolve can check it.
- `threads.Resolve` writes "Resolved." and checks nothing. The dashboard's **resolve** posts no reason, which is how TH-1646 ended.
- Only flai writes actions on a thread (ADR-0402). So the agent gives the criteria's numbers, and flai makes the button from them.
- `item.criteria` already waives by number, and no host action gates it. `TickCriteria` in `flai/internal/actions/refusal.go` is the pattern for the new action.
- An agent is told how to ask for a waiver in six places. Each has to name the new parameter, or threads go on being opened the old way.

The plan does the issue's full solution, which holds its cheaper first step. Threads opened before this story lands ask in text alone, and resolve as they do today.

Touches, where each came from. The story declared none.

| Touches | Source |
|---------|--------|
| `threads.go`, `threads_test.go` | Goal: the thread and its resolve |
| `waiverask.go`, `waiverask_test.go`, `WaiverAsk.svelte`, its test, and its examples file | Layout, new: what a thread asks to waive, in Go and on the page |
| `flai/internal/workitem/front-matter-fields.txt` | Design: `flai-cli.md` says a thread's front matter fields are listed there |
| `flai/internal/actions/refusal.go`, `refusal_test.go` | Goal: the action **Waive criteria n, m** |
| `flai/cmd/thread.go`, `mcpserver/server.go`, `folder.go`, `hostapi/hostapi.go`, `writes_streams.go`, `flai/cmd/hostapi.go`, and their tests | Layout: each way a thread is opened, read, or resolved. Co-changes too, 4% to 16% |
| `docs/users/flai-reference.md`, `docs/operators/settings.md` | Co-change (14% and 6%): both are generated from the commands' help, which gains a flag |
| `Threads.svelte`, `repo.ts`, and their tests | Layout and co-change (12% to 26%): the page the operator resolves on |
| `harness.go`, `workitem/rules.go`, `guard_rules.go`, `criteria.go`, `context.go`, and the tests that pin their words | Layout: the places that tell an agent how to ask |
| `work-management.md`, its template copy, `template/CHANGELOG.md` | Design: the convention tells the agent the same |
| `flai-cli.md`, `workflow.md`, `flaiover-dashboard.md`, `docs/users/flai.md`, `flaiover.md`, `design/adrs/README.md` | Design and co-change (8% to 22%): the documents that state the behaviour |
| I-0556's file, `design/issues/summary.md` | Criterion 2 |

Not taken:

- `flai/internal/digest/answer.go`: it knows a resolve by its first word, which T-4605 keeps.
- `Review.svelte`: a story whose criterion waits for a waiver is not in review yet. S-1066 may put a Resolve there first, and T-4610 says what to do then.
- `design/system/work-hierarchy.md`: it describes work items, and a thread is none.
- The other paths `flai touches suggest` lists, such as `StoryAgent.svelte`, `board/+page.svelte`, and `itemedit.go`: nothing they do changes.

No folder touch. The new ADR's file has no name yet: `flai adr new --commit` adds it to the touches.

`after`: S-1056. I-0556's own file is on that story's branch alone, and T-4611 reads and closes it. Not named:

- S-1074 shows waivers in `item_get`. The resolving entry says the same for this thread, so this story does not need it.
- S-1070 changes what a waiver passes, and S-1061, S-1064, and S-1066 change some of the same files. This story reads no output of theirs.

Figures:

- Forecast 1h38m, `flai forecast`'s own figure once the touches were written: size 48 (2 criteria, 46 touches). It stands unadjusted. S-0969, which built the waiver across the same layers, took 1h32m of agent work, and S-1062, on the resolve of threads, took 2h30m. Delivery is flai's.
- Cost of delay 50 USD a week, as `flai cod` works it out from 20m of time lost per cycle at `planning.hour_rate` 150. It stands unadjusted.
- 2026-12-29T20:19:32Z: moved to validate: approved by alex at 2026-12-29T19:56:21Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
