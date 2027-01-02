---
id: S-1140
type: story
nature: feature
title: flai ledger lists what needs the operator, what was decided for them, and what is done, and flai thread overrule reverses a decision
status: done
parent: E-0046
owner: alex
created: 2027-01-01T01:44:58Z
updated: 2027-01-02T06:32:36Z
transitions:
  - to: ready
    at: 2027-01-01T03:00:18Z
    by: alex
  - to: in-progress
    at: 2027-01-02T01:23:19Z
    by: agent-S-1140
  - to: review
    at: 2027-01-02T06:19:23Z
    by: agent-S-1140
  - to: validate
    at: 2027-01-02T06:24:58Z
    by: flai
  - to: done
    at: 2027-01-02T06:32:36Z
    by: orchestrator
tags: [cli, dashboard, template]
topics: [threads, orchestration, roles, permissions, digest]
touches: [flai/internal/roles/baseline/delegate.md, template/root/design/workflows/roles/delegate.md, design/workflows/roles/delegate.md, flai/cmd/ledger.go, flai/cmd/thread_overrule.go, flai/internal/ledger/ledger.go, flai/internal/threads/threads.go, flai/internal/sendback/sendback.go, flai/internal/hostapi/reads.go, flai/internal/guard/guard_rules.go, design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flai.md, flai/internal/threads/overrule.go, flai/internal/threads/overrule_test.go, flai/internal/threads/threads_test.go, flai/internal/threads/decide.go, flai/internal/sendback/sendback_test.go, flai/internal/serve/thread_sendback.go, flai/internal/serve/thread_sendback_test.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/replan_test.go, flai/internal/ask/ask.go, flai/internal/ask/ask_test.go, flai/internal/digest/answer.go, flai/internal/digest/answer_test.go, flai/internal/digest/onanswer_test.go, flai/internal/overrule/overrule.go, flai/internal/overrule/overrule_test.go, flai/internal/overrule/draft.go, flai/internal/overrule/draft_test.go, flai/internal/preferences/preferences.go, flai/internal/preferences/preferences_test.go, flai/internal/agreement/agreement_test.go, flai/internal/roles/conditions.go, flai/internal/roles/conditions_test.go, flai/internal/serve/delegate.go, flai/internal/serve/delegate_test.go, flai/internal/roles/baseline_test.go, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, flai/internal/ledger/ledger_test.go, flai/internal/ledger/card.go, flai/internal/ledger/card_test.go, flai/internal/hostapi/ledger.go, flai/internal/hostapi/ledger_test.go, flai/internal/hostapi/reads_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/serve/serve.go, flai/internal/guard/guard_tables.go, flaiover/src/lib/server/agent.ts, design/system/workflow.md, docs/operators/index.md, template/CHANGELOG.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, flai/internal/guard/decides.go, flai/internal/guard/decides_test.go, flai/internal/guard/preferences.go, flai/internal/guard/preferences_test.go, flai/internal/guard/delegate_test.go, flai/cmd/guard.go, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, docs/users/flai-reference.md, flai/cmd/ledger_test.go, flai/cmd/thread_overrule_test.go, flai/cmd/thread.go, flai/cmd/root.go, docs/operators/settings.md, flai/internal/serve/lane_land.go, flai/internal/digest/onanswer.go, flai/internal/digest/seed.go, flai/domains.yaml, flai/cmd/guard_decides_test.go, flai/internal/serve/operator_text_test.go, flai/internal/hostapi/writes_actions.go, flai/internal/guard/guard.go, design/system/code-domains.md, flai/internal/serve/agents_restart.go, flai/internal/workitem/awaiting.go]
after: [S-1136, S-1139, S-1137, S-1138]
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
  seconds: 17795
  priced_by: harness
  turns:
    - day: 2027-01-02
      test_runs: 1
      work: 83
  subagents:
    - type: general-purpose
      runs: 11
      calls: 239
      cost: 47.2633
      last: 2027-01-02T05:20:46Z
    - type: verifier
      runs: 3
      calls: 33
      cost: 2.4273
      last: 2027-01-02T06:10:49Z
  models:
    - model: claude-opus-5-6
      input: 6145
      output: 656332
      cache_read: 57729697
      cache_write: 7338795
      cost: 64.2199
    - model: claude-sonnet-5-6
      input: 74
      output: 60974
      cache_read: 4333157
      cache_write: 553621
      cost: 2.4273
  strategic:
    - kind: planner
      seconds: 639
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 158
          output: 63729
          cache_read: 10233405
          cache_write: 227771
          cost: 0.6779
        - model: claude-opus-5-6
          input: 66
          output: 51879
          cache_read: 7036069
          cache_write: 307748
          cost: 4.907
    - kind: orchestrator
      seconds: 443
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 61
          output: 443
          cache_read: 2700146
          cache_write: 442614
          cost: 4.0219
        - model: claude-sonnet-5-6
          input: 29
          output: 147
          cache_read: 2345020
          cache_write: 309026
          cost: 1.2885
