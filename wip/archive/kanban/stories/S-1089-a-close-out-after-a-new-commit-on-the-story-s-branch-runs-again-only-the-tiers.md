---
id: S-1089
type: story
nature: improvement
title: A close-out after a new commit on the story's branch runs again only the tiers that commit's paths select, and reuses the rest
status: done
owner: alex
created: 2026-12-30T07:45:24Z
updated: 2026-12-30T10:40:34Z
transitions:
  - to: ready
    at: 2026-12-30T07:57:13Z
    by: assistant-c-20261230T054038Z-e3d5b3
  - to: in-progress
    at: 2026-12-30T08:10:08Z
    by: agent-S-1089
  - to: review
    at: 2026-12-30T10:03:11Z
    by: agent-S-1089
  - to: validate
    at: 2026-12-30T10:07:22Z
    by: flai
  - to: in-progress
    at: 2026-12-30T10:15:09Z
    by: flai
  - to: review
    at: 2026-12-30T10:25:55Z
    by: agent-S-1089
  - to: validate
    at: 2026-12-30T10:30:44Z
    by: flai
  - to: done
    at: 2026-12-30T10:40:34Z
    by: alex
blocked:
  - from: 2026-12-30T08:10:10Z
    until: 2026-12-30T08:19:03Z
    reason: awaiting the operator on TH-1761
  - from: 2026-12-30T08:20:07Z
    until: 2026-12-30T08:26:59Z
    reason: awaiting the operator on TH-1761
tags: [cli]
topics: [testing, verify, workflow]
touches: [design/adrs, design/adrs/README.md, flai/internal/verify/story.go, flai/internal/verify/newcommits.go, flai/internal/verify/newcommits_test.go, flai/internal/verifyrecord/record.go, flai/internal/verifyrecord/record_test.go, flai/cmd/verify.go, flai/cmd/verify_test.go, flai/cmd/accept_suites_test.go, docs/users/flai-reference.md, design/system/workflow.md, design/system/flai-cli.md, design/system/project-manifest.md, docs/users/flai.md, docs/users/flaiover.md, scripts/close-out.sh, wip/agents/S-1089.md, flai/internal/verify/record.go, design/issues/I-0596-some-tiers-paths-leave-out-files-their-result-depends-on-so-a-commit-that.md, design/issues/summary.md, design/adrs/0415-at-a-head-that-descends-from-the-reported-commit-on-the-same-base-commit-flai.md, flai/internal/preview/accept.go, flai/cmd/accept.go, flai/cmd/accept_lane_test.go, flai/internal/verify/reuse.go, design/issues/I-0598-the-close-out-runs-testnosourcefileisover2000lines-only-when-the-branch-changes.md]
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
  seconds: 7460
  priced_by: harness
  turns:
    - day: 2026-12-30
      test_runs: 3
      hand_edits: 4
      work: 146
  subagents:
    - type: verifier
      runs: 8
      calls: 77
      cost: 5.6358
      last: 2026-12-30T10:18:45Z
  models:
    - model: claude-opus-5-6
      input: 9466
      output: 152717
      cache_read: 30199142
      cache_write: 982066
      cost: 16.9886
    - model: claude-sonnet-5-6
      input: 178
      output: 156408
      cache_read: 8292689
      cache_write: 1296822
      cost: 5.6358
  strategic:
    - kind: planner
      seconds: 88
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 10
          output: 8222
          cache_read: 1235986
          cache_write: 62909
          cost: 0.915
    - kind: orchestrator
      seconds: 488
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 63
          output: 503
          cache_read: 2781915
          cache_write: 409160
          cost: 3.9901
        - model: claude-sonnet-5-6
          input: 27
          output: 155
          cache_read: 1133542
          cache_write: 201433
          cost: 0.7018
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1h30m
    by: orchestrator
    at: 2026-12-30T07:53:58Z
  value: 225
  by: planner-S-1089
  at: 2026-12-30T07:54:39Z
