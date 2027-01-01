---
id: S-1138
type: story
nature: feature
title: A question that needs a credential goes to the operator, an act only they can carry out waits for them, and no timeout confirms while the delegate is on
status: in-progress
parent: E-0046
owner: alex
created: 2027-01-01T01:44:56Z
updated: 2027-01-01T13:37:23Z
transitions:
  - to: ready
    at: 2027-01-01T02:59:52Z
    by: alex
  - to: in-progress
    at: 2027-01-01T13:37:23Z
    by: agent-S-1138
tags: [cli, dashboard, template]
topics: [threads, orchestration, permissions, mcp, roles, metrics]
touches: [flai/internal/roles/baseline/delegate.md, template/root/design/workflows/roles/delegate.md, design/workflows/roles/delegate.md, flai/cmd/thread.go, flai/cmd/thread_decide.go, flai/internal/threads/threads.go, flai/internal/mcpserver/server.go, flai/internal/serve/confirm.go, flai/internal/check/check_roles.go, design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/system/strategic-agents.md, design/system/flai-cli.md, design/system/project-manifest.md, docs/operators/settings.md, template/CHANGELOG.md, flai/internal/threads/threads_test.go, flai/internal/threads/decide.go, flai/internal/threads/decide_test.go, flai/internal/threads/answered.go, flai/internal/threads/answered_test.go, flai/internal/threads/owner.go, flai/internal/threads/owner_test.go, flai/cmd/thread_test.go, flai/cmd/thread_decide_test.go, flai/internal/mcpserver/folder.go, flai/internal/mcpserver/server_test.go, flai/internal/mcpserver/thread_decide.go, flai/internal/mcpserver/thread_decide_test.go, docs/users/flai-reference.md, flai/internal/serve/confirm_test.go, flai/internal/serve/orchestrate_confirm_test.go, flai/internal/check/hostchecks.go, flai/internal/check/hostchecks_test.go, flai/cmd/check.go, flai/internal/manifest/settings.go, flai/internal/manifest/settings_test.go, flai/internal/inbox/inbox.go, flai/internal/inbox/inbox_test.go, flai/internal/inbox/threadevents_test.go, flai/internal/hostapi/people.go, flai/internal/hostapi/people_test.go, flai/internal/context/strategic.go, flai/internal/context/strategic_test.go, flai/internal/metrics/waiting.go, flai/internal/metrics/waiting_test.go, design/system/metrics.md, design/adrs/README.md, flaiover/src/lib/components/Threads.svelte, flaiover/src/lib/components/Threads.svelte.test.ts, design/components/flaiover/src/lib/components/Threads.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md, flai/internal/roles/conditions.go, flai/internal/roles/conditions_test.go, flai/internal/serve/delegate.go, flai/internal/serve/delegate_test.go, flai/internal/serve/agents_activity.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/thread_sendback.go, flai/internal/serve/thread_sendback_test.go, flai/internal/roles/baseline/orchestrator.md, template/root/design/workflows/roles/orchestrator.md, design/workflows/roles/orchestrator.md, flai/internal/roles/baseline_test.go, flai/internal/harness/harness_test.go, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, docs/users/flai.md, docs/operators/index.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md]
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
  source: sum
  seconds: 0
  models: []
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
      seconds: 176
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 40
          output: 268
          cache_read: 1781285
          cache_write: 279928
          cost: 2.6385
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
---
# S-1138 A question that needs a credential goes to the operator, an act only they can carry out waits for them, and no timeout confirms while the delegate is on

## Goal

Keep credentials with the operator, and make sure nothing else waits for them unseen.

The delegate has no credentials. A question that needs one is marked, by the agent that asks or by the delegate. Spend and host changes are decided by the delegate, and only the act waits when nobody else can do it. The timeout that confirms unread stops while the delegate is on.

## Acceptance criteria

- [ ] `thread_open` takes `needs_credential`, flai writes the mark in the first entry, and the delegate is not started for that thread
- [ ] The delegate can mark a thread that needs a credential, naming what is needed, and can leave one to the operator, because it is about the delegate itself or its class is off; neither decides anything
- [ ] No run is started again for a thread the delegate left, save one left for its class once the operator turns that class on
- [ ] A decision can say that its act is the operator's to carry out, and the thread then awaits the operator as something to do and no longer to decide
- [ ] A thread marked for the operator alone is decided by the delegate while its class is on, and keeps its present meaning while the class or the host action is off
- [ ] While the `delegate` host action is on, `flai serve` confirms nothing by timeout, whatever `confirm_after` says; with it off, the timeout works as before
- [ ] `flai check` advises when `confirm_after` is set beside the delegate
- [ ] The conventions tell agents when a question needs a credential, with the ADR's definition, in the template and here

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
