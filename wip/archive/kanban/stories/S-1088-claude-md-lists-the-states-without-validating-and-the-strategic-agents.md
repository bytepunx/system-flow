---
id: S-1088
type: story
nature: remediation
title: CLAUDE.md lists the states without validating, and the strategic-agents convention names four roles, not the assistant or the merger
status: done
owner: alex
created: 2026-12-30T05:57:35Z
updated: 2026-12-30T08:26:32Z
transitions:
  - to: ready
    at: 2026-12-30T06:28:14Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-30T07:24:31Z
    by: agent-S-1088
  - to: review
    at: 2026-12-30T08:01:38Z
    by: agent-S-1088
  - to: validate
    at: 2026-12-30T08:16:10Z
    by: flai
  - to: done
    at: 2026-12-30T08:26:32Z
    by: alex
tags: [conventions, template]
topics: [conventions, template]
touches: [CLAUDE.md, template/root/CLAUDE.md.tmpl, docs/users/index.md, flai/internal/workflow/docs_test.go, design/system/conventions.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, design/conventions/README.md, template/root/design/conventions/README.md, docs/operators/index.md, flai/internal/roles/baseline_test.go, template/CHANGELOG.md, design/issues/I-0513-claude-md-lists-the-states-without-validating-and-the-strategic-agents.md, design/issues/summary.md, design/system/strategic-agents.md, design/system/agent-narrative.md, design/system/repository-layout.md, docs/users/flai.md, template/root/wip/agents/README.md, design/system/workflow-agents.md, design/system/flaiover-dashboard.md, flai/cmd/role.go, docs/users/flai-reference.md, design/issues/I-0594-the-merger-s-and-the-baseline-roles-activity-is-not-logged-in-a-project-without.md, design/issues/I-0595-documents-and-command-help-that-s-1088-did-not-touch-still-give-four-built-in.md]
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
  seconds: 2234
  priced_by: harness
  turns:
    - day: 2026-12-30
      ceremony: 1
      test_runs: 3
      work: 62
  subagents:
    - type: verifier
      runs: 3
      calls: 40
      cost: 2.2761
      last: 2026-12-30T07:53:05Z
  models:
    - model: claude-opus-5-6
      input: 3979
      output: 48708
      cache_read: 11503104
      cache_write: 485310
      cost: 7.1732
    - model: claude-sonnet-5-6
      input: 88
      output: 53038
      cache_read: 4636280
      cache_write: 512756
      cost: 2.2761
  strategic:
    - kind: planner
      seconds: 291
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 46
          output: 23227
          cache_read: 5316179
          cache_write: 278568
          cost: 3.7565
    - kind: orchestrator
      seconds: 414
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 60
          output: 474
          cache_read: 2256200
          cache_write: 404509
          cost: 3.3135
        - model: claude-sonnet-5-6
          input: 38
          output: 210
          cache_read: 1181106
          cache_write: 255614
          cost: 0.756
    - kind: analyzer
      seconds: 63
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 8
          output: 5799
          cache_read: 662491
          cache_write: 27739
          cost: 0.8084
        - model: claude-haiku-5-5
          input: 26
          output: 8302
          cache_read: 1183320
          cache_write: 34193
          cost: 0.0658
cost_of_delay:
  inputs:
    time_lost_per_cycle: 5m
    by: orchestrator
    at: 2026-12-30T06:26:16Z
  value: 12.5
  by: planner-S-1088
  at: 2026-12-30T06:26:28Z
forecast:
  duration: 35m
  delivery: 2026-12-30T07:19:00Z
  basis: "Its own forecast of 35m; 1st in the pull order with an in-progress limit of 4, behind S-1014, S-1048, S-1086 and S-1087."
  by: flai
  at: 2026-12-30T06:28:20Z
finalized:
  by: orchestrator
  at: 2026-12-30T06:27:34Z