forecast:
  duration: 1h15m
  delivery: 2026-12-30T10:39:00Z
  basis: "Its own forecast of 1h15m; 1st in the pull order with an in-progress limit of 4, behind S-1014, S-1049 and S-1086."
  by: flai
  at: 2026-12-30T08:09:40Z
finalized:
  by: system-flow
  at: 2026-12-30T07:45:55Z
evidence:
  - criterion: "When a story's last verify report holds a suite as passed at a commit the branch's head descends from, with the same base commit, `flai verify` runs again each tier of that suite that the paths changed between that commit and the head select, and runs a tier that another covers by itself when they do not select the covering tier, and reports every other tier the report shows passed or reused as reused, with the time of the run that ran it"
    commit: 012a72a46ebf8b024d71c5b365df883669554ecc
    files: [flai/internal/verify/newcommits.go, flai/internal/verify/reuse.go, flai/internal/verify/story.go, flai/internal/verify/newcommits_test.go]
    test: TestVerifyAfterNewCommitsRunsWhatTheirPathsSelect, TestVerifyAfterNewCommitsRunsACoveredTierByItself, TestVerifyAfterNewCommitsRunsATierWithoutPathsAfterAnyChange
    by: agent-S-1089
    at: 2026-12-30T10:25:43Z
  - criterion: "A tier the last report shows failed, not reached, or left to the merge queue runs, as today, and `--fresh` reuses nothing, as today"
    commit: 012a72a46ebf8b024d71c5b365df883669554ecc
    files: [flai/internal/verify/reuse.go, flai/internal/verifyrecord/record.go, flai/internal/verify/newcommits_test.go]
    test: "TestVerifyAfterNewCommitsRunsWhatTheReportDidNotPass; the fresh case of TestVerifyAfterNewCommitsReusesNothingWhereTheRuleDoesNotApply"
    by: agent-S-1089
    at: 2026-12-30T10:25:43Z
  - criterion: "The steps that are not tiers, rebase, sync, narrative, and `flai check`, run in every round, as today"
    commit: 012a72a46ebf8b024d71c5b365df883669554ecc
    files: [flai/internal/verify/story.go, flai/internal/verify/newcommits_test.go]
    test: TestVerifyAfterNewCommitsRunsWhatTheirPathsSelect asserts that rebase, sync, narrative, and check ran in the second run
    by: agent-S-1089
    at: 2026-12-30T10:25:43Z
  - criterion: "A reuse holds over several commits: a tier that ran at one commit and was reused at the next is reused again at a third only when the paths changed since the report it is judged against do not select it, shown by a test of three commits"
    commit: 012a72a46ebf8b024d71c5b365df883669554ecc
    files: [flai/internal/verify/newcommits.go, flai/internal/verify/newcommits_test.go]
    test: TestVerifyReusesATierOverSeveralCommits
    by: agent-S-1089
    at: 2026-12-30T10:25:43Z
  - criterion: When the head does not descend from the reported commit, as after an amend or a rebase, the rules of ADR-0156 and ADR-0342 decide as they do today, shown by a test
    commit: 012a72a46ebf8b024d71c5b365df883669554ecc
    files: [flai/internal/verify/newcommits.go, flai/internal/verify/newcommits_test.go]
    test: "TestVerifyAfterARebaseIsJudgedByThePatchId; the head-does-not-descend case of TestVerifyAfterNewCommitsReusesNothingWhereTheRuleDoesNotApply"
    by: agent-S-1089
    at: 2026-12-30T10:25:43Z
  - criterion: "The report and `flai verify`'s output name, for a tier that ran again, that the branch's new commits selected it, and for a reused one the run it comes from, so a reader can tell why each tier ran or did not"
    commit: 012a72a46ebf8b024d71c5b365df883669554ecc
    files: [flai/internal/verify/newcommits.go, flai/internal/verify/reuse.go, flai/cmd/verify.go, flai/cmd/verify_test.go]
    test: TestVerifyAfterANewCommitSaysWhyEachTierRanOrDidNot
    by: agent-S-1089
    at: 2026-12-30T10:25:43Z
  - criterion: "In this repository, a close-out after a commit that changes only `design/**` or `docs/**` markdown on a branch that also changes `flaiover/**` runs `markdown` and reuses `flaiover`, and one after such a commit on a branch that changes `flai/**` reuses `go-test`, shown by a test with this repository's manifest"
    commit: 012a72a46ebf8b024d71c5b365df883669554ecc
    files: [flai/internal/verify/newcommits.go, flai/internal/verify/newcommits_test.go]
    test: TestThisRepositorysDocumentsRunNeitherFlaioverNorGoTest
    by: agent-S-1089
    at: 2026-12-30T10:25:43Z
  - criterion: "The validating lane and the acceptance judge a story as they do today: nothing they run or require is taken from a reused tier that they would not take today"
    commit: 012a72a46ebf8b024d71c5b365df883669554ecc
    files: [flai/internal/verify/newcommits.go, flai/internal/verify/reuse.go, flai/internal/verify/record.go, flai/internal/verify/story.go, flai/internal/verifyrecord/record.go, flai/internal/preview/accept.go, flai/cmd/accept_lane_test.go, flai/cmd/accept_suites_test.go]
    test: TestVerifyInALaneTakesNoTierPassedAtAnEarlierCommit, TestVerifyAsAcceptanceDoesNotReuseByTheNewCommits, TestAHandAcceptanceFromTheLaneNeedsTheLanesSuitesPassedAtTheHead, TestAnAcceptanceReadsACarriedTierAsAnyReusedOne
    by: agent-S-1089
    at: 2026-12-30T10:25:43Z
  - criterion: "A new ADR records the rule and what it refines of ADR-0156 and ADR-0342, and `design/system/workflow.md`, `design/system/flai-cli.md`, `docs/users/flai.md`, and the comments of `scripts/close-out.sh` say what a close-out after a fix runs"
    commit: 012a72a46ebf8b024d71c5b365df883669554ecc
    files: [design/adrs/0415-at-a-head-that-descends-from-the-reported-commit-on-the-same-base-commit-flai.md, design/adrs/README.md, design/system/workflow.md, design/system/flai-cli.md, docs/users/flai.md, scripts/close-out.sh]
    test: the markdown, shellcheck, and check steps of the close-out at the head, S-1089-20261230T102515Z, and the verifiers' reading of each document
    by: agent-S-1089
    at: 2026-12-30T10:25:43Z
  - criterion: The story's narrative records one close-out of its own after a documents-only commit, by step, beside S-1048's figures in the Goal
    commit: 012a72a46ebf8b024d71c5b365df883669554ecc
    files: [design/system/workflow.md]
    test: "read in the main checkout's narrative wip/agents/S-1089.md, Context, which the branch does not carry: jobs S-1089-20261230T083414Z (5m8.1s) and S-1089-20261230T083936Z (9.7s) by step, beside S-1048's figures; workflow.md quotes the first run's tier times"
    by: agent-S-1089
    at: 2026-12-30T10:25:43Z
