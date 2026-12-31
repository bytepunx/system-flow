---
id: S-1092
type: story
nature: improvement
title: Every host API story appends to the same last lines of writeTables, REQUIRED_METHODS, METHOD_RELEASES, and Examples, so each acceptance sends the next one back from validate on a rebase conflict
status: done
owner: alex
created: 2026-12-30T12:32:55Z
updated: 2026-12-31T04:38:22Z
transitions:
  - to: ready
    at: 2026-12-30T13:13:33Z
    by: alex
  - to: in-progress
    at: 2026-12-30T15:47:29Z
    by: agent-S-1092
  - to: review
    at: 2026-12-31T04:30:04Z
    by: agent-S-1092
  - to: validate
    at: 2026-12-31T04:31:58Z
    by: flai
  - to: done
    at: 2026-12-31T04:38:22Z
    by: alex
blocked:
  - from: 2026-12-30T15:47:32Z
    until: 2026-12-31T04:25:57Z
    reason: awaiting the operator on TH-1770
tags: [cli, dashboard]
topics: [code, workflow]
touches: [design/adrs/README.md, flai/internal/hostapi/action_spec.go, flai/internal/hostapi/action_spec_test.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/writes_spec.go, flai/internal/hostapi/components.go, flai/internal/hostapi/kluster.go, flai/internal/hostapi/images.go, flai/internal/hostapi/logs.go, flai/internal/hostapi/formulas.go, flai/internal/hostapi/budget.go, flai/internal/hostapi/assistant.go, flai/internal/hostapi/upgrade.go, flai/internal/hostapi/checks_state.go, flai/internal/hostapi/usage.go, flai/internal/hostapi/forge_push.go, flai/internal/hostapi/design.go, flai/internal/actions/action.go, flai/internal/actions/action_test.go, flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/agent.test.ts, flaiover/src/lib/server/upgrade.ts, flaiover/src/lib/server/upgrade.test.ts, flaiover/src/lib/flaineed.ts, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/writes_test.go, flai/internal/hostapi/formulas_test.go, flai/internal/hostapi/upgrade_test.go, flai/internal/hostapi/checks_state_test.go, flai/internal/hostapi/usage_test.go, flai/internal/hostapi/design_test.go, flai/internal/hostapi/additions_test.go, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/conventions/code-quality.md, design/issues/I-0551-every-host-api-story-appends-to-the-same-last-lines-of-writetables-required.md, design/issues/summary.md, design/adrs/0422-a-list-that-several-stories-add-to-is-kept-so-that-each-addition-is-a-unit-of.md]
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
  seconds: 6383
  priced_by: harness
  turns:
    - day: 2026-12-30
      test_runs: 2
      work: 59
    - day: 2026-12-31
      work: 14
  subagents:
    - type: general-purpose
      runs: 2
      calls: 20
      cost: 1.4242
      last: 2026-12-30T15:52:43Z
    - type: verifier
      runs: 6
      calls: 47
      cost: 2.3014
      last: 2026-12-31T04:29:06Z
  models:
    - model: claude-opus-5-6
      input: 13379
      output: 152110
      cache_read: 18501593
      cache_write: 1446369
      cost: 17.4043
    - model: claude-sonnet-5-6
      input: 106
      output: 56344
      cache_read: 3949926
      cache_write: 537111
      cost: 2.3014
  strategic:
    - kind: planner
      seconds: 408
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 44
          output: 47989
          cache_read: 5425771
          cache_write: 317617
          cost: 4.586
    - kind: orchestrator
      seconds: 189
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 49
          output: 313
          cache_read: 1742025
          cache_write: 384096
          cost: 2.6936
cost_of_delay:
  inputs:
    time_lost_per_cycle: 3h50m
    by: flai
    at: 2026-12-30T12:32:55Z
  value: 287.5
  by: planner-S-1092
  at: 2026-12-30T12:46:17Z
forecast:
  duration: 2h
  delivery: 2026-12-30T18:13:00Z
  basis: "Its own forecast of 2h; 1st in the pull order with an in-progress limit of 2, behind S-1054 and S-1091."
  by: flai
  at: 2026-12-30T15:45:41Z