cost_of_delay:
  value: 182.8
  by: planner-S-1140
  at: 2027-01-01T02:39:03Z
forecast:
  duration: 2h50m
  delivery: 2027-01-02T05:03:00Z
  basis: "Its own forecast of 2h50m; 1st in the pull order with an in-progress limit of 2, with nothing ahead of it."
  by: flai
  at: 2027-01-02T01:22:51Z
finalized:
  by: orchestrator
  at: 2027-01-01T02:40:57Z
evidence:
  - criterion: "`flai ledger` prints the three lists of the ADR's section 10, and `--json` gives each line's fixed fields and its card"
    commit: d5265ebcce0a632ee5ca13e13f8f326013fd05dd
    files: [flai/cmd/ledger.go, flai/internal/ledger/ledger.go, flai/internal/ledger/card.go]
    test: TestLedgerPrintsTheThreeLists, TestLedgerAsJSONHasEachLineWithItsCard, TestALineAndItsCardAsJSON
    by: agent-S-1140
    at: 2027-01-02T06:19:12Z
  - criterion: "A thread the delegate could not decide, or failed to decide, is under `Needs you` with the reason"
    commit: d5265ebcce0a632ee5ca13e13f8f326013fd05dd
    files: [flai/internal/ledger/ledger.go, flai/internal/serve/delegate.go]
    test: TestAThreadNeedsTheOperatorForOneReason, TestTheThreadsARunLeftUndecidedAreReadWithWhy
    by: agent-S-1140
    at: 2027-01-02T06:19:12Z
  - criterion: "`flai thread overrule` writes the operator's answer, marked as an overrule and naming the decision, and only the operator can run it"
    commit: d5265ebcce0a632ee5ca13e13f8f326013fd05dd
    files: [flai/cmd/thread_overrule.go, flai/internal/threads/overrule.go, flai/internal/guard/decides.go]
    test: TestTheOperatorOverrulesADecision, TestThreadOverruleIsTheOperatorsAlone, TestNoSessionFlaiServeStartsOverrulesADecision
    by: agent-S-1140
    at: 2027-01-02T06:19:12Z
  - criterion: "An overrule on an item that waits or is in progress reopens the thread and starts its agent again; on a story in review or validating it also sends the story back with the reason"
    commit: d5265ebcce0a632ee5ca13e13f8f326013fd05dd
    files: [flai/internal/overrule/overrule.go, flai/internal/sendback/sendback.go, flai/internal/serve/thread_sendback.go, flai/internal/serve/lane_land.go]
    test: TestWhatFollowsByTheStateOfTheItem, TestEachOverruleOnAStoryInProgressStartsItsAgentOnce, TestAStorySentBackOnAnOverruleGetsItsAgentOnce
    by: agent-S-1140
    at: 2027-01-02T06:19:12Z
  - criterion: An overrule on an item that is done is written on its thread, which stays resolved, and makes a draft remediation story that quotes the decision and the overrule
    commit: d5265ebcce0a632ee5ca13e13f8f326013fd05dd
    files: [flai/internal/overrule/draft.go, flai/internal/overrule/overrule.go, flai/internal/threads/overrule.go]
    test: TestAnOverruleOnAFinishedItemLeavesTheThreadResolved, TestTheDraftOfEachItem
    by: agent-S-1140
    at: 2027-01-02T06:19:12Z
  - criterion: "An overruled waiver is removed unless the item is done, and an overruled `allow` names the files written under it; an overruled agreement to an acceptance is withdrawn"
    commit: d5265ebcce0a632ee5ca13e13f8f326013fd05dd
    files: [flai/internal/overrule/overrule.go, flai/internal/ask/ask.go]
    test: TestAWaiverIsTakenBack, TestAnAllowedWriteIsNamed, TestAnAgreementFalls, TestAnOverruleAnswersTheSameWriteInTheDecisionsPlace
    by: agent-S-1140
    at: 2027-01-02T06:19:12Z
  - criterion: An overrule on a cancelled item is written on its thread and does nothing more, and one on a document's thread reopens it and makes a draft story for the change
    commit: d5265ebcce0a632ee5ca13e13f8f326013fd05dd
    files: [flai/internal/overrule/overrule.go, flai/internal/overrule/draft.go, flai/internal/threads/overrule.go]
    test: TestWhatFollowsByTheStateOfTheItem, TestAnOverruleOnADocumentsThreadOpensIt
    by: agent-S-1140
    at: 2027-01-02T06:19:12Z
  - criterion: "An overrule can carry a preference in the operator's words, which is written as `stated`; without one, the delegate is started to infer it"
    commit: d5265ebcce0a632ee5ca13e13f8f326013fd05dd
    files: [flai/internal/overrule/overrule.go, flai/internal/preferences/preferences.go, flai/internal/roles/conditions.go, flai/internal/serve/delegate.go]
    test: TestThePreferenceOfAnOverrule, TestAnOverruleWithNoPreferenceStartsTheDelegateOnce
    by: agent-S-1140
    at: 2027-01-02T06:19:12Z
  - criterion: The ledger lists each preference the delegate inferred in the last 30 days, and the operator can strike it from there
    commit: d5265ebcce0a632ee5ca13e13f8f326013fd05dd
    files: [flai/internal/ledger/ledger.go, flai/cmd/ledger.go, flai/internal/hostapi/ledger.go]
    test: TestAnInferredPreferenceIsListedFor30Days, TestLedgerPrintsTheThreeLists, TestOverruleAndStrikeWriteWhatTheCommandsWrite
    by: agent-S-1140
    at: 2027-01-02T06:19:12Z
  - criterion: The host API serves the ledger, the overrule, and the striking of a preference to the dashboard
    commit: d5265ebcce0a632ee5ca13e13f8f326013fd05dd
    files: [flai/internal/hostapi/ledger.go, flai/internal/serve/serve.go, flaiover/src/lib/server/agent.ts]
    test: TestLedgerGetEqualsTheCommandsJSON, TestOverruleAndStrikeWriteWhatTheCommandsWrite
    by: agent-S-1140
    at: 2027-01-02T06:19:12Z
