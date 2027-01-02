---
id: S-1163
type: story
nature: remediation
title: Documents and command help that S-1088 did not touch still give four built-in roles, without the assistant or the merger
status: backlog
owner: alex
created: 2027-01-02T08:59:22Z
updated: 2027-01-02T12:28:32Z
transitions: []
tags: [cli, docs]
touches: [flai/cmd/guard.go, flai/cmd/activity.go, flai/cmd/role_names_test.go, flai/internal/harness/adapters.go, flai/internal/harness/harness.go, flai/internal/harness/role_names_test.go, flai/internal/mcpserver/activity.go, flai/internal/mcpserver/activity_test.go, flai/internal/mcpserver/shared.go, flai/internal/mcpserver/shared_test.go, flai/internal/roles/role_lists_test.go, docs/users/flai-reference.md, docs/users/flai.md, docs/users/flaiover.md, docs/operators/index.md, design/system/README.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/system/agent-adapters.md, design/system/agent-context.md, design/system/agent-narrative.md, design/system/metrics.md, design/system/project-manifest.md, design/system/work-hierarchy.md, design/system/workflow-agents.md, design/issues/I-0595-documents-and-command-help-that-s-1088-did-not-touch-still-give-four-built-in.md, design/issues/summary.md]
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
      seconds: 889
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 216
          output: 128806
          cache_read: 19588104
          cache_write: 420866
          cost: 1.353
        - model: claude-opus-5-6
          input: 62
          output: 29706
          cache_read: 7283898
          cache_write: 309152
          cost: 4.5244
    - kind: orchestrator
      seconds: 97
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 19
          output: 98
          cache_read: 841832
          cache_write: 165359
          cost: 1.2684
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2027-01-02T08:59:22Z
  value: 25
  by: planner-S-1163
  at: 2027-01-02T11:46:25Z
forecast:
  duration: 1h13m
  delivery: 2027-01-04T12:12:00Z
  basis: "Its own forecast of 1h13m; 39th in the pull order with an in-progress limit of 2, behind S-1148, S-1167, S-1159, S-1166, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127, S-1128, S-1129, S-1151, S-1154, S-1155, S-1157, S-1158, S-1161 and S-1162."
  by: flai
  at: 2027-01-02T12:28:32Z
finalized:
  by: orchestrator
  at: 2027-01-02T11:47:32Z
---
# S-1163 Documents and command help that S-1088 did not touch still give four built-in roles, without the assistant or the merger

## Goal

This story remediates [I-0595](../../../design/issues/I-0595-documents-and-command-help-that-s-1088-did-not-touch-still-give-four-built-in.md), "Documents and command help that S-1088 did not touch still give four built-in roles, without the assistant or the merger". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0595 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0595 is closed with `flai issue close I-0595 --reason` saying what fixed it

## Tasks
- T-5028 The help of flai guard and flai activity, two MCP descriptions, and two refusals name every built-in role they are about, and tests hold them to the baseline roles
- T-5029 The design index, the flai CLI and dashboard designs, and the flai guide say which built-in roles each list is about, and a test holds them to the code's lists
- T-5030 The other designs and guides that list the built-in roles short say which roles they are about, under the same test
- T-5031 I-0595 is closed with what ended it

## Notes

Cost of delay inputs set by flai from I-0595. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T07:56:07Z, 3 days before this story; under one cycle counts as one).

### Planning

**The solution proposed.** The lists go stale because people write them by hand and nothing compares them with the code. So each list is put right, and tests hold it to `roles.Baseline`, as S-1088 (the story that did this for the strategic-agents convention) did. Where a sentence holds for every built-in role, it says so and links to one list. Where it holds for some, it says which and why. The tests reproduce the cause: they fail on today's text.

**What has changed since the issue was written.** flai has a seventh built-in role now, the delegate, which the issue does not know. Some of the help names it already, and still leaves out the assistant and the merger. The issue's line numbers have moved, so the tasks name each place by its words.

**What is wider than the issue.** A search of the repository found the same cause in places the issue does not name: two refusals in `flai/internal/harness`, two MCP tool descriptions, and nine more documents. T-5030 holds those nine documents alone, so that it can be dropped without touching the rest.

**Left out.** `flai prime` refuses the roles `assist` and `merge` in a project without their files, though it takes `decide`. That is behavior, and no list. The ADRs, the archive, and the digest stay as they were written.

**Touches.** The story declared none. Each names a file, and no folder is kept.

- From the issue: `flai/cmd/guard.go`, `flai/cmd/activity.go`, `docs/users/flai-reference.md` (made from the help), `docs/users/flai.md`, `design/system/flai-cli.md`, `design/system/flaiover-dashboard.md`, and `design/system/README.md`.
- From the search of the code and the documents: the files of `flai/internal/harness` and `flai/internal/mcpserver`, and the nine documents of T-5030.
- From the code layout: the new tests `flai/cmd/role_names_test.go`, `flai/internal/harness/role_names_test.go`, and `flai/internal/roles/role_lists_test.go`, beside the code or the list each holds.
- From closing the issue: its file and `design/issues/summary.md`.
- Co-change lists `docs/operators/settings.md`, `design/system/workflow.md`, `design/system/strategic-agents.md`, and `template/CHANGELOG.md` first. They are left out: no flag or setting changes, the search found no such list wrong in the two designs, and nothing under `template/` changes.

**Forecast.** 1h13m, as flai works it out from 27 touches and two criteria. S-1088 did the same kind of work on about 20 files with two tests in 37m of agent time. The figure stands above that, because this story checks each sentence against the code behind it and writes tests in four packages. The delivery is flai's too, from the pull order.

**Cost of delay.** 25 USD a week, as flai works it out from the input on the story: 10m lost each week at 150 USD an hour. Nothing gives a reason to change it.

**After.** None: the story reads no other story's output. S-0997 (the ADR that makes the story's agent and its sub-agents built-in role files) may lead to more baseline roles. The tests leave out a role that works a story, as S-1088's test does.