finalized:
  by: alex
  at: 2026-12-30T13:13:29Z
evidence:
  - criterion: The cause I-0551 describes no longer occurs, with a test that reproduces it where one fits
    commit: 098231a436510f80be2efa99b21474d4ae4773a0
    files: [flai/internal/hostapi/additions_test.go, flai/internal/hostapi/action_spec.go, flai/internal/hostapi/writes_test.go, flai/internal/hostapi/contract_test.go, flai/internal/actions/action.go, flai/internal/actions/action_test.go, flaiover/src/lib/server/agent.ts, design/system/flai-cli.md, design/conventions/code-quality.md, design/adrs/0422-a-list-that-several-stories-add-to-is-kept-so-that-each-addition-is-a-unit-of.md]
    test: "TestTwoStoriesThatEachAddAHostAPIMethodRebaseWithNothingToSettle, with TestTheListsInTheirOldShapeStopTheRebase as its control; flai test --suite integration-changed passed in 17m36s at 3d0ebad68, and only the convention and ADR-0422 changed after it"
    by: agent-S-1092
    at: 2026-12-31T04:29:56Z
  - criterion: "I-0551 is closed with `flai issue close I-0551 --reason` saying what fixed it"
    commit: 098231a436510f80be2efa99b21474d4ae4773a0
    files: [design/issues/I-0551-every-host-api-story-appends-to-the-same-last-lines-of-writetables-required.md, design/issues/summary.md]
    test: "I-0551 has status closed with the reason; flai check --strict passed in the close-out S-1092-20261231T042902Z"
    by: agent-S-1092
    at: 2026-12-31T04:29:56Z
---
# S-1092 Every host API story appends to the same last lines of writeTables, REQUIRED_METHODS, METHOD_RELEASES, and Examples, so each acceptance sends the next one back from validate on a rebase conflict

## Goal