---
# S-1089 A close-out after a new commit on the story's branch runs again only the tiers that commit's paths select, and reuses the rest

## Goal

A story's agent asks for its close-out again after every fix, and each of those runs every tier the branch's whole change selects, whatever the fix changed. `flai verify` reuses a tier only at the commit and base its last report passed at, or across a clean rebase while the branch's own change, its patch id, is the same ([ADR-0156](../../../design/adrs/0156-a-close-out-that-main-outran-syncs-and-verifies-again-at-most-three-rounds-and.md), [ADR-0342](../../../design/adrs/0342-the-close-out-s-sync-step-its-last-check-its-reuse-across-a-clean-rebase-and.md)). One new commit on the branch changes the patch id, so nothing is reused.

S-1048 shows the cost. Its code and first documents were committed 24 minutes after it started; the other 48 of its 72 minutes in progress were close-out rounds. It ran five close-outs of about 7 minutes each (jobs `S-1048-20261230T063649Z` to `S-1048-20261230T071351Z` in flai serve's log), and in the last report the `flaiover` tier was 7m45.5s of 7m53.8s. Three of the four commits between those runs changed only `design/` and `docs/` documents, which the `flaiover` tier's `paths` do not select, and the tier ran whole each time. S-1085 ran three close-outs of 5 to 7 minutes, with `go-test` 4m36s of the last, and S-1081 three.

So that a fix costs what it changed: when the branch's head descends from the commit the last report passed at, on the same base, `flai verify` runs again the tiers that the paths changed between the two commits select, and reuses the others, as it already does for the paths main brings in across a clean rebase.

## Acceptance criteria

- [x] When a story's last verify report holds a suite as passed at a commit the branch's head descends from, with the same base commit, `flai verify` runs again each tier of that suite that the paths changed between that commit and the head select, and runs a tier that another covers by itself when they do not select the covering tier, and reports every other tier the report shows passed or reused as reused, with the time of the run that ran it
- [x] A tier the last report shows failed, not reached, or left to the merge queue runs, as today, and `--fresh` reuses nothing, as today
- [x] The steps that are not tiers, rebase, sync, narrative, and `flai check`, run in every round, as today
- [x] A reuse holds over several commits: a tier that ran at one commit and was reused at the next is reused again at a third only when the paths changed since the report it is judged against do not select it, shown by a test of three commits
- [x] When the head does not descend from the reported commit, as after an amend or a rebase, the rules of ADR-0156 and ADR-0342 decide as they do today, shown by a test
- [x] The report and `flai verify`'s output name, for a tier that ran again, that the branch's new commits selected it, and for a reused one the run it comes from, so a reader can tell why each tier ran or did not
- [x] In this repository, a close-out after a commit that changes only `design/**` or `docs/**` markdown on a branch that also changes `flaiover/**` runs `markdown` and reuses `flaiover`, and one after such a commit on a branch that changes `flai/**` reuses `go-test`, shown by a test with this repository's manifest
- [x] The validating lane and the acceptance judge a story as they do today: nothing they run or require is taken from a reused tier that they would not take today
- [x] A new ADR records the rule and what it refines of ADR-0156 and ADR-0342, and `design/system/workflow.md`, `design/system/flai-cli.md`, `docs/users/flai.md`, and the comments of `scripts/close-out.sh` say what a close-out after a fix runs
- [x] The story's narrative records one close-out of its own after a documents-only commit, by step, beside S-1048's figures in the Goal

## Tasks
- T-4689 Decide in an ADR which tiers a close-out runs again after a new commit on the story's branch, and which it reuses
- T-4690 flai verify runs again the tiers the branch's new commits select, and reuses the rest, when the head descends from the last report's commit
- T-4691 A covered tier the new commits select runs itself while its cover is reused, held by a test on this repository's manifest
- T-4692 flai verify keeps the new reuse out of the validating lane and out of --as-acceptance, and its help says when a tier is reused after a commit
- T-4693 The workflow and CLI design, the users' guides, and the close-out script's comments say what a close-out after a fix runs
- T-4694 Close S-1089 out before and after a documents-only commit, and record both runs by step in its narrative

## Notes

Written by the assistant on 2026-12-30 at the operator's request, from the reading of S-1048, S-1068, S-1081, and S-1085 in the assistant's conversation.

- The rule to extend is in `flai/internal/verify/story.go`, `reusable`: at another commit than the report's it reuses a suite only when the patch id is the same.
- Open for the plan: which packages a tier that runs again is given. `go-test` takes `{packages}` from the branch's whole change; running it for the branch's whole change when any `flai/**` path changed since the report is the simple and safe reading, and running it for the packages changed since the report alone is a further saving the plan may weigh.
- Open for the plan: whether a tier whose own definition in `system-flow.yaml` changed since the report runs again. The suite's fingerprint already covers the tiers and their order.
- The companion story on the order of the verifier's review and the close-out lowers the number of rounds; this one lowers what each round costs. Neither waits for the other.
- I-0557, the `HostPanel.svelte.test.ts` test that fails at random under load, stopped one of S-1048's five close-outs. It is not in this story.

### Planning

Written by planner-S-1089 on 2026-12-30. The plan's thread is TH-1761. It asks the operator which of criteria 1 and 7 gives way when a commit selects only a tier that another tier covers, as `design/system/flaiover-dashboard.md` does. The tasks follow its recommended answer.

**The open points above, settled.**

- `go-test` runs for the packages of the branch's whole change. That is the reading the Notes call simple and safe.
- A tier whose definition changed sends back its whole suite, as today. The suite's `fingerprint` cannot be the gate, though: it also hashes the filled commands, so one more Markdown file on the branch changes it. T-4690 records a hash of the declared tiers beside it.

**Touches.** The story declared none.

- Named by the Notes and criterion 9: `flai/internal/verify/story.go`, `design/system/workflow.md`, `design/system/flai-cli.md`, `docs/users/flai.md`, and `scripts/close-out.sh`.
- Criterion 9: `design/adrs/README.md`, the ADR index, and the folder `design/adrs`. The folder stays because the new ADR's file has no name yet. It is one of the shared paths, so it holds no other story.
- Criterion 10: `wip/agents/S-1089.md`.
- Layout, read in the code: `flai/internal/verifyrecord/record.go`, which holds each suite's entry; `flai/cmd/verify.go`, with the command's output and help; and the tests of each. `flai/cmd/suites_e2e_test.go` and `flai/cmd/accept_suites_test.go` are for criterion 8.
- Layout, new files: `flai/internal/verify/newcommits.go` and its test.
- Layout, by a search for what describes reuse: `docs/users/flaiover.md` and `design/system/project-manifest.md`.
- Co-change (`flai touches suggest`): `docs/users/flai-reference.md`, which flai writes from the help.
- Left out: the other paths co-change lists, such as `docs/operators/index.md` and `docs/operators/settings.md`, since no setting changes; the template, whose script stays true; and `work-management.md`, whose text on close-outs S-1090 rewrites.

**Layers.** Six, of one task each. T-4690 to T-4692 change one Go package. T-4689 decides what they build, T-4693 describes it, and T-4694 times the finished branch.

**After.** None. S-1090 changes some of the same documents, and this story reads nothing it writes.

**Forecast.** 1h15m, `flai forecast`'s figure, unadjusted. It rests on only 4 stories of this size on this model. S-0888, which last changed this rule, took 1h16m of agent time.

**Cost of delay.** 225 USD a week: `flai cod`'s figure, unadjusted, from the 1h30m a cycle asked on TH-1760, which the orchestrator set. It is the tier time the rule would have saved a week, by a replay over the verify reports stored since 16 December, 180 minutes in two weeks. It counts an agent's wait. With criterion 1 as written the replay gives 151.
- 2026-12-30T10:07:22Z: moved to validate: approved by alex at 2026-12-30T10:05:44Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
- 2026-12-30T10:15:09Z: moved to in-progress: state job S-1089-20261230T100724Z on entering validate: suite integration failed: flai verify S-1089 --all --suite integration exited 1: verify: S-1089 stopped at integration (exit 1); its output is in /home/alex/git/bytepunx/system-flow/.flai-cache/verify/jobs/S-1089.state.log
- 2026-12-30T10:30:44Z: moved to validate: approved by alex at 2026-12-30T10:27:13Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
