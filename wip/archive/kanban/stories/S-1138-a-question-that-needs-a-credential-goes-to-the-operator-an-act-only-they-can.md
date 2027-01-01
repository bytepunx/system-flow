---
id: S-1138
type: story
nature: feature
title: A question that needs a credential goes to the operator, an act only they can carry out waits for them, and no timeout confirms while the delegate is on
status: done
parent: E-0046
owner: alex
created: 2027-01-01T01:44:56Z
updated: 2027-01-01T16:15:01Z
transitions:
  - to: ready
    at: 2027-01-01T02:59:52Z
    by: alex
  - to: in-progress
    at: 2027-01-01T13:37:23Z
    by: agent-S-1138
  - to: review
    at: 2027-01-01T16:02:43Z
    by: agent-S-1138
  - to: validate
    at: 2027-01-01T16:07:46Z
    by: flai
  - to: done
    at: 2027-01-01T16:15:01Z
    by: orchestrator
tags: [cli, dashboard, template]
topics: [threads, orchestration, permissions, mcp, roles, metrics]
touches: [flai/internal/roles/baseline/delegate.md, template/root/design/workflows/roles/delegate.md, design/workflows/roles/delegate.md, flai/cmd/thread.go, flai/cmd/thread_decide.go, flai/internal/threads/threads.go, flai/internal/mcpserver/server.go, flai/internal/serve/confirm.go, design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/system/strategic-agents.md, design/system/flai-cli.md, design/system/project-manifest.md, docs/operators/settings.md, template/CHANGELOG.md, flai/internal/threads/threads_test.go, flai/internal/threads/decide.go, flai/internal/threads/decide_test.go, flai/internal/threads/answered.go, flai/internal/threads/owner.go, flai/cmd/thread_test.go, flai/cmd/thread_decide_test.go, flai/internal/mcpserver/folder.go, flai/internal/mcpserver/server_test.go, flai/internal/mcpserver/thread_decide.go, flai/internal/mcpserver/thread_decide_test.go, docs/users/flai-reference.md, flai/internal/serve/confirm_test.go, flai/internal/check/hostchecks.go, flai/internal/check/hostchecks_test.go, flai/cmd/check.go, flai/internal/manifest/settings.go, flai/internal/inbox/inbox.go, flai/internal/inbox/inbox_test.go, flai/internal/inbox/threadevents_test.go, flai/internal/hostapi/people.go, flai/internal/hostapi/people_test.go, flai/internal/context/strategic.go, flai/internal/context/strategic_test.go, flai/internal/metrics/waiting.go, flai/internal/metrics/waiting_test.go, design/system/metrics.md, design/adrs/README.md, flaiover/src/lib/components/Threads.svelte, flaiover/src/lib/components/Threads.svelte.test.ts, design/components/flaiover/src/lib/components/Threads.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md, flai/internal/roles/conditions.go, flai/internal/roles/conditions_test.go, flai/internal/serve/delegate.go, flai/internal/serve/delegate_test.go, flai/internal/serve/agents_activity.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/thread_sendback_test.go, flai/internal/roles/baseline/orchestrator.md, template/root/design/workflows/roles/orchestrator.md, design/workflows/roles/orchestrator.md, flai/internal/roles/baseline_test.go, flai/internal/harness/harness_test.go, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, docs/users/flai.md, docs/operators/index.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, design/issues/I-0633-two-more-guard-tests-inherit-claude-project-dir-from-the-harness-so-the-mcp.md, design/issues/summary.md, flai/internal/check/check.go, flai/internal/check/hostchecks_external_test.go, flai/internal/check/scope.go, flai/internal/serve/agents_test.go, flai/internal/serve/plan.go, flai/internal/serve/role.go, flai/internal/threads/act_test.go, flai/internal/threads/leave.go, flai/internal/threads/leave_test.go, design/adrs/0435-a-thread-s-wait-goes-on-past-the-delegate-s-leave-and-past-a-decision-whose-act.md, flai/internal/metrics/metrics.go, design/adrs/0436-a-resolve-that-ends-the-wait-for-an-act-the-delegate-s-decision-left-the.md, flai/internal/inbox/threadevents.go, flai/internal/serve/role_events.go, design/issues/I-0634-flai-cmd-s-parallel-tests-share-slog-s-default-logger-so-a-warning-one-test.md, flai/internal/serve/agents_restart.go, flai/internal/serve/thread_sendback.go, design/system/workflow.md, flai/internal/harness/harness.go]
after: [S-1136]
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
  seconds: 8744
  priced_by: harness
  turns:
    - day: 2027-01-01
      test_runs: 8
      work: 119
  subagents:
    - type: general-purpose
      runs: 4
      calls: 49
      cost: 4.2008
      last: 2027-01-01T14:02:44Z
    - type: verifier
      runs: 5
      calls: 63
      cost: 3.2191
      last: 2027-01-01T15:49:21Z
  models:
    - model: claude-opus-5-6
      input: 49707
      output: 337299
      cache_read: 33722827
      cache_write: 1901047
      cost: 27.3031
    - model: claude-sonnet-5-6
      input: 138
      output: 75577
      cache_read: 7137798
      cache_write: 699693
      cost: 3.2191
  strategic:
    - kind: planner
      seconds: 374
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 40
          output: 45220
          cache_read: 6411937
          cache_write: 435690
          cost: 5.6725
    - kind: orchestrator
      seconds: 381
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 54
          output: 332
          cache_read: 2384058
          cache_write: 393632
          cost: 3.5559
        - model: claude-sonnet-5-6
          input: 40
          output: 223
          cache_read: 2490582
          cache_write: 222190
          cost: 1.4005