---
# S-1140 flai ledger lists what needs the operator, what was decided for them, and what is done, and flai thread overrule reverses a decision

## Goal

Let the operator see what the delegate decided without reading threads, and reverse what they disagree with.

The ledger is worked out from the threads, so it cannot disagree with them. An overrule does what the state of the work needs: it starts an agent again, sends a story back, or drafts a new story.

## Acceptance criteria

- [x] `flai ledger` prints the three lists of the ADR's section 10, and `--json` gives each line's fixed fields and its card
- [x] A thread the delegate could not decide, or failed to decide, is under `Needs you` with the reason
- [x] `flai thread overrule` writes the operator's answer, marked as an overrule and naming the decision, and only the operator can run it
- [x] An overrule on an item that waits or is in progress reopens the thread and starts its agent again; on a story in review or validating it also sends the story back with the reason
- [x] An overrule on an item that is done is written on its thread, which stays resolved, and makes a draft remediation story that quotes the decision and the overrule
- [x] An overruled waiver is removed unless the item is done, and an overruled `allow` names the files written under it; an overruled agreement to an acceptance is withdrawn
- [x] An overrule on a cancelled item is written on its thread and does nothing more, and one on a document's thread reopens it and makes a draft story for the change
- [x] An overrule can carry a preference in the operator's words, which is written as `stated`; without one, the delegate is started to infer it
- [x] The ledger lists each preference the delegate inferred in the last 30 days, and the operator can strike it from there
- [x] The host API serves the ledger, the overrule, and the striking of a preference to the dashboard

