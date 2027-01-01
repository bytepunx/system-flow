---
id: S-1139
type: story
nature: feature
title: The operator's standing preferences are one document that the delegate reads on every run and cites
status: done
parent: E-0046
owner: alex
created: 2027-01-01T01:44:57Z
updated: 2027-01-01T16:37:35Z
transitions:
  - to: ready
    at: 2027-01-01T03:00:09Z
    by: alex
  - to: in-progress
    at: 2027-01-01T13:37:30Z
    by: agent-S-1139
  - to: review
    at: 2027-01-01T15:08:43Z
    by: agent-S-1139
  - to: validate
    at: 2027-01-01T15:13:15Z
    by: flai
  - to: in-progress
    at: 2027-01-01T15:19:09Z
    by: flai
  - to: review
    at: 2027-01-01T15:27:56Z
    by: agent-S-1139
  - to: validate
    at: 2027-01-01T16:30:38Z
    by: flai
  - to: done
    at: 2027-01-01T16:37:35Z
    by: orchestrator
tags: [cli, template]
topics: [orchestration, digest, threads, roles, permissions, mcp]
touches: [flai/internal/roles/baseline/delegate.md, template/root/design/workflows/roles/delegate.md, design/workflows/roles/delegate.md, design/system/operator-preferences.md, flai/cmd/preference.go, flai/internal/preferences/preferences.go, flai/internal/context/strategic.go, flai/internal/check/check_records.go, flai/internal/guard/guard_rules.go, design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flai.md, flai/internal/preferences/preferences_test.go, design/system/README.md, flai/internal/preferences/record_test.go, flai/internal/check/check.go, flai/internal/check/preferences_test.go, flai/internal/threads/decide.go, flai/cmd/thread_decide.go, flai/cmd/thread_decide_test.go, flai/internal/mcpserver/thread_decide.go, docs/users/flai-reference.md, flai/cmd/preference_test.go, flai/cmd/root.go, docs/operators/settings.md, flai/internal/digest/decay.go, flai/internal/digest/decay_test.go, flai/internal/roles/baseline/curator.md, template/root/design/workflows/roles/curator.md, design/workflows/roles/curator.md, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/baseline_test.go, flai/internal/guard/preferences.go, flai/internal/guard/preferences_test.go, flai/internal/guard/call.go, flai/internal/guard/guard.go, flai/internal/guard/guard_tables.go, flai/internal/guard/delegate_test.go, flai/cmd/guard.go, design/system/agent-context.md, design/system/repository-layout.md, docs/operators/index.md, docs/users/conventions.md, template/CHANGELOG.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, flai/domains.yaml, flai/internal/threads/decide_preference_test.go, flai/internal/check/concurrent_test.go, flai/internal/context/context.go, flai/internal/context/design.go, flai/internal/context/preferences.go, flai/internal/context/preferences_test.go, flai/internal/context/story.go, flai/cmd/role_test.go, flai/internal/roles/conditions.go, flai/internal/roles/conditions_test.go, flai/cmd/guard_preferences_test.go, flai/internal/guard/hostapi_test.go, flai/internal/guard/roles.go, flai/cmd/preference_guide_test.go, design/issues/I-0635-a-standing-preference-is-added-and-struck-only-in-a-shell-or-by-editing-the.md, design/issues/summary.md, design/issues/I-0555-the-operator-text-guards-do-not-run-when-only-a-page-a-refusal-s-source-or-the.md, design/issues/I-0636-the-delegate-may-add-a-preference-from-a-thread-where-the-operator-only-said.md]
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
  seconds: 6717
  priced_by: harness
  turns:
    - day: 2027-01-01
      test_runs: 30
      work: 130
  subagents:
    - type: verifier
      runs: 7
      calls: 60
      cost: 3.2306
      last: 2027-01-01T16:20:08Z
  models:
    - model: claude-opus-5-6
      input: 10247
      output: 250856
      cache_read: 35943943
      cache_write: 1371205
      cost: 23.215
    - model: claude-sonnet-5-6
      input: 134
      output: 85336
      cache_read: 5494468
      cache_write: 731014
      cost: 3.2306
  strategic:
    - kind: planner
      seconds: 362
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 50
          output: 43832
          cache_read: 5742714
          cache_write: 338612
          cost: 4.7343
    - kind: orchestrator
      seconds: 576
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 82
          output: 528
          cache_read: 3453932
          cache_write: 651456
          cost: 5.2564
        - model: claude-sonnet-5-6
          input: 54
          output: 292
          cache_read: 3030920
          cache_write: 362617
          cost: 1.749