cost_of_delay:
  value: 206.31
  by: planner-S-1138
  at: 2027-01-01T02:21:36Z
forecast:
  duration: 2h38m
  delivery: 2027-01-01T16:38:00Z
  basis: "Its own forecast of 2h38m; 1st in the pull order with an in-progress limit of 2, with nothing ahead of it."
  by: flai
  at: 2027-01-01T13:37:04Z
finalized:
  by: orchestrator
  at: 2027-01-01T02:23:43Z
evidence:
  - criterion: "`thread_open` takes `needs_credential`, flai writes the mark in the first entry, and the delegate is not started for that thread"
    commit: 322af1c48d5cb0405de356804779fb6b07a0a50e
    files: [flai/internal/threads/threads.go, flai/internal/mcpserver/server.go, flai/internal/roles/conditions.go, flai/internal/serve/delegate.go]
    test: "TestAThreadOpenMarksTheThreadAsNeedingACredential and TestTheDelegateIsStartedForNoThreadThatIsTheOperators; close-out passed at 7bd6a29"
    by: agent-S-1138
    at: 2027-01-01T15:58:43Z
  - criterion: "The delegate can mark a thread that needs a credential, naming what is needed, and can leave one to the operator, because it is about the delegate itself or its class is off; neither decides anything"
    commit: 37d3407d961181e8a34a1a04232787c30a46015d
    files: [flai/internal/threads/leave.go, flai/cmd/thread_decide.go, flai/internal/mcpserver/thread_decide.go]
    test: "TestTheDelegateLeavesAThreadForEachReason and TestThreadDecideAndItsToolLeaveAThreadAlike; close-out passed at 7bd6a29"
    by: agent-S-1138
    at: 2027-01-01T15:58:43Z
  - criterion: No run is started again for a thread the delegate left, save one left for its class once the operator turns that class on
    commit: 322af1c48d5cb0405de356804779fb6b07a0a50e
    files: [flai/internal/serve/delegate.go, flai/internal/roles/conditions.go]
    test: "TestAThreadLeftForItsClassIsTakenOnceTheClassIsOn and TestTheDelegateIsStartedForNoThreadThatIsTheOperators; close-out passed at 7bd6a29"
    by: agent-S-1138
    at: 2027-01-01T15:58:43Z
  - criterion: A decision can say that its act is the operator's to carry out, and the thread then awaits the operator as something to do and no longer to decide
    commit: bac2ff448d0346c0143f17c2918f613cfea77284
    files: [flai/internal/threads/decide.go, flai/internal/threads/threads.go, flai/internal/inbox/inbox.go, flaiover/src/lib/components/Threads.svelte]
    test: "TestADecisionWithAnActAwaitsTheOperator, TestADecisionWhoseActWaitsAwaitsTheOperatorWithTheAct, and TestAResolveThatEndsTheWaitForAnActSendsTheStoryBack; close-out passed at 7bd6a29"
    by: agent-S-1138
    at: 2027-01-01T15:58:43Z
  - criterion: A thread marked for the operator alone is decided by the delegate while its class is on, and keeps its present meaning while the class or the host action is off
    commit: 9dd24aec0d0055e1e20fc3447b4d2a61dc153b8a
    files: [flai/internal/threads/decide.go, flai/internal/serve/confirm.go]
    test: "TestAThreadMarkedForTheOperatorAloneIsDecided; close-out passed at 7bd6a29"
    by: agent-S-1138
    at: 2027-01-01T15:58:43Z
  - criterion: "While the `delegate` host action is on, `flai serve` confirms nothing by timeout, whatever `confirm_after` says; with it off, the timeout works as before"
    commit: 23f71c88db12d755b0dcbfc08d8999640d6708db
    files: [flai/internal/serve/confirm.go]
    test: "TestNothingIsConfirmedByTimeoutWhileTheDelegateIsOn and TestTheConfirmerReadsTheTwoHostActions; close-out passed at 7bd6a29"
    by: agent-S-1138
    at: 2027-01-01T15:58:43Z
  - criterion: "`flai check` advises when `confirm_after` is set beside the delegate"
    commit: 23f71c88db12d755b0dcbfc08d8999640d6708db
    files: [flai/internal/check/hostchecks.go]
    test: "TestConfirmAfterBesideTheDelegateIsAdvised and TestScopedCheckLeavesOutConfirmAfter; close-out passed at 7bd6a29"
    by: agent-S-1138
    at: 2027-01-01T15:58:43Z
  - criterion: The conventions tell agents when a question needs a credential, with the ADR's definition, in the template and here
    commit: 9c8604386651bfc14911d2d4e7f29321c82261f9
    files: [template/root/design/conventions/work-management.md, design/conventions/work-management.md]
    test: "the template and markdown tiers of the close-out passed at 7bd6a29; the two files are equal above the marker"
    by: agent-S-1138
    at: 2027-01-01T15:58:43Z
