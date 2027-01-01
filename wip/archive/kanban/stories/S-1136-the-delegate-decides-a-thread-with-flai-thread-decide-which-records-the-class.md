---
id: S-1136
type: story
nature: feature
title: The delegate decides a thread with flai thread decide, which records the class, the choice, the reason, and the source as its own
status: done
parent: E-0046
owner: alex
created: 2027-01-01T01:44:54Z
updated: 2027-01-01T13:37:02Z
transitions:
  - to: ready
    at: 2027-01-01T02:59:19Z
    by: alex
  - to: in-progress
    at: 2027-01-01T10:25:33Z
    by: agent-S-1136
  - to: review
    at: 2027-01-01T13:25:40Z
    by: agent-S-1136
  - to: validate
    at: 2027-01-01T13:30:13Z
    by: flai
  - to: done
    at: 2027-01-01T13:37:02Z
    by: orchestrator
tags: [cli, dashboard, template]
topics: [orchestration, threads, mcp, roles]
touches: [flai/internal/roles/baseline/delegate.md, template/root/design/workflows/roles/delegate.md, design/workflows/roles/delegate.md, flai/cmd/thread.go, flai/cmd/thread_decide.go, flai/internal/threads/threads.go, flai/internal/threads/owner.go, flai/internal/threads/answered.go, flai/internal/threads/decide.go, flai/internal/mcpserver/server.go, flai/internal/guard/guard_rules.go, flai/internal/guard/roles.go, flai/internal/inbox/threadevents.go, design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flai.md, flai/internal/secretshape/secretshape.go, flai/internal/secretshape/secretshape_test.go, flai/internal/digest/secret.go, flai/internal/digest/secret_test.go, flai/internal/digest/digest.go, flai/internal/digest/seed.go, flai/internal/digest/onanswer.go, flai/internal/threads/threads_test.go, design/issues/I-0616-a-thread-entry-whose-text-holds-a-line-like-an-entry-heading-is-read-back-as.md, design/issues/summary.md, flai/internal/threads/decide_test.go, flai/internal/inbox/inbox.go, flai/internal/inbox/inbox_test.go, flai/internal/inbox/threadevents_test.go, flai/internal/context/strategic.go, flai/internal/context/strategic_test.go, flai/internal/hostapi/people.go, flai/internal/hostapi/people_test.go, flai/internal/digest/answer.go, flai/internal/digest/answer_test.go, flai/internal/serve/agents_activity.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/thread_sendback.go, flai/internal/serve/thread_sendback_test.go, flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/cmd/thread_decide_test.go, flai/internal/mcpserver/thread_decide.go, flai/internal/mcpserver/thread_decide_test.go, flai/internal/mcpserver/folder.go, docs/users/flai-reference.md, flai/internal/guard/decides.go, flai/internal/guard/decides_test.go, flai/internal/guard/call.go, flai/internal/guard/delegate_test.go, flai/cmd/guard.go, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/baseline_test.go, flaiover/src/lib/components/Threads.svelte, flaiover/src/lib/components/Threads.svelte.test.ts, design/components/flaiover/src/lib/components/Threads.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md, docs/operators/index.md, template/CHANGELOG.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, flai/cmd/issue.go, flai/internal/digest/kept.go, flai/internal/ask/ask.go, flai/internal/ask/ask_test.go, flai/internal/threads/permission_test.go, flai/internal/serve/plancandidates.go, flai/internal/serve/remind.go, flai/internal/serve/remind_test.go, docs/operators/settings.md, flai/cmd/mcp_http.go, flai/internal/mcpserver/folder_test.go, flai/internal/mcpserver/server_test.go, flai/cmd/guard_decides_test.go, flai/cmd/guard_roles_test.go, flai/cmd/role_test.go, flai/internal/guard/guard.go, flai/internal/guard/thread_test.go, flai/internal/roles/conditions.go, flai/internal/roles/conditions_test.go, design/issues/I-0631-the-mcp-test-tool-fails-the-delegate-s-guard-test-since-the-tests-inherit.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/issues/I-0632-testaskasksforachecksrun-fails-on-a-loaded-host-since-flai-serve-s-stand-in-has.md, flai/cmd/serve_actions_test.go, flai/cmd/thread_test.go, flai/internal/hostapi/writes_actions.go, flai/internal/serve/agents_start.go, flai/internal/serve/quoted_output_test.go, flaiover/src/lib/components/RolePage.svelte.test.ts, flaiover/src/lib/roles.test.ts, flaiover/src/lib/roles.ts]
after: [S-1134, S-1135]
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
  seconds: 10832
  priced_by: harness
  turns:
    - day: 2027-01-01
      test_runs: 7
      work: 106
  subagents:
    - type: general-purpose
      runs: 4
      calls: 66
      cost: 10.2432
      last: 2027-01-01T10:53:20Z
    - type: verifier
      runs: 4
      calls: 49
      cost: 2.6626
      last: 2027-01-01T13:17:45Z
  models:
    - model: claude-opus-5-6
      input: 57853
      output: 313194
      cache_read: 32962738
      cache_write: 2802586
      cost: 30.7541
    - model: claude-sonnet-5-6
      input: 108
      output: 65358
      cache_read: 5934104
      cache_write: 566147
      cost: 2.6626
  strategic:
    - kind: planner
      seconds: 578
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 78
          output: 66820
          cache_read: 8304290
          cache_write: 478457
          cost: 6.8253
    - kind: orchestrator
      seconds: 441
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 79
          output: 477
          cache_read: 3268604
          cache_write: 667460
          cost: 5.0335
        - model: claude-sonnet-5-6
          input: 22
          output: 118
          cache_read: 1440004
          cache_write: 223701
          cost: 0.8635