cost_of_delay:
  value: 136.42
  by: planner-S-1139
  at: 2027-01-01T02:28:04Z
forecast:
  duration: 1h53m
  delivery: 2027-01-01T15:47:00Z
  basis: "Its own forecast of 1h53m; 2nd in the pull order with an in-progress limit of 2, behind S-1138."
  by: flai
  at: 2027-01-01T13:37:04Z
finalized:
  by: orchestrator
  at: 2027-01-01T02:30:01Z
evidence:
  - criterion: "`design/system/operator-preferences.md` holds numbered entries, each with its rule in one sentence, when it applies, the threads it came from, and whether it was `stated` or `inferred`"
    commit: eac7b9b181c8a1c9dca382ce5b5c8d9629b618fe
    files: [design/system/operator-preferences.md, flai/internal/preferences/preferences.go]
    test: TestThisRepositorysRecord
    by: agent-S-1139
    at: 2027-01-01T16:26:50Z
  - criterion: It starts with the six entries of the ADR's section 9, each checked against the operator's own words on the threads it names
    commit: eac7b9b181c8a1c9dca382ce5b5c8d9629b618fe
    files: [design/system/operator-preferences.md]
    test: "TestThisRepositorysRecord holds the six; the verifier read each entry against the operator's words on its threads"
    by: agent-S-1139
    at: 2027-01-01T16:26:50Z
  - criterion: "`flai preference` lists, adds, and strikes an entry, and only the operator and the delegate can write one; the delegate's are always `inferred`, and it can strike none"
    commit: eac7b9b181c8a1c9dca382ce5b5c8d9629b618fe
    files: [flai/cmd/preference.go, flai/internal/preferences/preferences.go, flai/internal/guard/preferences.go, flai/internal/guard/roles.go]
    test: TestPreferenceListsAddsAndStrikes, TestPreferenceRefusesEveryOtherSession, TestTheDelegateInfersOnlyFromAnOverrule, TestTheRecordIsTheOperatorsToWrite, TestTheDelegateAddsAsItsRoleFileSays
    by: agent-S-1139
    at: 2027-01-01T16:26:50Z
  - criterion: Every run of the delegate has all entries in its pack, whole, and a decision can cite one by its number, which flai checks
    commit: eac7b9b181c8a1c9dca382ce5b5c8d9629b618fe
    files: [flai/internal/context/preferences.go, flai/internal/context/strategic.go, flai/internal/threads/decide.go]
    test: TestTheDelegatesPackHoldsEveryPreference, TestADecisionCitesAPreferenceByItsNumber, TestADecisionCitesNoPreferenceThatDoesNotApply
    by: agent-S-1139
    at: 2027-01-01T16:26:50Z
  - criterion: The role file says which entry wins when two disagree, and what to do on a design choice none covers, as the ADR's section 9 does
    commit: eac7b9b181c8a1c9dca382ce5b5c8d9629b618fe
    files: [design/workflows/roles/delegate.md, template/root/design/workflows/roles/delegate.md, flai/internal/roles/baseline/delegate.md]
    test: TestTheDelegatesCopiesStateItsGoalAndItsRules
    by: agent-S-1139
    at: 2027-01-01T16:26:50Z
  - criterion: The curator neither absorbs nor compacts the record, and a project without one behaves as if it were empty
    commit: eac7b9b181c8a1c9dca382ce5b5c8d9629b618fe
    files: [design/workflows/roles/curator.md, flai/internal/digest/decay.go, flai/internal/context/preferences.go]
    test: TestTheCuratorsCopiesLeaveThePreferencesAlone, TestThePreferencesAbsorbNoEntry, TestTheDelegatesPackWithNoPreference, TestASoundOrAbsentPreferencesRecordHasNoFinding
    by: agent-S-1139
    at: 2027-01-01T16:26:50Z
  - criterion: "`flai check` reports an entry with no thread, a repeated number, or a field missing"
    commit: eac7b9b181c8a1c9dca382ce5b5c8d9629b618fe
    files: [flai/internal/check/check_records.go, flai/internal/preferences/preferences.go]
    test: TestThePreferencesRecordIsChecked
    by: agent-S-1139
    at: 2027-01-01T16:26:50Z