This story remediates [I-0551](../../../design/issues/I-0551-every-host-api-story-appends-to-the-same-last-lines-of-writetables-required.md), "Every host API story appends to the same last lines of writeTables, REQUIRED_METHODS, METHOD_RELEASES, and Examples, so each acceptance sends the next one back from validate on a rebase conflict", which the analysis in [2026-12-30-all.md](../../../design/analysis/2026-12-30-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0551 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0551 is closed with `flai issue close I-0551 --reason` saying what fixed it

## Tasks
- T-4705 An ADR decides how a list that several stories add to is kept, so that two additions do not meet on one line
- T-4706 Each table of host API writes registers itself in its own file, so that a new table changes no shared line
- T-4707 Each action constructor gives its own example and its own test case, so that Examples and its tests are no shared lists
- T-4708 The flai CLI design gives each host API method or family a list item of its own, in place of one table row for all of them
- T-4709 The dashboard keeps the methods it asks for and the release that brings each in one table sorted by method
- T-4710 The write tests' rows for a table live in that table's own test file, and the actions' expected host actions are a declaration each
- T-4711 A test replays two stories that each add a host API method, and the second rebases onto the first with nothing left to settle
- T-4712 The design and the code conventions say where a host API story adds each thing, and I-0551 is closed

## Notes

The analyzer found I-0551: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0551. time_lost_per_cycle 3h50m carried over from I-0551's Impact section. Its Impact time_lost_per_cycle was taken rather than the 4h derived from its cost and count.

### Planning

Planned by planner-S-1092 on 2026-12-30, against main at `332553f00`.

The cause, read in the code. A story that adds a host API method adds to several lists that every such story shares, and most of them grow at the end:

- `writeTables` in `action_spec.go`: 14 calls on four lines.
- `METHOD_RELEASES` in `agent.ts`: in release order, so an addition always goes last. `releaseBringing` rests on that order.
- `Examples`, the constructors above it, and two lists in `action_test.go`.
- `good`, `refused`, and `coveredSpecs` in `writes_test.go`, and `needs` in `contract_test.go`.
- The one-line row of `flai hostapi` in `flai-cli.md`, which is 31 KB.

The proposed solution, which T-4705 records in an ADR:

1. In Go, each addition is a top-level declaration of its own, in the file it is about. ADR-0326's merge settles two such declarations added to one file.
2. In the dashboard, the methods and their releases are one table sorted by method.
3. In `flai-cli.md`, each method or family has a list item.

The issue's own ways out are not enough alone. Two additions after one last line still conflict when each is on its own line with a trailing comma. A short sorted list still puts `design.init` and `forge.push`, the pair of TH-1649, between the same two neighbours. This was reasoned from the lists and not measured, since a planner may not run a merge. T-4711 measures it.

Two stories that add neighbouring methods to the dashboard's table can still conflict. The merger or the story's agent settles that (ADR-0400, ADR-0401).

Touches, where each came from. The story declared none.

| Touches | Source |
|---------|--------|
| `action_spec.go`, `action.go`, `action_test.go`, `agent.ts`, `writes_test.go` | Goal, the issue's instances, and the send-back threads. |
| `writes_methods.go`, `writes_spec.go`, and the 12 other files that define a table | Layout: each registers its own table. |
| `action_spec_test.go`, `additions_test.go` | Layout: new files for the registration's tests and the replay. |
| `contract_test.go` | Goal and co-change, 5%: it reads the dashboard's list and holds `needs`. |
| The five test files `formulas_test.go`, `upgrade_test.go`, `checks_state_test.go`, `usage_test.go`, `design_test.go` | Layout: `coveredSpecs` names their tables. |
| `agent.test.ts`, `upgrade.ts`, `upgrade.test.ts`, `flaineed.ts` | References: they name `METHOD_RELEASES` or `releaseBringing`. `agent.test.ts` also co-changed, 14%. |
| `flai-cli.md`, `flaiover-dashboard.md` | Design and references: they describe the lists. Co-change 15% and 10%. |
| `code-quality.md` | Design: where a project's rule on shared lists belongs, below the marker. |
| `design/adrs/README.md` | Goal: the solution is a decision. The ADR's own file has no name yet; `task_done` adds it. |
| I-0551's file and `design/issues/summary.md` | Criterion 2. |

Left out, with why:

- `dashboard-host-channel.md`, `design-system-tool.md`, `release-signing.md`, `project-events.test.ts`, and `projects.test.ts` name `REQUIRED_METHODS`, which stays exported.
- `guardreads_test.go`, whose `hostAPIWrites` is sorted and in none of the threads.
- `refusal.go` and `refusal_test.go`: `RefusalExamples` is put together per file already, and `Examples` keeps its signature.
- `writes.go` (41%) and `serve_actions.go` (16%) in co-change: they change with a method's behaviour, not with the lists.
- `docs/operators/index.md`, in TH-1652: its rows changed in place as E-0043 removed shell steps. It is no list that a method is added to.

No folder touch.

Tasks and layers:

1. T-4705.
2. T-4706, T-4707, T-4708, and T-4709, which share no file.
3. T-4710.
4. T-4711.
5. T-4712.

No `after`: the story reads nothing another open story writes. S-1091 also touches `writes_test.go` and `flai-cli.md`; a trial merge judges that.

Figures:

- Forecast 2h, raised from flai's 1h24m. Ten host API stories between S-1031 and S-1046, all but S-1032 and S-1034 to S-1038, have a median of 2h04m of agent work. This story touches the same files, in five layers. Their times include rework laps, so it is not raised further.
- Delivery 2026-12-31T00:02Z: flai's 23:26Z for 1h24m, moved by the 36 minutes added. flai moves it with the pull order.
- Cost of delay 287.50 USD a week, half of `flai cod`'s 575. flai takes 3h50m lost every week. That is the rework of three stories over the two weeks the analysis covers, so 1h55m a week, at 150 USD an hour. It may still be high: E-0043, whose stories made these conflicts, is done, and no commit has changed `action_spec.go` or `agent.ts` since S-1046. The input, `time_lost_per_cycle` 3h50m, is unchanged.
- 2026-12-31T04:31:58Z: moved to validate: approved by alex at 2026-12-31T04:31:07Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