## Tasks
- T-4921 The threads package writes and reads the operator's overrule of a decision, also on a finished item's thread, which stays resolved
- T-4922 An overrule sends a story in review or the validating lane back with the operator's words, starts the agent again, and stops a write that was allowed
- T-4923 The digest records an overrule as the operator's answer, beside the decision it reversed
- T-4924 One function carries out an overrule by the state of the work: the thread, a waiver, an agreement, a preference, and a draft story
- T-4925 flai serve starts the delegate for an overrule that came with no preference, and can say which threads a run of it left undecided
- T-4926 The ledger works out its three lists, and each line's card, from the threads, the preferences, and the items
- T-4927 The delegate's role file tells it what to do with a decision the operator overruled: infer a preference, and decide nothing there
- T-4928 flai ledger prints the three lists, or every line with its card as JSON, and flai thread overrule reverses a decision for the operator alone
- T-4929 The host API serves the ledger, the overrule, and the striking of a preference, and lists them where the dashboard and the guard look
- T-4930 flai guard and the check on role files keep the overrule to the operator, by command and through the host API, and leave the ledger open to read
- T-4931 The design, the guides, and the conventions say how to read the ledger, what an overrule does, and what an agent does when its decision is overruled

## Notes

ADR-0433, section 10, settles how this works. Write what was built into the delegate's own subsection of `design/system/strategic-agents.md`, in place of the decision that stands there.

### Planning

Planned on 2027-01-01 by planner-S-1140.

- **After.** ADR-0433 is on main. This story reads what four others write, and two of them were added when it was planned:
  - S-1136 writes `flai thread decide`, the decision entry and its reading, and the guard's rule for deciding and confirming.
  - S-1139 writes the preferences record, `flai preference`, and the delegate's right to infer a rule.
  - S-1137, added, writes what the sixth criterion reverses: a waiver that names its thread, the allow and the deny as data, and the agreement to an acceptance.
  - S-1138, added, writes what the second criterion lists: the credentials mark, the entry by which the delegate leaves a thread, and the act a decision leaves to the operator.
  - S-1134 and S-1135, the role's runs and the classes, come before these and need no entry.
- **What reads this story.** S-1141 builds the page on the three host API methods, and S-1143 counts the overrules by the reading T-4921 writes.
- **Touches, all files and no folder.**
  - Declared: the 14, kept. `guard_rules.go` may turn out to need no change, and is dropped then.
  - Design, from ADR-0433 section 10: the overrule's entry in the threads package, the package `overrule` that carries it out, the card of the ledger, and the two commands with their tests. From sections 2 and 9: the condition, the delegate's launcher, and the check of a preference before it is written.
  - Layout, found by reading what follows the operator's reply today: `thread_sendback.go`, `ask.go`, and the digest's `answer.go`, with the tests of the restarts, the planner's runs, and the agreement, whose source should need no change.
  - Layout, for the host API, from the tests that hold its method lists in step: `hostapi.go`, `serve.go`, `guard_tables.go`, `agent.ts`, and the tests of the reads, the writes, and the guard's list.
  - Layout, for who may overrule: `decides.go` and `preferences.go` in the guard with their tests, `delegate_test.go`, `cmd/guard.go`, and `roles.go` with its test.
  - Design, for the documents that describe a reply or the delegate's trigger: `workflow.md`, the README of the role files and the two conventions, each here and in the template.
  - Co-change, from `flai touches suggest` on the 14 declared: `docs/operators/index.md` (25%), `docs/users/flai-reference.md` (21%), `docs/operators/settings.md` (15%), whose index of flags is generated, and `template/CHANGELOG.md` (13%).
  - Left out of it: `flaiover-dashboard.md` and `docs/users/flaiover.md`, since the page is S-1141's; `design/adrs/README.md`, since ADR-0433 is written; `project-manifest.md`, since no setting is added; `inbox.go` and `waiting.go`, which take an overrule as the operator's answer already; the MCP server, since no agent overrules; and `template/template.yaml`, which a release changes.