---
# S-1139 The operator's standing preferences are one document that the delegate reads on every run and cites

## Goal

Write down what the operator has decided before, so that the delegate decides as they would.

The operator departed from a recommendation in about one decision of eight, mostly on design. A delegate that only follows recommendations would be wrong as often. The preferences are rules drawn from those answers, few enough to read each time.

## Acceptance criteria

- [x] `design/system/operator-preferences.md` holds numbered entries, each with its rule in one sentence, when it applies, the threads it came from, and whether it was `stated` or `inferred`
- [x] It starts with the six entries of the ADR's section 9, each checked against the operator's own words on the threads it names
- [x] `flai preference` lists, adds, and strikes an entry, and only the operator and the delegate can write one; the delegate's are always `inferred`, and it can strike none
- [x] Every run of the delegate has all entries in its pack, whole, and a decision can cite one by its number, which flai checks
- [x] The role file says which entry wins when two disagree, and what to do on a design choice none covers, as the ADR's section 9 does
- [x] The curator neither absorbs nor compacts the record, and a project without one behaves as if it were empty
- [x] `flai check` reports an entry with no thread, a repeated number, or a field missing

## Tasks
- T-4912 The preferences package reads and writes the record: numbered entries with a rule, when it applies, its threads, and whether it was stated or inferred
- T-4913 This repository's record starts with the six entries of ADR-0433, each checked against the operator's own words
- T-4914 flai check reports an entry of the preferences record with no thread, a repeated number, or a field missing
- T-4915 A decision cites a preference by its number, which flai checks, and refuses one that is unknown or struck
- T-4916 Every pack primed for the delegate holds each preference that applies, whole, whatever the budget
- T-4917 flai preference lists, adds, and strikes an entry: the operator's are stated, the delegate's always inferred, and nobody else writes one
- T-4918 The role files tell the delegate how to use the preferences and which one wins, and the curator to leave the record alone, which flai digest absorb holds it to
- T-4919 flai guard keeps the preferences record to the operator, and to the delegate's own flai preference add, by command, by a document save, and by an edit
- T-4920 The design, the guides, and the convention say what the preferences record is, who writes it, and how the operator adds and strikes an entry

## Notes

ADR-0433, section 9, settles how this works. Write what was built into the delegate's own subsection of `design/system/strategic-agents.md`, in place of the decision that stands there.

### Planning

Planned on 2027-01-01 by planner-S-1139.

- **After.** S-1136 writes what this one reads: `flai thread decide` with its source, the decision entry, the check for a secret's shape, and the delegate's role file with its first grant to decide. S-1136 waits for S-1134 and S-1135, so they need no entry of their own. ADR-0433 is on main.
- **Beside S-1137 and S-1138.** Neither reads what this one writes, nor the reverse, so none waits. All three change `decide.go`, the command, and the delegate's role file, so the later to land may have a conflict to settle.
- **What S-1140 builds on this.** It adds the overrule, which may carry a preference in the operator's words, and starts the delegate to infer one. Until then nothing starts the delegate for an answer that reverses its decision, and it infers only on a run it has for another reason. T-4917 already refuses it any thread but one it decided and the operator answered since.
- **Touches, all files and no folder.**
  - Declared: the first 12, kept. `guard_rules.go` may turn out to need no change, and is dropped then.
  - Design, from ADR-0433 section 9: the tests of the package, the command, the pack, and the check; `decide.go` and both forms of `thread decide`, for the citation; and `decay.go` with its test, where an entry is absorbed.
  - Layout, for who may write: a guard file of its own, `call.go`, `guard.go`, `guard_tables.go`, `delegate_test.go`, `cmd/guard.go`, and `roles.go` with its tests.
  - Layout, for the rest: `check.go` and `root.go`, where a rule and a command are listed, and the index of the system design.
  - Design, for the curator: the three copies of its role file, and the convention `strategic-agents.md` here and in the template.
  - Design, for the documents that describe the delegate's pack and the folder: `agent-context.md`, `repository-layout.md`, and `docs/users/conventions.md`.
  - Co-change, from `flai touches suggest` on the 12 declared: `docs/operators/index.md` (26%), `docs/users/flai-reference.md` (21%), `docs/operators/settings.md` (16%), whose index of flags is generated, and `template/CHANGELOG.md` (14%).
  - Left out of it: `workflow.md`, `work-management.md`, and `project-manifest.md`, since no rule of the board and no setting changes; `flaiover-dashboard.md` and `docs/users/flaiover.md`, since the page is S-1141's; `design/adrs/README.md`, since ADR-0433 is written; `harness.go` and `server.go`, which need no change; and `template/template.yaml`, which a release changes.
