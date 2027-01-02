---
id: S-1165
type: story
nature: remediation
title: flai serve starts the merger for a story's rebase merge without checking that the project's merger role file covers it, so a project at template 1.1.90 gets a merger run that settles nothing
status: backlog
owner: alex
created: 2027-01-02T08:59:25Z
updated: 2027-01-02T12:28:32Z
transitions: []
tags: [cli]
touches: [design/adrs/README.md, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/guard/roles.go, flai/internal/serve/merger.go, flai/internal/serve/merger_test.go, flai/internal/serve/mergestall.go, flai/internal/serve/mergestall_test.go, flai/internal/serve/agent_events.go, flai/internal/serve/agent_events_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, flai/internal/check/check_roles.go, flai/internal/check/roles_test.go, flai/cmd/check.go, docs/users/flai-reference.md, design/workflows/roles/merger.md, flai/internal/metrics/testdata/good/design/workflows/roles/merger.md, design/system/strategic-agents.md, design/system/flai-cli.md, design/system/agent-narrative.md, docs/users/flai.md, docs/operators/index.md, design/issues/I-0607-flai-serve-starts-the-merger-for-a-story-s-rebase-merge-without-checking-that.md, design/issues/summary.md]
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
      seconds: 208
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 36
          output: 24549
          cache_read: 4404318
          cache_write: 319082
          cost: 3.9246
    - kind: orchestrator
      seconds: 98
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 24
          output: 182
          cache_read: 1155004
          cache_write: 159185
          cost: 1.6553
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2027-01-02T08:59:25Z
  value: 25
  by: planner-S-1165
  at: 2027-01-02T11:57:07Z
forecast:
  duration: 1h8m
  delivery: 2027-01-04T12:55:00Z
  basis: "Its own forecast of 1h8m; 41st in the pull order with an in-progress limit of 2, behind S-1148, S-1167, S-1159, S-1166, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127, S-1128, S-1129, S-1151, S-1154, S-1155, S-1157, S-1158, S-1161, S-1162, S-1163 and S-1164."
  by: flai
  at: 2027-01-02T12:28:32Z
finalized:
  by: orchestrator
  at: 2027-01-02T11:58:51Z
---
# S-1165 flai serve starts the merger for a story's rebase merge without checking that the project's merger role file covers it, so a project at template 1.1.90 gets a merger run that settles nothing

## Goal

This story remediates [I-0607](../../../design/issues/I-0607-flai-serve-starts-the-merger-for-a-story-s-rebase-merge-without-checking-that.md), "flai serve starts the merger for a story's rebase merge without checking that the project's merger role file covers it, so a project at template 1.1.90 gets a merger run that settles nothing". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0607 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0607 is closed with `flai issue close I-0607 --reason` saying what fixed it

## Tasks
- T-5036 An ADR says the merger takes a story's rebase merge only while its role file covers one
- T-5037 The merger cannot run on a story's rebase merge while the project's merger role file does not cover one
- T-5038 The story's agent is told when a merger run on its rebase merge ends, and which blocks it left
- T-5039 The design and the guides say that an older merger role file leaves a story's rebase to its agent
- T-5040 flai check advises on a merger role file that does not cover a story's rebase merge, and this repository's covers one
- T-5041 I-0607 is closed with what fixed it

## Notes

Cost of delay inputs set by flai from I-0607. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T14:10:37Z, 2.8 days before this story; under one cycle counts as one).

### Planning

The fix, proposed from the issue's one instance: the merger takes a story's rebase merge only while the merger role file that flai runs covers one, which its `files` show by naming `.flai-cache/worktrees/`. While it does not, the conflicts go to the story's agent, as with `rebase-merge` off. `flai check` advises on such a file, and the story's agent is told what a merger run on its merge left.

**The plan.** Six tasks in four layers.

1. T-5036 writes the ADR, which refines ADR-0400.
2. T-5037 makes the merger refuse while the role file is older, T-5038 tells the story's agent when a run ends, and T-5039 updates the design and the guides. They share no file, so they can run together.
3. T-5040 adds the advice of `flai check` and brings this repository's own merger role file up to the template's. It uses the function T-5037 adds.
4. T-5041 closes I-0607 once T-5037, T-5038, and T-5040 are done.

**Touches.** The story declared none.

- Named by the issue: `flai/internal/serve/merger.go` with its test, and I-0607 with `design/issues/summary.md`.
- From the code layout:
  - `mergestall.go` holds the reason `MergerCanRun` gives, and `agent_events.go` the event of a run's end. Each comes with its test.
  - `flai/internal/mcpserver/server.go` and its test describe that event to agents.
  - `flai/internal/guard/roles.go` holds the name of the worktrees' folder, which moves to `flai/internal/roles/roles.go`.
  - `flai/internal/check/check_roles.go` holds the role file checks, and `flai/cmd/check.go` and `docs/users/flai-reference.md` list what `--strict` passes over.
  - The merger role file under `flai/internal/metrics/testdata/good` lacks the folder, in a fixture that must check clean.
  - `design/workflows/roles/merger.md`, this repository's own, lacks it too, so the fix alone would keep the merger from this repository's stories.
- From co-change (`flai touches suggest`): `flai/internal/roles/roles_test.go` and `flai/internal/check/roles_test.go`. The rest it lists, such as the assistant's role file, the settings index, and `role.go`, changed with other roles' work and is left out.
- From the design the change describes: `design/system/strategic-agents.md`, `design/system/flai-cli.md`, `design/system/agent-narrative.md`, `docs/users/flai.md`, and `docs/operators/index.md`.
- The ADR's own file has no name yet, and `design/adrs/README.md` stands for it. No folder is kept.

**After.** None: it reads no open story's output. Stories that move `flai serve`'s code into packages of its own touch the same files, which the trial merge judges.

**Forecast.** 1h8m of agent time, flai's own figure, stands. Two finished stories on the same code bracket it: S-1095, on the upgrade session, took 51m with 22 touches, and S-1102, which added the stalled merge, took 2h12m with 36. The delivery is flai's, for a place at the end of the pull order.

**Cost of delay.** 25 USD a week, flai's figure from its input of 10m lost a week at 150 USD an hour, stands. One occurrence is on record. A project on an older template with `rebase-merge` on meets it at each conflict until it upgrades.