- **Forecast, 2h50m.** As `flai forecast` gives it for 10 criteria and 76 touches. It was 48m for the 14 touches declared. It stands: the stories that built like parts, S-0433, S-0217, S-0220, S-1075, and S-1061, took 47m, 1h08m, 1h10m, 1h56m, and 3h37m. S-1061 also built the restart after a send back, which this story only uses.
- **Delivery, 2027-01-03T11:18Z.** As `flai forecast` gives it, 35th in the pull order, behind the four stories it waits for. flai plays it out again after each acceptance.
- **Cost of delay, 182.80 USD a week.** As `flai cod` works it out: this story's 2h50m of the 18h36m its epic's ten open stories are forecast at, times the epic's 1,200. The input, 8h lost each week, is the operator's, on E-0046. It was 57.95 before the touches were planned, and moves again as the other stories are.
- **What can go wrong.** Until the page of S-1141 is built, the operator reads the ledger in a shell. A thread hidden as the delegate's while nobody takes it would wait unseen, so T-4926 shows it once it has waited longer than the delegate's schedule.
- 2027-01-02T06:24:58Z: moved to validate: approved by orchestrator at 2027-01-02T06:24:01Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: d5265ebcce0a632ee5ca13e13f8f326013fd05dd
- Lane: S-1140-20270102T062459Z
- Enqueued verified: d5265ebcce0a632ee5ca13e13f8f326013fd05dd
- At: 2027-01-02T06:32:36Z

Verdict: all ten criteria met at d5265ebcce0a632ee5ca13e13f8f326013fd05dd; no blocking defect.

- 1: flai/cmd/ledger.go, flai/cmd/root.go, flai/internal/ledger/ledger.go, flai/internal/ledger/card.go
- 2: flai/internal/ledger/ledger.go, flai/internal/serve/delegate.go, flai/internal/serve/serve.go
- 3: flai/cmd/thread_overrule.go, flai/internal/threads/overrule.go, flai/internal/threads/threads.go, flai/internal/guard/decides.go, flai/internal/roles/conditions.go
- 4: flai/internal/overrule/overrule.go, flai/internal/sendback/sendback.go, flai/internal/serve/thread_sendback.go, flai/internal/serve/lane_land.go, flai/internal/serve/agents_restart.go, flai/internal/ask/ask.go, flai/internal/workitem/awaiting.go
- 5: flai/internal/overrule/draft.go, flai/internal/overrule/overrule.go, flai/internal/threads/overrule.go
- 6: flai/internal/overrule/overrule.go, flai/internal/ask/ask.go
- 7: flai/internal/overrule/overrule.go, flai/internal/overrule/draft.go, flai/internal/threads/overrule.go
- 8: flai/internal/overrule/overrule.go, flai/internal/preferences/preferences.go, flai/internal/roles/conditions.go, flai/internal/serve/delegate.go
- 9: flai/internal/ledger/ledger.go, flai/cmd/ledger.go, flai/internal/hostapi/ledger.go
- 10: flai/internal/hostapi/ledger.go, flai/internal/hostapi/reads.go, flai/internal/hostapi/writes_actions.go, flai/internal/serve/serve.go, flai/internal/guard/guard_tables.go, flaiover/src/lib/server/agent.ts
