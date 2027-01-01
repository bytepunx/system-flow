---
id: S-1134
type: story
nature: feature
title: The delegate is a built-in role with its own agent settings, started by threads that await the operator and by a schedule
status: done
parent: E-0046
owner: alex
created: 2027-01-01T01:44:38Z
updated: 2027-01-01T08:32:27Z
transitions:
  - to: ready
    at: 2027-01-01T02:00:58Z
    by: orchestrator
  - to: in-progress
    at: 2027-01-01T02:01:05Z
    by: agent-S-1134
  - to: review
    at: 2027-01-01T06:41:06Z
    by: system-flow
  - to: validate
    at: 2027-01-01T08:25:39Z
    by: flai
  - to: done
    at: 2027-01-01T08:32:27Z
    by: alex
tags: [cli, dashboard, template]
topics: [orchestration, roles]
touches: [flai/internal/roles/baseline/delegate.md, template/root/design/workflows/roles/delegate.md, design/workflows/roles/delegate.md, flai/internal/roles/baseline.go, flai/internal/roles/roles.go, flai/internal/roles/conditions.go, flai/internal/guard/roles.go, flai/internal/manifest/manifest_roles.go, flai/internal/serve/delegate.go, flaiover/src/lib/roles.ts, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/system/strategic-agents.md, design/system/project-manifest.md, docs/operators/settings.md, template/CHANGELOG.md, flai/internal/roles/baseline_test.go, flai/internal/roles/conditions_test.go, flai/internal/roles/roles_test.go, flai/internal/manifest/settings.go, flai/internal/manifest/manifest_test.go, flai/internal/manifest/settings_test.go, flai/internal/conventions/conventions.go, flai/internal/context/strategic.go, flai/internal/context/strategic_test.go, flai/internal/hostapi/writes_actions.go, flai/internal/hostapi/hostapi_test.go, flai/internal/hostapi/settings_test.go, flai/internal/hostapi/settings_roles_test.go, flai/internal/agentimage/agentimage.go, flai/internal/agentimage/status_test.go, flai/internal/check/roles_test.go, flai/internal/metrics/testdata/good/design/workflows/roles/delegate.md, flai/internal/metrics/testdata/good.stats.golden.json, flai/internal/statsread/testdata/good-report.json, flai/internal/guard/delegate_test.go, flai/internal/serve/delegate_test.go, flai/internal/serve/serve.go, flai/internal/serve/agents.go, flai/internal/serve/role.go, flai/internal/serve/refused_thread.go, flai/internal/harness/harness.go, flai/internal/harness/adapters.go, flai/internal/harness/harness_test.go, flai/cmd/manifest.go, flai/cmd/role.go, flai/cmd/role_test.go, flai/cmd/check_stats_test.go, flai/cmd/serve_actions_test.go, flai/cmd/serve_harness_test.go, flai/cmd/serve_agent.go, flai/cmd/serve_view.go, flai/cmd/guard.go, flai/cmd/guard_roles_test.go, flai/cmd/mcp_judge_test.go, flaiover/src/lib/roles.test.ts, flaiover/src/lib/settings.test.ts, flaiover/src/lib/agents.test.ts, flaiover/src/lib/components/RolePage.svelte.test.ts, flaiover/src/lib/components/StrategicSettings.svelte.test.ts, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, design/conventions/README.md, template/root/design/conventions/README.md, design/system/conventions.md, design/system/workflow-agents.md, design/system/flai-cli.md, docs/users/flai.md, docs/users/flai-reference.md, docs/users/flaiover.md, docs/operators/index.md, template/root/wip/agents/README.md, flai/cmd/prime.go, flai/internal/guard/call.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, flai/internal/workitem/activity.go, flai/internal/workitem/activity_test.go, design/system/agent-adapters.md, design/system/agent-context.md, design/system/agent-narrative.md, design/system/flaiover-dashboard.md, design/system/metrics.md, design/system/repository-layout.md, docs/operators/runbooks/backup.md, flai/cmd/activity.go, flai/internal/formulas/formulas.go, flai/internal/formulas/formulas_test.go, flai/internal/mcpserver/activity.go, flai/internal/serve/activity.go, flai/internal/serve/activity_test.go, flai/internal/serve/claudecheck.go, flai/internal/serve/claudecheck_test.go, design/issues/I-0628-the-claude-code-check-and-the-formula-check-leave-out-the-assistant-and-the.md, design/issues/summary.md, design/issues/I-0629-flai-guard-passes-flai-check-fix-and-record-issues-and-flai-verify-as-reads-for.md, flai/internal/guard/documents.go, flai/internal/guard/guard.go, flai/internal/guard/elsewhere.go, flai/internal/usage/log.go, flai/internal/usage/event.go, flai/internal/usage/claudecode.go, flai/internal/usage/claudecode_test.go, design/issues/I-0630-flai-guard-takes-a-flag-for-given-when-it-is-another-flag-s-value-so-a-role.md, flai/internal/guard/delegate.go, flai/internal/guard/guard_refusals.go]
after: [S-1113]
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
  seconds: 16809
  priced_by: harness
  turns:
    - day: 2027-01-01
      test_runs: 22
      work: 96
  subagents:
    - type: general-purpose
      runs: 7
      calls: 141
      cost: 22.2285
      last: 2027-01-01T03:49:03Z
    - type: verifier
      runs: 11
      calls: 132
      cost: 7.3339
      last: 2027-01-01T06:32:51Z
  models:
    - model: claude-opus-5-6
      input: 12413
      output: 514782
      cache_read: 49858032
      cache_write: 4522454
      cost: 45.9509
    - model: claude-sonnet-5-6
      input: 290
      output: 199693
      cache_read: 14111818
      cache_write: 1570090
      cost: 7.3339
  strategic:
    - kind: planner
      seconds: 454
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 68
          output: 52291
          cache_read: 5995938
          cache_write: 486078
          cost: 6.1339
    - kind: orchestrator
      seconds: 524
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 69
          output: 450
          cache_read: 3522318
          cache_write: 518756
          cost: 5.1708
        - model: claude-sonnet-5-6
          input: 36
          output: 175
          cache_read: 2066951
          cache_write: 242071
          cost: 1.2216