cost_of_delay:
  value: 234.36
  by: planner-S-1136
  at: 2027-01-01T02:14:35Z
forecast:
  duration: 2h38m
  delivery: 2027-01-01T13:22:00Z
  basis: "Its own forecast of 2h38m; 1st in the pull order with an in-progress limit of 2, with nothing ahead of it."
  by: flai
  at: 2027-01-01T10:25:11Z
finalized:
  by: orchestrator
  at: 2027-01-01T02:16:12Z
evidence:
  - criterion: "`flai thread decide` and the MCP tool `thread_decide` confirm a recommendation, overrule one, or answer a thread that has none"
    commit: c0b5edd7b38076467ae99975fcb68d9991893ea8
    files: [flai/internal/threads/decide.go, flai/cmd/thread_decide.go, flai/internal/mcpserver/thread_decide.go]
    test: TestThreadDecideAndItsToolWriteTheSameDecision, TestTheDelegateConfirmsARecommendation, TestTheDelegateOverrulesARecommendationOrAnswersWithNone
    by: agent-S-1136
    at: 2027-01-01T13:25:37Z
  - criterion: "The entry's heading reads `delegate (decision)`, its paragraphs give the verdict, the class, the choice, the options passed over, the reason, and the source, and the operator's name is on none of it"
    commit: c0b5edd7b38076467ae99975fcb68d9991893ea8
    files: [flai/internal/threads/decide.go, flai/internal/threads/threads.go, flaiover/src/lib/components/Threads.svelte]
    test: TestTheDelegateConfirmsARecommendation, TestTheDelegateOverrulesARecommendationOrAnswersWithNone, TestThreadDecideAndItsToolWriteTheSameDecision
    by: agent-S-1136
    at: 2027-01-01T13:25:37Z
  - criterion: "A decision ends the thread's wait and starts the agent that asked again; an entry by an author named `delegate` that flai did not write as a decision does neither"
    commit: c0b5edd7b38076467ae99975fcb68d9991893ea8
    files: [flai/internal/threads/threads.go, flai/internal/threads/answered.go, flai/internal/threads/owner.go, flai/internal/inbox/inbox.go, flai/internal/serve/agents_activity.go, flai/internal/serve/agents_restart.go, flai/internal/serve/thread_sendback.go]
    test: TestADecisionStartsTheAgentThatAskedOnce, TestAnUnmarkedDelegateEntryStartsNobody
    by: agent-S-1136
    at: 2027-01-01T13:25:37Z
  - criterion: "flai refuses a decision by any session but one `flai serve` started as the delegate, on a thread the delegate opened, on a thread the operator answered since the question was last asked, and when a class it names is off"
    commit: c0b5edd7b38076467ae99975fcb68d9991893ea8
    files: [flai/internal/threads/decide.go, flai/internal/mcpserver/thread_decide.go, flai/internal/guard/decides.go, flai/cmd/mcp_http.go]
    test: TestThreadDecideRefusesEverySessionButTheDelegates, TestAThreadTheDelegateDoesNotDecide, TestTheOperatorsAnswerIsNotDecidedOver, TestThreadDecideRefusesWhatItCannotRecord
    by: agent-S-1136
    at: 2027-01-01T13:25:37Z
  - criterion: "flai sets the class itself on a thread that asks for a waiver (`waivers`) and on a permission prompt (`protected_paths`), and refuses another class there"
    commit: c0b5edd7b38076467ae99975fcb68d9991893ea8
    files: [flai/internal/threads/decide.go]
    test: TestTheClassesOfADecision
    by: agent-S-1136
    at: 2027-01-01T13:25:37Z
  - criterion: flai refuses a source that does not exist, and a decision with no source says so in the entry
    commit: c0b5edd7b38076467ae99975fcb68d9991893ea8
    files: [flai/internal/threads/decide.go]
    test: TestThreadDecideRefusesWhatItCannotRecord, TestTheDelegateOverrulesARecommendationOrAnswersWithNone
    by: agent-S-1136
    at: 2027-01-01T13:25:37Z
  - criterion: flai refuses a decision whose text has a secret's shape, and names the rule and never the text
    commit: c0b5edd7b38076467ae99975fcb68d9991893ea8
    files: [flai/internal/secretshape/secretshape.go, flai/internal/threads/decide.go, flai/internal/threads/threads.go]
    test: TestADecisionWithASecretsShapeIsRefused, TestThreadDecideRefusesWhatItCannotRecord
    by: agent-S-1136
    at: 2027-01-01T13:25:37Z
  - criterion: "`flai thread confirm` stays refused to every session `flai serve` starts"
    commit: c0b5edd7b38076467ae99975fcb68d9991893ea8
    files: [flai/internal/guard/decides.go, flai/internal/roles/conditions.go]
    test: TestNoSessionFlaiServeStartsConfirmsARecommendation, TestGuardKeepsDecidingToTheDelegateAndConfirmingToTheOperator
    by: agent-S-1136
    at: 2027-01-01T13:25:37Z