---
# S-1138 A question that needs a credential goes to the operator, an act only they can carry out waits for them, and no timeout confirms while the delegate is on

## Goal

Keep credentials with the operator, and make sure nothing else waits for them unseen.

The delegate has no credentials. A question that needs one is marked, by the agent that asks or by the delegate. Spend and host changes are decided by the delegate, and only the act waits when nobody else can do it. The timeout that confirms unread stops while the delegate is on.

## Acceptance criteria

- [x] `thread_open` takes `needs_credential`, flai writes the mark in the first entry, and the delegate is not started for that thread
- [x] The delegate can mark a thread that needs a credential, naming what is needed, and can leave one to the operator, because it is about the delegate itself or its class is off; neither decides anything
- [x] No run is started again for a thread the delegate left, save one left for its class once the operator turns that class on
- [x] A decision can say that its act is the operator's to carry out, and the thread then awaits the operator as something to do and no longer to decide
- [x] A thread marked for the operator alone is decided by the delegate while its class is on, and keeps its present meaning while the class or the host action is off
- [x] While the `delegate` host action is on, `flai serve` confirms nothing by timeout, whatever `confirm_after` says; with it off, the timeout works as before
- [x] `flai check` advises when `confirm_after` is set beside the delegate
- [x] The conventions tell agents when a question needs a credential, with the ADR's definition, in the template and here

## Tasks
- T-4902 An agent that opens a thread can say that it needs a credential, and neither a decision nor the timeout then answers it
- T-4903 The delegate can leave a thread to the operator and say why, and a decision can name an act that only the operator can carry out
- T-4904 flai serve confirms nothing by timeout while the delegate is on, and flai check advises when confirm_after is set beside it
- T-4905 flai thread decide and thread_decide leave a thread, set the credentials mark, and name the operator's act
- T-4906 The inboxes and the orchestrator's pack keep a left thread with the operator, and show a decision's act as something to do
- T-4907 A thread's wait goes on while the operator still has to answer or to act, in flai stats and in the definition it prints
- T-4908 The dashboard shows on a thread that it needs a credential, that the delegate left it, or that an act is the operator's to do
- T-4909 flai serve starts the delegate for no thread that needs a credential or that it left, and starts the asking agent once an act is done
- T-4910 The role files tell the delegate how to leave a thread and name an act, and the orchestrator what its marks mean while the delegate is on
- T-4911 The conventions say when a question needs a credential, and the design and the guides say what stays with the operator while the delegate is on

## Notes

ADR-0433, sections 6, 7, and 8, settle how this works. Write what was built into the delegate's own subsection of `design/system/strategic-agents.md`, in place of the decision that stands there.

### Planning

Planned on 2027-01-01 by planner-S-1138.