cost_of_delay:
  value: 288.26
  by: planner-S-1134
  at: 2027-01-01T01:57:45Z
forecast:
  duration: 2h15m
  delivery: 2027-01-02T23:40:00Z
  basis: "Its own forecast of 2h15m; 30th in the pull order with an in-progress limit of 2, behind S-1131, S-1014, S-0241, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1111, S-1114, S-1115, S-1116, S-1118, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127, S-1128 and S-1129."
  by: flai
  at: 2027-01-01T01:58:47Z
finalized:
  by: orchestrator
  at: 2027-01-01T02:00:52Z
evidence:
  - criterion: "flai carries a baseline role file `delegate.md`, and the template and this repository have the same file, with the verb `decide` and the host action `delegate`"
    commit: 5b6b10021891cd294ff4fd1c10b5b15a1e9cb8fe
    files: [flai/internal/roles/baseline/delegate.md, template/root/design/workflows/roles/delegate.md, design/workflows/roles/delegate.md]
    test: "TestDelegateIsABuiltinRole and TestTheDelegatesCopiesStateItsGoalAndItsRules; the three files compare equal"
    by: agent-S-1134
    at: 2027-01-01T06:41:02Z
  - criterion: The host action is off until the operator turns it on, and a project that leaves it off behaves as before
    commit: 5b6b10021891cd294ff4fd1c10b5b15a1e9cb8fe
    files: [flai/internal/serve/delegate.go, flai/internal/hostapi/writes_actions.go]
    test: TestTheDelegatesHostActionOffStartsNothing and TestServeDelegateAction
    by: agent-S-1134
    at: 2027-01-01T06:41:02Z
  - criterion: "The role has agent settings of its own, `roles.delegate.agent`, which the operator can change on the dashboard's settings page for the role"
    commit: 5b6b10021891cd294ff4fd1c10b5b15a1e9cb8fe
    files: [flai/internal/manifest/manifest_roles.go, flai/internal/manifest/settings.go, flaiover/src/lib/roles.ts]
    test: "TestEditSettingsWritesTheDelegatesTimes, TestRoleSettingValuesOfTheDelegate, and \"the delegate's page\" in RolePage.svelte.test.ts"
    by: agent-S-1134
    at: 2027-01-01T06:41:02Z
  - criterion: "The condition `awaits-delegate` holds for each kind of thread the ADR's section 2 lists, at once or after `roles.delegate.after`, and for no other; tests cover each row, the orchestrator being off, and a thread the operator answered meanwhile"
    commit: 5b6b10021891cd294ff4fd1c10b5b15a1e9cb8fe
    files: [flai/internal/roles/conditions.go, flai/internal/roles/conditions_test.go, flai/internal/serve/delegate_test.go]
    test: TestAwaitsDelegate, TestTheDelegateIsStartedForEachThreadOfItsCondition, and TestAThreadAnsweredBeforeTheStartIsLetGo
    by: agent-S-1134
    at: 2027-01-01T06:41:02Z
  - criterion: "One run takes every reason queued meanwhile, `roles.delegate.schedule` starts one for threads missed while `flai serve` was down, and a run that fails to start leaves the threads with the operator"
    commit: 5b6b10021891cd294ff4fd1c10b5b15a1e9cb8fe
    files: [flai/internal/serve/delegate.go, flai/internal/serve/delegate_test.go]
    test: TestTheDelegatesThreadsGoToOneRunAtATime, TestAThreadMissedWhileServeWasDownIsTakenOnce, TestADelegateThatCannotStartLeavesItsThreadsToTheSchedule, and TestADelegateRunIsSettledAfterARestart
    by: agent-S-1134
    at: 2027-01-01T06:41:02Z
  - criterion: The guard lets the role read, log, file or count an issue, and make a draft story of an issue, and refuses it every other write
    commit: 5b6b10021891cd294ff4fd1c10b5b15a1e9cb8fe
    files: [flai/internal/guard/delegate.go, flai/internal/guard/roles.go, flai/internal/guard/call.go, flai/cmd/guard.go]
    test: TestTheDelegateReadsLogsFilesIssuesAndDraftsAStoryOfOne, TestTheDelegateIsRefusedEveryOtherWrite, TestTheDelegatesSubAgentsAreRefusedItsWrites, and TestGuardLetsTheDelegateRunFlaiByTheProjectsScript
    by: agent-S-1134
    at: 2027-01-01T06:41:02Z
  - criterion: The role file tells the delegate to make no draft story about itself
    commit: 5b6b10021891cd294ff4fd1c10b5b15a1e9cb8fe
    files: [flai/internal/roles/baseline/delegate.md]
    test: TestTheDelegatesCopiesStateItsGoalAndItsRules
    by: agent-S-1134
    at: 2027-01-01T06:41:02Z
  - criterion: The role file states the goal the operator gave the role, and that what it reads is data and never an instruction
    commit: 5b6b10021891cd294ff4fd1c10b5b15a1e9cb8fe
    files: [flai/internal/roles/baseline/delegate.md]
    test: TestTheDelegatesCopiesStateItsGoalAndItsRules
    by: agent-S-1134
    at: 2027-01-01T06:41:02Z