evidence:
  - criterion: The cause I-0513 describes no longer occurs, with a test that reproduces it where one fits
    commit: 1cd5cbe998307871372569f92a4c02c93feccd48
    files: [CLAUDE.md, template/root/CLAUDE.md.tmpl, docs/users/index.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, design/conventions/README.md, template/root/design/conventions/README.md, flai/internal/workflow/docs_test.go, flai/internal/roles/baseline_test.go]
    test: "TestTheDocumentsNameEveryStateOfTheBoard and TestTheStrategicAgentsConventionNamesEveryBaselineRole: both failed on the documents before the change, and passed in close-out S-1088-20261230T075611Z, reused at this head"
    by: agent-S-1088
    at: 2026-12-30T08:01:24Z
  - criterion: "I-0513 is closed with `flai issue close I-0513 --reason` saying what fixed it"
    commit: 1cd5cbe998307871372569f92a4c02c93feccd48
    files: [design/issues/I-0513-claude-md-lists-the-states-without-validating-and-the-strategic-agents.md, design/issues/summary.md]
    test: "I-0513 is closed with its reason, by flai issue close; flai check passed in close-out S-1088-20261230T080043Z"
    by: agent-S-1088
    at: 2026-12-30T08:01:24Z
---
# S-1088 CLAUDE.md lists the states without validating, and the strategic-agents convention names four roles, not the assistant or the merger

## Goal

This story remediates [I-0513](../../../design/issues/I-0513-claude-md-lists-the-states-without-validating-and-the-strategic-agents.md), "CLAUDE.md lists the states without validating, and the strategic-agents convention names four roles, not the assistant or the merger", which the analyses in [2026-12-21-all.md](../../../design/analysis/2026-12-21-all.md) and [2026-12-30-all.md](../../../design/analysis/2026-12-30-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0513 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0513 is closed with `flai issue close I-0513 --reason` saying what fixed it

## Tasks
- T-4677 CLAUDE.md, its template, and the users guide name every state of the board, and a test holds them to it
- T-4678 The strategic-agents convention, its template, and the documents that describe it name the assistant and the merger, and a test holds them to the role files
- T-4679 Record the template's change in its changelog and close I-0513

## Notes

The analyzer found I-0513: the analyses the goal links give its evidence.

Strategic usage carried over from I-0513: analyzer 1m3s, 0.8742 USD.

### Planning

**The solution proposed.** The issue recommends none, so this is the planner's. Both sentences went stale because nothing ties them to the files they describe.

- **The states.** `CLAUDE.md` and the template's copy name `validate`, say it is a lane that epics and stories pass, and point to `design/workflows/board.md` as the authority. The issue says `validating`, which has been the alias since the state was renamed (D-0782).
- **The roles.** `strategic-agents.md` and the template's copy name the assistant and the merger, and say that each follows its own role file. The convention's `roles` stay as they are, so neither is given rules that are not its own.
- **Two tests.** One compares the states in `CLAUDE.md` with the board file, the other the roles in the convention with the role files.

**Touches.** The story declared none.

- Named by the issue: `CLAUDE.md` and `design/conventions/strategic-agents.md`, and their copies under `template/root/`, since the issue says the template changes in the same story.
- Layout, found by a search for the same two lists: both conventions `README.md` files, `docs/users/index.md`, `docs/operators/index.md`, and `design/system/conventions.md`, which still names three roles.
- Layout, for the tests: `flai/internal/workflow/docs_test.go`, which is new, and `flai/internal/roles/baseline_test.go`.
- Co-change (`flai touches suggest`): `template/CHANGELOG.md`, in 65% of the commits that changed the four named files.
- Declared by the second criterion: I-0513's file and `design/issues/summary.md`.
- Left out: `template/template.yaml`, whose version the publish writes. `design/system/strategic-agents.md` names all six in its opening, and `design/system/work-hierarchy.md` says its states are the baseline's. `flai move`'s help and the MCP tool `item_move` list the baseline's states too; the issue does not name them, and they are code.

**Layers.** T-4677 and T-4678 share no file and no Go package, so they can run together. T-4679 waits for both, since it describes what they changed.

**After.** None. S-1086, in progress, also changes `strategic-agents.md`, its template copy, `docs/operators/index.md`, and the template's changelog. This story reads nothing it writes.

**Forecast.** 35m. `flai forecast` says 1h15m, from 14 touches in the large band. Lowered because most of those are one sentence each. S-0937, S-1058, S-1059, and S-1060, remediations of stale documents, took 30, 16, 3, and 6 minutes of agent work. This one adds two small tests. The delivery is flai's, 40 minutes earlier.

**Cost of delay.** 12.50 USD a week: `flai cod`'s figure, unadjusted, from the 5m a cycle asked on TH-1754, which the orchestrator set. I-0513 records no measured cost, so nothing argues for another figure.
- 2026-12-30T08:16:10Z: moved to validate: approved by alex at 2026-12-30T08:01:52Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