- **Forecast, 1h53m.** As `flai forecast` gives it for 7 criteria and 50 touches. It was 38m for the 12 touches declared. It stands: the digest's entries, their step in a pack, and their writing on an answer took 41m, 56m, and 47m (S-0428, S-0430, S-0433), and the curator with its role file and guard 1h53m (S-0431). This one builds a smaller form of each.
- **Delivery, 2027-01-03T08:08Z.** As `flai forecast` gives it, 34th in the pull order, behind S-1136. flai plays it out again after each acceptance.
- **Cost of delay, 136.42 USD a week.** As `flai cod` works it out: this story's 1h53m of the 16h34m its epic's ten open stories are forecast at, times the epic's 1,200. The input, 8h lost each week, is the operator's, on E-0046. It was 49.62 before the touches were planned, and moves again as the other stories are.
- **What can go wrong.** A rule drawn too widely steers every later decision. The entries stay few, each names its threads, and the operator strikes one with one command.
- 2027-01-01T15:13:15Z: moved to validate: approved by orchestrator at 2027-01-01T15:12:11Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
- 2027-01-01T15:19:09Z: moved to in-progress: state job S-1139-20270101T151316Z on entering validate: suite integration failed: scripts/flai.sh verify S-1139 --all --suite integration --over c9de1eeab742699a986485818c4899f794f15bc7 exited 1: `verify: S-1139 stopped at integration (exit 1)`; its output is in /home/alex/git/bytepunx/system-flow/.flai-cache/verify/jobs/S-1139.state.log
- 2027-01-01T16:30:38Z: moved to validate: approved by orchestrator at 2027-01-01T16:29:44Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: eac7b9b181c8a1c9dca382ce5b5c8d9629b618fe
- Lane: S-1139-20270101T163049Z
- Enqueued verified: eac7b9b181c8a1c9dca382ce5b5c8d9629b618fe
- At: 2027-01-01T16:37:35Z

Verdict: all seven criteria are met at eac7b9b181c8a1c9dca382ce5b5c8d9629b618fe, and the last flai verify passed there.

- 1: design/system/operator-preferences.md, flai/internal/preferences/preferences.go
- 2: design/system/operator-preferences.md, flai/internal/preferences/record_test.go
- 3: flai/cmd/preference.go, flai/internal/preferences/preferences.go, flai/internal/guard/preferences.go, flai/internal/guard/roles.go, flai/internal/roles/conditions.go
- 4: flai/internal/context/preferences.go, flai/internal/context/strategic.go, flai/internal/context/design.go, flai/internal/threads/decide.go, flai/cmd/thread_decide.go, flai/internal/mcpserver/thread_decide.go
- 5: design/workflows/roles/delegate.md, template/root/design/workflows/roles/delegate.md, flai/internal/roles/baseline/delegate.md
- 6: flai/internal/digest/decay.go, flai/internal/context/preferences.go, design/workflows/roles/curator.md, template/root/design/workflows/roles/curator.md, flai/internal/roles/baseline/curator.md
- 7: flai/internal/check/check_records.go, flai/internal/preferences/preferences.go