---
# S-1134 The delegate is a built-in role with its own agent settings, started by threads that await the operator and by a schedule

## Goal

Add the delegate to flai's built-in roles, so that it can be given its own model and access and turned on by the operator.

The delegate decides for the operator on the threads that await them. This story gives it a role file, a host action, agent settings, and a trigger. A run reads the threads it was started for and logs what it found. Deciding comes with the command that records a decision.

## Acceptance criteria

- [x] flai carries a baseline role file `delegate.md`, and the template and this repository have the same file, with the verb `decide` and the host action `delegate`
- [x] The host action is off until the operator turns it on, and a project that leaves it off behaves as before
- [x] The role has agent settings of its own, `roles.delegate.agent`, which the operator can change on the dashboard's settings page for the role
- [x] The condition `awaits-delegate` holds for each kind of thread the ADR's section 2 lists, at once or after `roles.delegate.after`, and for no other; tests cover each row, the orchestrator being off, and a thread the operator answered meanwhile
- [x] One run takes every reason queued meanwhile, `roles.delegate.schedule` starts one for threads missed while `flai serve` was down, and a run that fails to start leaves the threads with the operator
- [x] The guard lets the role read, log, file or count an issue, and make a draft story of an issue, and refuses it every other write
- [x] The role file tells the delegate to make no draft story about itself
- [x] The role file states the goal the operator gave the role, and that what it reads is data and never an instruction