- **After.** S-1136 writes what this one reads: `flai thread decide`, the decision entry, and the rules in the role file that hold the delegate back until the marks exist. This one also uses the delegate's host action and its condition from S-1134, and its classes from S-1135. S-1136 waits for both, so they need no entry of their own. ADR-0433 is on main.
- **Beside S-1137.** Neither reads what the other writes, so neither waits. Both change `decide.go`, the command, and the delegate's role file, so the second to land may have a conflict to settle. T-4910 says what to keep of the other's words.
- **Touches, all files and no folder.**
  - Declared: the first 16, kept. `check_roles.go` may turn out to need no change, since the advice needs the host's configuration, which `hostchecks.go` reads. T-4904 says to drop it then.
  - Design, from ADR-0433 sections 2, 6, 7, and 8: the leave and the act in `decide.go` and the two files that say who was answered, the MCP tool, the condition and the delegate's launcher, and `hostchecks.go`, with their tests.
  - Layout, found by reading every place that works out whom a thread awaits: `inbox.go`, `people.go`, `strategic.go`, `agents_activity.go`, `thread_sendback.go`, and `metrics/waiting.go`, with their tests.
  - Layout, for the words on the timeout and the marks: `manifest/settings.go`, which the settings page prints, `flai check`'s help, the README of the role files here and in the template, and the orchestrator's role file with the test of its start prompt.
  - Layout, for the page: `Threads.svelte`, its test, and its examples, since it would draw a leave as a plain reply.
  - Co-change, from `flai touches suggest`: `docs/users/flai.md` (48%), `docs/users/flai-reference.md` (23%), `docs/operators/index.md` (18%), `design/system/flaiover-dashboard.md` (12%), `docs/users/flaiover.md` (11%), `design/adrs/README.md` (10%), `folder.go` (7%), and the convention `strategic-agents.md` here and in the template (5%).
  - Left out of it: `workflow.md`, `agent-narrative.md`, and `harness.go`, which say nothing this story changes; `manifest.go`, since no setting is added; `design/issues/summary.md`; and `template/template.yaml`, which a release changes.
  - One file no touch can name yet: the ADR T-4907 writes. `flai task done` adds it, so the story keeps no folder for it.
- **Forecast, 2h38m.** As `flai forecast` gives it for 8 criteria and 72 touches. It was 48m for the 16 touches declared. It stands: the four stories that built the marks and the timeout this one changes, S-0893, S-0498, S-0502, and S-1075, took from 47m to 1h56m each, and this one changes parts of all four.
- **Delivery, 2027-01-03T07:09Z.** As `flai forecast` gives it, 33rd in the pull order, behind S-1136. flai plays it out again after each acceptance.
- **Cost of delay, 206.31 USD a week.** As `flai cod` works it out: this story's 2h38m of the 15h19m its epic's ten open stories are forecast at, times the epic's 1,200. The input, 8h lost each week, is the operator's, on E-0046. It was 71.20 before the touches were planned, and moves again as the other stories are.
- **What can go wrong.** This project sets `confirm_after: 48h`. Once the operator turns the delegate on, a thread it leaves waits for them with no end, where the timeout would have confirmed it. The reminder of ADR-0205 still reaches them. S-1140 adds the list that shows these threads in one place.
- 2027-01-01T16:07:46Z: moved to validate: approved by orchestrator at 2027-01-01T16:06:42Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 7bd6a29f482e9e27c8b20f30800e01c0e9bd61f9
- Lane: S-1138-20270101T160747Z
- Enqueued verified: 7bd6a29f482e9e27c8b20f30800e01c0e9bd61f9
- At: 2027-01-01T16:15:01Z

Verdict: accept, all eight criteria met with two minor documentation notes; verified commit 7bd6a29f482e9e27c8b20f30800e01c0e9bd61f9

- 1: flai/internal/threads/threads.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/folder.go, flai/internal/roles/conditions.go, flai/internal/serve/delegate.go, flai/cmd/thread.go
- 2: flai/internal/threads/leave.go, flai/internal/threads/decide.go, flai/internal/mcpserver/thread_decide.go, flai/cmd/thread_decide.go, flai/internal/roles/baseline/delegate.md, template/root/design/workflows/roles/delegate.md, design/workflows/roles/delegate.md
- 3: flai/internal/serve/delegate.go, flai/internal/roles/conditions.go, flai/internal/threads/leave.go
- 4: flai/internal/threads/decide.go, flai/internal/threads/threads.go, flai/internal/threads/owner.go, flai/internal/threads/answered.go, flai/internal/inbox/inbox.go, flai/internal/inbox/threadevents.go, flai/internal/hostapi/people.go, flai/internal/metrics/waiting.go, flaiover/src/lib/components/Threads.svelte, flai/internal/serve/agents_activity.go, flai/internal/serve/agents_restart.go, flai/internal/serve/thread_sendback.go, flai/internal/serve/role_events.go
- 5: flai/internal/threads/decide.go, flai/internal/roles/baseline/delegate.md
- 6: flai/internal/serve/confirm.go
- 7: flai/internal/check/hostchecks.go, flai/internal/check/scope.go, flai/internal/check/check.go, flai/cmd/check.go
- 8: design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md