---
# S-1136 The delegate decides a thread with flai thread decide, which records the class, the choice, the reason, and the source as its own

## Goal

Let the delegate answer a thread in the operator's place, in a way that always shows that it was the delegate.

One command makes every decision, so flai can check the class, the source, and who asks in one place. The agent that asked goes on as if the operator had answered.

## Acceptance criteria

- [x] `flai thread decide` and the MCP tool `thread_decide` confirm a recommendation, overrule one, or answer a thread that has none
- [x] The entry's heading reads `delegate (decision)`, its paragraphs give the verdict, the class, the choice, the options passed over, the reason, and the source, and the operator's name is on none of it
- [x] A decision ends the thread's wait and starts the agent that asked again; an entry by an author named `delegate` that flai did not write as a decision does neither
- [x] flai refuses a decision by any session but one `flai serve` started as the delegate, on a thread the delegate opened, on a thread the operator answered since the question was last asked, and when a class it names is off
- [x] flai sets the class itself on a thread that asks for a waiver (`waivers`) and on a permission prompt (`protected_paths`), and refuses another class there
- [x] flai refuses a source that does not exist, and a decision with no source says so in the entry
- [x] flai refuses a decision whose text has a secret's shape, and names the rule and never the text
- [x] `flai thread confirm` stays refused to every session `flai serve` starts