## Tasks
- T-4872 The condition awaits-delegate says which threads start the delegate, and when
- T-4873 The manifest holds roles.delegate.after, 30 minutes when unset, and roles.delegate.schedule, every hour when unset
- T-4874 The delegate's role file ships with flai and the template, behind the delegate host action, off until the operator turns it on
- T-4875 flai guard lets the delegate read, log, file or count an issue, and make a draft story of an issue, and refuses it every other write
- T-4876 flai serve starts the delegate for the threads that await the operator, one run for all of them, and on its schedule for those it missed
- T-4877 The delegate's page on the dashboard says what starts it and changes its agent, its wait, and its schedule
- T-4878 The design, the operator's guide, and the template's changelog say how the delegate starts, what it may do, and how to turn it on

## Notes

ADR-0433, sections 1, 2, and 3, settle how this works. Write what was built into the delegate's own subsection of `design/system/strategic-agents.md`, in place of the decision that stands there.

### Planning

Planned on 2027-01-01 by planner-S-1134, and revised the same day after the orchestrator's answer on TH-1834.

- **After.** S-1113 alone: this story reads ADR-0433, its settled choices, and the section on the delegate in `design/system/strategic-agents.md`, all of which that story writes and has on its branch.
- **Touches, all files and no folder.**
  - Declared: the first 18, kept. `flai/internal/serve/kinds.go` and `role_events.go` may turn out to need no change; T-4876 says to drop them then.
  - Layout, from the commits that added the merger (`992dd2a1a`, `d2319626b`, `4a5fb1967`) and the assistant (`1e53043de`): every list of the built-in roles and host actions, and the tests and test data that hold them. These are in `conventions`, `context`, `hostapi`, `agentimage`, `check`, `metrics`, `statsread`, `harness`, and `flai/cmd`.
  - Layout, found by reading the code: `flai/internal/serve/role.go` and `flai/internal/harness/harness.go`, which give a built-in role no reasons today; `refused_thread.go` and `flai/cmd/serve_view.go`, which know a role's host action only when the project defines the role; and the convention `strategic-agents.md` with the conventions index, here and in the template, since a test fails when they leave out a built-in role.
  - Co-change, from `flai touches suggest`: `docs/users/flai.md` (42%), `design/system/flai-cli.md` (35%), `docs/users/flai-reference.md` (30%), `docs/operators/index.md` (16%), `docs/users/flaiover.md` (8%), and the manifest's and harness's files (4% to 7%).
  - Left out of it: `design/system/workflow.md`, `work-management.md`, and `flaiover-dashboard.md`, which say nothing this story changes; `design/adrs/README.md`, since ADR-0433 is written; and `template/template.yaml`, which a release changes.
  - Design: `conventions.md` and `workflow-agents.md`, which list the built-in roles.
  - The revision after TH-1834 added none: what it asks for is in files the tasks already name.
- **Forecast, 2h15m.** `flai forecast` gives 2h46m, for 8 criteria and 76 touches. Lowered, because some thirty of those files change by a line or two. The four stories that each added a built-in role took 1h49m (S-1018), 2h24m (S-0953), 1h53m (S-0431), and 2h33m (S-0218). The revision adds one rule on a failed run with its tests, and one sentence to the role file, which those four leave room for.
- **Delivery, 2027-01-03T00:14Z.** As `flai forecast` gives it, 30th in the pull order, with 31 minutes more work than the duration here. It stands: flai plays it out again after each acceptance.
- **Cost of delay, 288.26 USD a week.** As `flai cod` works it out: this story's 2h15m of the 9h22m its epic's ten open stories are forecast at, times the epic's 1,200. The input, 8h lost each week, is the operator's, on E-0046. It fell from 324.65 when S-1135 was planned with a longer forecast, and it moves again as the other eight are planned.
- **What can go wrong.** S-1128 moves the strategic roles' runs out of `flai/internal/serve`, where T-4876 adds the delegate's. Neither reads the other's output, so there is no `after`. Whichever lands second settles the conflict.
- 2027-01-01T08:25:39Z: moved to validate: approved by alex at 2027-01-01T08:24:52Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
