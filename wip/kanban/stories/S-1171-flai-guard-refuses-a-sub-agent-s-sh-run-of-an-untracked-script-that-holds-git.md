---
id: S-1171
type: story
nature: improvement
title: flai guard refuses a sub-agent's sh run of an untracked script that holds git commands, read-only ones and git in a temporary folder too, so a task sub-agent cannot run its own new script or its test
status: backlog
owner: alex
created: 2027-01-02T08:59:31Z
updated: 2027-01-02T12:28:32Z
transitions: []
tags: [cli]
topics: [guard, git, testing]
touches: [system-flow.yaml, scripts/script-tests.sh, scripts/script-tests-test.sh, scripts/smoke.sh, scripts/README.md, flai/internal/verify/select_test.go, flai/internal/verify/newcommits_test.go, flai/cmd/suites_e2e_test.go, design/conventions/tooling.md, design/system/devex.md, docs/operators/index.md, flai/internal/guard/guard_tables.go, flai/internal/guard/guard_test.go, flai/internal/guard/call.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/guard_scripts_test.go, flai/cmd/guard.go, docs/users/flai-reference.md, docs/users/flai.md, design/system/flai-cli.md, design/system/agent-context.md, design/issues/I-0529-flai-guard-refuses-a-sub-agent-s-sh-run-of-an-untracked-script-that-holds-git.md, design/issues/summary.md]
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
      seconds: 507
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 84
          output: 51074
          cache_read: 12927195
          cache_write: 385055
          cost: 6.6877
    - kind: orchestrator
      seconds: 259
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 42
          output: 221
          cache_read: 2060204
          cache_write: 364461
          cost: 3.0463
        - model: claude-sonnet-5-6
          input: 12
          output: 85
          cache_read: 187743
          cache_write: 94829
          cost: 0.1386
    - kind: delegate
      seconds: 67
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 12
          output: 53
          cache_read: 653454
          cache_write: 187481
          cost: 1.1612
cost_of_delay:
  inputs:
    time_lost_per_cycle: 4m
    by: flai
    at: 2027-01-02T08:59:31Z
  value: 10
  by: planner-S-1171
  at: 2027-01-02T12:18:41Z
forecast:
  duration: 54m
  delivery: 2027-01-04T15:39:00Z
  basis: "Its own forecast of 54m; 45th in the pull order with an in-progress limit of 2, behind S-1148, S-1167, S-1159, S-1166, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127, S-1128, S-1129, S-1151, S-1154, S-1155, S-1157, S-1158, S-1161, S-1162, S-1163, S-1164, S-1165, S-1168, S-1169 and S-1170."
  by: flai
  at: 2027-01-02T12:28:32Z
finalized:
  by: orchestrator
  at: 2027-01-02T12:25:00Z
---
# S-1171 flai guard refuses a sub-agent's sh run of an untracked script that holds git commands, read-only ones and git in a temporary folder too, so a task sub-agent cannot run its own new script or its test

## Goal

This story remediates [I-0529](../../../design/issues/I-0529-flai-guard-refuses-a-sub-agent-s-sh-run-of-an-untracked-script-that-holds-git.md), "flai guard refuses a sub-agent's sh run of an untracked script that holds git commands, read-only ones and git in a temporary folder too, so a task sub-agent cannot run its own new script or its test". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0529 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0529 is closed with `flai issue close I-0529 --reason` saying what fixed it

## Tasks
- T-5060 A test tier runs a script's own test for the scripts flai test is given
- T-5061 flai guard takes git for-each-ref, git cherry, and git merge-file to standard output as reads
- T-5062 flai guard's refusal of a script names flai test as the way a task sub-agent runs the script's test
- T-5063 The user guide and the design say how a task sub-agent runs a new script and its test, and I-0529 is closed

## Notes

Cost of delay inputs set by flai from I-0529. time_lost_per_cycle 4m: 5m per occurrence × 1 occurrence ÷ 1.3 cycles of 168h (first reported 2026-12-24T06:23:45Z, 9.1 days before this story).

### Planning

The cause, read from the code and not reproduced, since the guard refuses a planner `flai guard` itself. `judgeScript` in `flai/internal/guard/guard_refusals.go` judges each command of a script by the rules for a sub-agent's own line, and only a script git tracks under `scripts/` passes. A test of a git script makes a repository with `git init` and `git commit`, and often sources a library or runs a program through a variable, which the guard refuses too.

The solution, as the delegate decided on TH-1905 on 2027-01-02: the guard stays strict. The plan first let a task sub-agent run any script its task names, which the decision turned down, since that loosens the guard and the list of files is not locked against the sub-agent. Instead:

- The three read-only git commands the issue names become reads for every agent, so a script that only reads with them can be run directly.
- A sub-agent runs a script's test through `flai test`, which the guard passes already. The guard's refusal says so, and this repository gains a test tier that runs a script's own test, which it lacks.

What stays as it is: a script whose own work writes to git is still run by the story's agent. The decision counts the first criterion as met all the same, and the reason that closes I-0529 says so.

Where each touch came from. The story declared none.

| Touch | Source |
|-------|--------|
| `system-flow.yaml`, `scripts/script-tests.sh`, `scripts/script-tests-test.sh`, `scripts/smoke.sh`, `scripts/README.md` | The decision on TH-1905, and layout: the tier, its runner and the runner's test, both new files, and where script tests are run and listed |
| `select_test.go`, `newcommits_test.go` in `flai/internal/verify`, `flai/cmd/suites_e2e_test.go` | History: S-1106 and S-1144, which each added a tier, changed these three with `system-flow.yaml` |
| `design/conventions/tooling.md`, `design/system/devex.md`, `docs/operators/index.md` | Design: they list this repository's tiers |
| `guard_tables.go`, `guard_test.go` in `flai/internal/guard` | Layout: the tables of git reads and the tests of the forms that only list |
| `call.go`, `guard_refusals.go`, `guard_scripts_test.go` in `flai/internal/guard` | Layout, and co-change (28%) for `call.go`: the sub-agent's refusal, `judgeScript`, and the tests of ADR-0361's scripts |
| `flai/cmd/guard.go`, `docs/users/flai-reference.md` | Co-change (28% and 36%): the guard's help, and the reference generated from it |
| `docs/users/flai.md`, `design/system/flai-cli.md`, `design/system/agent-context.md` | Design: ADR-0361 names them as the places that say how a line is read |
| The I-0529 file, `design/issues/summary.md` | Criterion 2: closing the issue writes both |

No touch is a folder. Left out from co-change: `flai/internal/guard/guard.go`, `guard_rules.go`, and `roles.go`, since no rule changes. `design/system/workflow.md` and `project-manifest.md` are left out because they list the Go and dashboard tiers and what covers them, and the new tier is neither. The template is left out because it ships no script test.

- **Forecast, 54m:** flai's figure, unchanged. Two finished stories that added a test tier, S-1106 and S-1144, took 14m and 30m of agent time. Four small changes of the guard's reads, S-0568, S-0680, S-0829, and S-0623, took 26m to 52m. This story is one of each.
- **Cost of delay, 10 USD a week:** flai's figure from the inputs, unchanged. The issue's one occurrence tells of five tasks that met it, so the true cost is probably higher, but the input is not the planner's to change.
- **No `after`:** the story reads no other open story's output. S-1188, which adds `git range-diff` to the same table, S-1002, which moves rules of the guard into role files, and S-1118, which adds a tier, change some of the same files, which a trial merge judges.