## Tasks
- T-4884 flai's check for the shape of a secret is a package of its own, so that a thread's decision can use it as the digest does
- T-4885 No thread entry's text or author name can be read back as another entry, or as a mark flai did not write
- T-4886 The threads package writes and reads a decision of the delegate's, sets or checks its classes, and refuses one it may not make
- T-4887 The inboxes, the orchestrator's pack, and the digest take a decided thread as answered and no longer awaiting the operator
- T-4888 flai serve starts the agent that asked on a decision, and sends a story in review back on one, as it does on the operator's reply
- T-4889 flai thread decide and the MCP tool thread_decide confirm, overrule, or answer, in a session flai serve started as the delegate and no other
- T-4890 The dashboard marks a decision on a thread as the delegate's, apart from the operator's own entries and from a recommendation
- T-4891 The delegate's role file grants thread decide and tells it how to decide, and flai guard keeps deciding to the delegate and confirming to the operator
- T-4892 The design, the guides, and the conventions say how the delegate decides a thread, and that a decision is the answer an agent works on

## Notes

ADR-0433, section 5, settles how this works. Write what was built into the delegate's own subsection of `design/system/strategic-agents.md`, in place of the decision that stands there.

### Planning

Planned on 2027-01-01 by planner-S-1136. The plan's thread is TH-1836, where the orchestrator approved it and asked for two additions, made the same day:

- T-4891 tells the delegate to leave a thread whose pending recommendation is marked for the operator alone.
- The Notes of S-1137 name the decision that must not send a story back.

What the plan rests on:

- **After.** Both stories write what this one reads. ADR-0433 is on main.
  - S-1134 writes the delegate's role file, its role in the guard, and the run that `flai serve` starts, in which the decision is made.
  - S-1135 writes the list of the nine classes in the manifest and the method that says whether one is on, which the decision checks.
- **Touches, all files and no folder.**
  - Declared: the first 16, kept. `threadevents.go`, `guard/roles.go`, and `guard_rules.go` may turn out to need no change, and are dropped then.
  - Design, from ADR-0433 sections 5 and 6: `decide.go` and the command with their tests, the MCP tool in a file of its own, and the secret's shape. That check is in the digest's package, which imports the threads package, so it moves to `flai/internal/secretshape`.
  - Layout, found by reading every place that works out whom a thread awaits or what answered it: `inbox.go`, `strategic.go`, `people.go`, `digest/answer.go`, `agents_activity.go`, `thread_sendback.go`, `sendback.go`, and `harness.go`, with their tests. Each goes by the last author's name.
  - Layout, for who may decide: `call.go`, `decides.go`, `delegate_test.go`, `cmd/guard.go`, `mcp_judge_test.go`, and `roles.go` with its tests.
  - Layout, for the page: `Threads.svelte`, its test, and its examples, since the mark is read off the heading and the page would not show it.
  - Issue: I-0616, whose defect would let any entry forge a decision. T-4885 closes it.
  - Co-change, from `flai touches suggest`: `docs/operators/index.md` (22%), `docs/users/flai-reference.md` (21%), `design/system/flaiover-dashboard.md` (15%), `docs/users/flaiover.md` (14%), `template/CHANGELOG.md` (12%), `folder.go` (8%), and the two conventions here and in the template (4% to 5%).
  - Left out of it: `docs/operators/settings.md` and `project-manifest.md`, since no setting is added; `workflow.md`; `design/adrs/README.md`, since ADR-0433 is written; `server_test.go`, since the tool has a test file of its own; and `template/template.yaml`, which a release changes.
- **Left as it is.** `flai/internal/metrics/waiting.go` ends a thread's wait at a decision already. I-0617, a confirmation that takes the newest recommendation and not the one read, stays open: a decision names the recommendation it confirmed, so the thread shows it.
- **Forecast, 2h38m.** As `flai forecast` gives it for 8 criteria and 72 touches. It stands: the five stories that changed how a thread is answered took from 1h10m to 3h37m, 2h21m on average, and this one adds a rule in the guard and the check on role files. The two additions change no touch.
- **Delivery, 2027-01-03T02:51Z.** As `flai forecast` gives it, 31st in the pull order, behind S-1135. flai plays it out again after each acceptance.
- **Cost of delay, 234.36 USD a week.** As `flai cod` works it out: this story's 2h38m of the 13h29m its epic's ten open stories are forecast at, times the epic's 1,200. The input, 8h lost each week, is the operator's, on E-0046. It was 282.14 until S-1137 was planned, whose longer forecast takes a larger share, and it moves again as the other stories are planned.
- **What can go wrong.** Between this story and S-1137 the delegate decides no permission prompt and waives nothing, and the operator answers those as today. S-1138 adds the marks for a credential and for leaving a thread, and lets the delegate decide a thread marked for the operator alone. Until then the role file tells the delegate to leave such a thread and to log why.
- 2027-01-01T13:30:13Z: moved to validate: approved by orchestrator at 2027-01-01T13:29:20Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: c0b5edd7b38076467ae99975fcb68d9991893ea8
- Lane: S-1136-20270101T133014Z
- Enqueued verified: c0b5edd7b38076467ae99975fcb68d9991893ea8
- At: 2027-01-01T13:37:02Z

Verdict: the verifier found criteria 1, 2, and 4 to 8 met, and criterion 3 met if "the thread's wait" means whom the thread awaits, but not if it also means the wait flai stats measures; the orchestrator reads it in the first sense, as ADR-0433 section 5 ("the thread stops awaiting the operator") and the approved plan (T-4887 leaves flai/internal/metrics/waiting.go as it is) do, and so judges it met, with the statistic as a follow-up. The close-out passed at c0b5edd7b380.

- 1: flai/internal/threads/decide.go, flai/cmd/thread_decide.go, flai/cmd/thread.go, flai/internal/mcpserver/thread_decide.go, flai/internal/mcpserver/server.go, flai/cmd/thread_decide_test.go
- 2: flai/internal/threads/decide.go, flai/internal/threads/threads.go, flaiover/src/lib/components/Threads.svelte, flai/internal/threads/decide_test.go
- 3: flai/internal/threads/decide.go, flai/internal/threads/threads.go, flai/internal/threads/answered.go, flai/internal/threads/owner.go, flai/internal/inbox/inbox.go, flai/internal/inbox/threadevents.go, flai/internal/context/strategic.go, flai/internal/hostapi/people.go, flai/internal/serve/agents_activity.go, flai/internal/serve/agents_restart.go, flai/internal/serve/thread_sendback.go, flai/internal/serve/agents_restart_test.go
- 4: flai/internal/mcpserver/thread_decide.go, flai/internal/threads/decide.go, flai/internal/guard/decides.go, flai/cmd/mcp_http.go, flai/internal/threads/decide_test.go, flai/cmd/thread_decide_test.go
- 5: flai/internal/threads/decide.go, flai/internal/threads/decide_test.go
- 6: flai/internal/threads/decide.go, flai/internal/threads/threads.go, flai/internal/threads/decide_test.go
- 7: flai/internal/secretshape/secretshape.go, flai/internal/threads/decide.go, flai/internal/threads/decide_test.go
- 8: flai/internal/guard/decides.go, flai/internal/guard/call.go, flai/internal/roles/conditions.go, flai/internal/threads/threads.go, flai/cmd/guard_decides_test.go, flai/internal/guard/decides_test.go
