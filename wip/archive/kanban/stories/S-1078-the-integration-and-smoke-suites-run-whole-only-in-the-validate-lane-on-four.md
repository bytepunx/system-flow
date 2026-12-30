---
id: S-1078
type: story
nature: improvement
title: The integration and smoke suites run whole only in the validate lane, on four cores, and a close-out runs integration for the changed packages alone
status: done
owner: alex
created: 2026-12-29T17:23:57Z
updated: 2026-12-30T00:56:24Z
transitions:
  - to: ready
    at: 2026-12-29T17:32:46Z
    by: assistant-c-20261229T071115Z-baa917
  - to: in-progress
    at: 2026-12-29T18:58:34Z
    by: agent-S-1078
  - to: review
    at: 2026-12-29T21:58:54Z
    by: agent-S-1078
  - to: validate
    at: 2026-12-30T00:50:22Z
    by: flai
  - to: done
    at: 2026-12-30T00:56:24Z
    by: alex
tags: [cli]
topics: [testing, verify, workflow]
touches: [scripts/integration.sh, scripts/README.md, Makefile, scripts/close-out.sh, scripts/smoke.sh, system-flow.yaml, design/workflows/board.md, flai/internal/verify/select.go, flai/internal/verify/select_test.go, flai/internal/manifest/manifest_tests.go, flai/internal/mcpserver/test.go, flai/internal/mcpserver/test_test.go, flai/cmd/test.go, flai/cmd/test_test.go, flai/internal/preview/accept.go, flai/cmd/accept.go, flai/cmd/accept_lane_test.go, flai/cmd/suites_e2e_test.go, flai/internal/check/check_test.go, flai/internal/mdlint/repo_test.go, design/adrs/README.md, design/system/workflow.md, design/system/project-manifest.md, design/system/flai-cli.md, design/system/devex.md, design/tech/go.md, design/tech/ci.md, design/conventions/code-quality.md, design/conventions/tooling.md, docs/contributors/index.md, docs/operators/index.md, docs/operators/settings.md, docs/users/flai.md, docs/users/flai-reference.md, design/issues/I-0505-flai-test-runs-a-package-s-real-git-tests-only-through-the-whole-integration.md, design/issues/I-0560-flai-test-on-a-story-s-paths-passes-a-git-backed-test-that-only-the-close-out-s.md, design/issues/summary.md, flai/internal/verify/run_test.go, flai/internal/verify/story_test.go, flai/internal/verify/verify.go, design/adrs/0409-this-repository-runs-its-whole-integration-and-smoke-suites-in-the-validating.md, design/system/server-performance.md, design/system/workflow-agents.md, design/issues/I-0580-testalandingrefusedforthestorysownreasonreturnsittoreview-fails-under-load-the.md, flai/internal/serve/agents_restart_test.go, flai/internal/closeout/integration_script_test.go, flai/internal/preview/accept_lane_test.go, flai/internal/preview/accept_test.go]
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
  seconds: 10826
  priced_by: harness
  turns:
    - day: 2026-12-29
      test_runs: 4
      hand_edits: 1
      work: 161
  subagents:
    - type: verifier
      runs: 2
      calls: 24
      cost: 1.7372
      last: 2026-12-29T21:02:06Z
  models:
    - model: claude-opus-5-6
      input: 4058
      output: 155004
      cache_read: 39640522
      cache_write: 1037366
      cost: 19.3426
    - model: claude-sonnet-5-6
      input: 54
      output: 36386
      cache_read: 3295774
      cache_write: 417465
      cost: 1.7372
  strategic:
    - kind: orchestrator
      seconds: 472
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 76
          output: 440
          cache_read: 3161925
          cache_write: 584436
          cost: 4.6173
        - model: claude-sonnet-5-6
          input: 20
          output: 119
          cache_read: 873208
          cache_write: 223251
          cost: 0.585
cost_of_delay:
  inputs:
    time_lost_per_cycle: 45m
    by: orchestrator
    at: 2026-12-29T17:29:57Z
  value: 112.5
  by: planner-S-1078
  at: 2026-12-29T17:31:14Z
forecast:
  duration: 2h20m
  delivery: 2026-12-29T20:49:00Z
  basis: "Its own forecast of 2h20m; 2nd in the pull order with an in-progress limit of 4, behind S-1014, S-1065, S-1071, S-1075 and S-1079."
  by: flai
  at: 2026-12-29T17:36:58Z
evidence:
  - criterion: "The close-out of a story that changes `flai/**` or `template/**` runs neither the whole `integration` tier nor `smoke`: its `flai verify` report lists neither as run, and the move to review does not need them"
    commit: d1c1cd70166dd8b5fb8fbb25ebc1b45a9a454b7c
    files: [design/workflows/board.md, system-flow.yaml, flai/internal/verify/select.go, flai/cmd/suites_e2e_test.go, flai/internal/verify/select_test.go]
    test: "This story's own close-out at the head ran static, behavior, and integration-changed and lists neither integration nor smoke; TestRepositoryCloseOutRunsTheScopedIntegrationTierAndNoWholeSuite and TestRepositoryRunsIntegrationAndSmokeWholeInTheLaneAlone"
    by: agent-S-1078
    at: 2026-12-29T21:58:53Z
  - criterion: "That close-out runs the Go tests without `-short` for the changed packages and every package that imports them, on one core, and a real-git test that fails in a changed package stops the close-out"
    commit: d1c1cd70166dd8b5fb8fbb25ebc1b45a9a454b7c
    files: [system-flow.yaml, scripts/integration.sh, flai/internal/verify/select.go, flai/internal/closeout/integration_script_test.go, flai/cmd/suites_e2e_test.go]
    test: "TestTheIntegrationScriptsThreeRuns (one core, no -short), TestRepositoryCloseOutStopsAtAFailingScopedIntegrationTier; a real-git test broken on purpose in flai/internal/taskdone failed the scoped run (narrative, Decisions)"
    by: agent-S-1078
    at: 2026-12-29T21:58:53Z
  - criterion: "The fast Go tests the whole tier covered, `go-test` and `settings-index`, still run at the close-out or are covered by the scoped run, so no test the close-out ran for the changed packages before stops running there"
    commit: d1c1cd70166dd8b5fb8fbb25ebc1b45a9a454b7c
    files: [system-flow.yaml, flai/internal/verify/select_test.go]
    test: "The close-out's report: settings-index passed, go-test skipped as covered by integration-changed, which runs the same packages without -short; TestRepositoryRunsIntegrationAndSmokeWholeInTheLaneAlone"
    by: agent-S-1078
    at: 2026-12-29T21:58:53Z
  - criterion: "A story that enters `validate` runs the whole `integration` suite and `smoke` after its rebase over main, a failure there sends it back, and the acceptance from `validate` still needs both passed at the story's head"
    commit: d1c1cd70166dd8b5fb8fbb25ebc1b45a9a454b7c
    files: [design/workflows/board.md, flai/internal/preview/accept.go, flai/cmd/accept_lane_test.go, flai/internal/preview/accept_lane_test.go]
    test: "TestAHandAcceptanceFromTheLaneNeedsTheLanesSuitesPassedAtTheHead, TestTheLaneSuitesGateRefusesAHeadItCannotRead, TestALaneLandingIsRefusedUnlessItsJobVerifiedWhatLands, TestAStateJobWhoseSuiteFailsSendsTheStoryBack; both suites passed run by hand on this branch"
    by: agent-S-1078
    at: 2026-12-29T21:58:53Z
  - criterion: "The whole integration run uses four cores (`-p 4` and `GOMAXPROCS=4`, or what the planner finds equivalent), with its per-package timeout set from a measured run and the figures recorded as S-0722 recorded its own"
    commit: d1c1cd70166dd8b5fb8fbb25ebc1b45a9a454b7c
    files: [scripts/integration.sh, design/system/workflow.md, flai/internal/closeout/integration_script_test.go]
    test: "TestTheIntegrationScriptsThreeRuns (-p 4, GOMAXPROCS=2, -timeout 10m); the timed runs in workflow.md's table: a mean of 3.5 to 3.7 cores at GOMAXPROCS=2, 4.2 to 4.6 at 4"
    by: agent-S-1078
    at: 2026-12-29T21:58:53Z
  - criterion: "`flai test` on a package's paths can run that package's tests without `-short` through the scoped tier, without running the whole suite, and I-0505 and I-0560 are closed with `flai issue close` saying so"
    commit: d1c1cd70166dd8b5fb8fbb25ebc1b45a9a454b7c
    files: [flai/internal/verify/select.go, flai/cmd/test.go, flai/cmd/test_test.go, flai/internal/mcpserver/test.go, design/issues/I-0505-flai-test-runs-a-package-s-real-git-tests-only-through-the-whole-integration.md, design/issues/I-0560-flai-test-on-a-story-s-paths-passes-a-git-backed-test-that-only-the-close-out-s.md]
    test: "TestRepositoryRunsAPackagesRealGitTestsWhenTheScopedSuiteIsNamed, TestFlaiTestSuiteRunsOnlyTheTiersOfTheSuite; flai test --suite integration-changed flai/internal/releaseserver passed; both issues closed naming the command"
    by: agent-S-1078
    at: 2026-12-29T21:58:53Z
  - criterion: "A story that changes neither `flai/**` nor `template/**` runs no more at its close-out or in the lane than it does today"
    commit: d1c1cd70166dd8b5fb8fbb25ebc1b45a9a454b7c
    files: [system-flow.yaml, design/workflows/board.md, flai/internal/verify/select_test.go]
    test: "TestRepositoryRunsIntegrationAndSmokeWholeInTheLaneAlone and TestStaleTiersNamesAScopedTierOnlyForPathsThatSelectIt: the new tier selects flai/** alone, and the lane's runs is unchanged"
    by: agent-S-1078
    at: 2026-12-29T21:58:53Z
  - criterion: "`flai check --strict` passes with the changed workflow file and manifest, and no suite is left that no transition, state, or point names"
    commit: d1c1cd70166dd8b5fb8fbb25ebc1b45a9a454b7c
    files: [system-flow.yaml, design/workflows/board.md, flai/internal/verify/select_test.go]
    test: "The close-out's check step, flai check --strict scoped to the story, passed at the head; every suite is named by a move, the lane's runs, or verify_at but the manual tiers, which run by name"
    by: agent-S-1078
    at: 2026-12-29T21:58:53Z
  - criterion: "An ADR records the new shape and what it changes of ADR-0359, and `design/workflows/board.md`'s prose, `design/system/workflow.md`, `docs/users/flai.md`, and the comments in `scripts/integration.sh` and `scripts/close-out.sh` say what now runs where"
    commit: d1c1cd70166dd8b5fb8fbb25ebc1b45a9a454b7c
    files: [design/adrs/0409-this-repository-runs-its-whole-integration-and-smoke-suites-in-the-validating.md, design/workflows/board.md, design/system/workflow.md, docs/users/flai.md, scripts/integration.sh, scripts/close-out.sh]
    test: "The close-out's markdown and shellcheck tiers passed; two verifier reviews read each file against what runs, and their findings are fixed"
    by: agent-S-1078
    at: 2026-12-29T21:58:53Z
  - criterion: The story's narrative records the integration tier's duration in the lane at four cores beside the one-core median before it, from the verify reports, so the operator can judge the trial
    commit: d1c1cd70166dd8b5fb8fbb25ebc1b45a9a454b7c
    files: [design/system/workflow.md]
    test: "The narrative, wip/agents/S-1078.md, Decisions: 5m33.6s at four cores for flai verify S-1078 --suite integration --all, the lane's command run by hand on this branch, beside one-core medians of 15.9 min (145 close-outs) and 19.8 min (13 lane runs)"
    by: agent-S-1078
    at: 2026-12-29T21:58:53Z
---
# S-1078 The integration and smoke suites run whole only in the validate lane, on four cores, and a close-out runs integration for the changed packages alone

## Goal

A story that changes `flai/**` or `template/**` runs the whole `integration` tier, `go test ./...` on one core, at every close-out round and again when it enters the validate lane. The tier's median rose from 4.0 minutes in early October to 15.3 minutes since 16 December (595 reports in `.flai-cache/verify`). Since 15 December, 64 stories ran it 129 times, about 34.5 hours of test time.

The operator decided on 2026-12-29, in the assistant's conversation:

- The whole `integration` suite and the `smoke` suite run for a story only when it enters `validate` from `review`. The lane's `runs: {suites: [integration, smoke]}` in `design/workflows/board.md` already does that. The close-out before review stops running them.
- The close-out runs integration scoped to the change instead: the Go tests without `-short` for the changed packages and every package of the module that imports them, as `{importers}` selects them for `go-test` and `vet`. `smoke` leaves the close-out entirely.
- The whole run in the lane uses four cores, not one and not every core. The lane's limit is 1, so the reason S-0722 gave for one core, several close-outs at once, does not hold there. Four is a first figure, to see how it affects a host that runs several projects.
- The effect is judged from the timing the verify reports already record. The story adds no measure of host utilisation.

This also gives a story's agent a way to run a package's real-git tests before review without the whole suite, the gap [I-0505](../../../design/issues/I-0505-flai-test-runs-a-package-s-real-git-tests-only-through-the-whole-integration.md) and [I-0560](../../../design/issues/I-0560-flai-test-on-a-story-s-paths-passes-a-git-backed-test-that-only-the-close-out-s.md) record.

## Acceptance criteria

- [x] The close-out of a story that changes `flai/**` or `template/**` runs neither the whole `integration` tier nor `smoke`: its `flai verify` report lists neither as run, and the move to review does not need them
- [x] That close-out runs the Go tests without `-short` for the changed packages and every package that imports them, on one core, and a real-git test that fails in a changed package stops the close-out
- [x] The fast Go tests the whole tier covered, `go-test` and `settings-index`, still run at the close-out or are covered by the scoped run, so no test the close-out ran for the changed packages before stops running there
- [x] A story that enters `validate` runs the whole `integration` suite and `smoke` after its rebase over main, a failure there sends it back, and the acceptance from `validate` still needs both passed at the story's head
- [x] The whole integration run uses four cores (`-p 4` and `GOMAXPROCS=4`, or what the planner finds equivalent), with its per-package timeout set from a measured run and the figures recorded as S-0722 recorded its own
- [x] `flai test` on a package's paths can run that package's tests without `-short` through the scoped tier, without running the whole suite, and I-0505 and I-0560 are closed with `flai issue close` saying so
- [x] A story that changes neither `flai/**` nor `template/**` runs no more at its close-out or in the lane than it does today
- [x] `flai check --strict` passes with the changed workflow file and manifest, and no suite is left that no transition, state, or point names
- [x] An ADR records the new shape and what it changes of ADR-0359, and `design/workflows/board.md`'s prose, `design/system/workflow.md`, `docs/users/flai.md`, and the comments in `scripts/integration.sh` and `scripts/close-out.sh` say what now runs where
- [x] The story's narrative records the integration tier's duration in the lane at four cores beside the one-core median before it, from the verify reports, so the operator can judge the trial

## Tasks
- T-4622 Run scripts/integration.sh whole on four cores, and add a scoped run of named packages on one core, with timeouts from measured runs
- T-4623 An all_only tier whose command holds a placeholder runs for the changed paths in a close-out, and in flai test when its suite is named
- T-4624 Write the ADR that moves the whole integration and smoke suites to the validating lane and scopes the close-out's integration run
- T-4627 An acceptance by hand from the validating lane is refused until the lane's suites passed at the story's head
- T-4628 The close-out runs the scoped tier integration-changed, and the whole integration and smoke suites leave every move before the lane
- T-4629 The design, the guides, the conventions' project additions, and the scripts' comments say what the close-out and the lane now run
- T-4630 Time the lane's integration command at four cores on the story's branch, record it beside the one-core median, and close I-0505 and I-0560

## Notes

Where things stand, as the assistant read them on 2026-12-29:

- `design/workflows/board.md`: the move from in-progress to review has `verify: {suites: all, severity: warn, when: {integration: [...], smoke: [...]}}`; `validate` has `runs: {suites: [integration, smoke], kluster: [deploy, checks]}`; validate to done has `verify: {suites: all, when: ...}`. ADR-0312 §2 says the close-out runs the suites the story's next transitions need, so naming `static` and `behavior` on the move to review should take the other two out of the close-out. This was read, not tried.
- `system-flow.yaml`: `integration` is `all_only`, covers `go-test` and `settings-index`, and runs `scripts/integration.sh -json`. `go-test` runs `{importers}` with `-short`, `-p 1`, and `GOMAXPROCS=1`. The scoped run is a new tier or a change to an existing one; which suite it belongs to decides whether the close-out selects it and the lane does not run it twice.
- `scripts/integration.sh` runs `GOMAXPROCS=1 go test -p 1 -count=1 -timeout 10m`. `make integration` and `flai test integration` call the same script and would get four cores too. The manual `race` tier keeps every core.
- A change to a package most of the module imports, such as `flai/internal/workitem` or `flai/internal/manifest`, selects nearly every package, so the scoped run is close to the whole suite for such a story. That is correct and expected.
- Some tests depend on files no Go import sees, such as `TestSettingsIndexIsComplete` (docs) and `TestEveryListedFlaioverComponentCompilesInTheHarness` (flaiover): D-0515 and I-0304. The whole run in the lane still catches them; the planner decides whether any needs a path of its own at the close-out.
- Several open defects are tests that fail only under host load (I-0246, I-0248, I-0267, I-0317). Four cores may raise their rate. Record an occurrence on the issue; do not go back to one core without asking the operator.
- Since 15 December `integration` failed in 7 of 130 runs and `smoke` in 1 of 121. Those failures move from the close-out to a send-back from the lane, less what the scoped run catches.
- The template's board (`template/root/design/workflows/board.md`) gives `verify: all` and no `when`. Whether the template changes is not decided: this story changes this repository's own file and manifest unless the planner finds the template must follow.
- The merge queue is off for this project and CI keeps its own commands; neither is in scope.

### Planning

Written by planner-S-1078 on 2026-12-29. The plan and one question to the operator are on this story's thread `Plan of S-1078`.

**What the reading of the code changed in the notes above.**

- A close-out runs the suites of the moves out of the state the story is in (`verify.NeededSuites`). Naming suites on the move to review alone would leave a close-out asked for in review, such as Rebase and resolve, running every suite. So the story's move from review to `validate` names the same suites.
- The acceptance keeps `suites: all`. The lane's pull judges a story in review by the acceptance's list, so listing `integration` and `smoke` there would hold every story in review for good. Under `all`, an acceptance by hand from the lane does not notice that the two did not run, so T-4627 adds that gate. `flai serve`'s own landing already needs its state job.
- An `all_only` tier runs with `./...` in a close-out, and `flai test` with paths never runs one. The scoped tier needs both to change, in T-4623, with no new manifest key, since the installed flai reads this manifest.
- The template does not follow. Its board gives `all`, and a project that wants this shape has the worked example of S-0815.
- No Go test gets a path of its own at the close-out. `settings-index` still runs there for the documents it reads. A story that changes only `template/` runs the `template` tier before review and the whole Go suite in the lane: one of the 69 stories verified since 15 December that changed `flai/` or `template/` changed no Go package.
- `{importers}` selects nearly the whole suite for nearly every story, not only for a hub package, since `flai/cmd` and `flai/internal/mcpserver` import almost everything and hold half the test time. Over the 69 stories, by the package times of a one-core batch run of 16 November, it is a median of 85% of the suite, and the changed packages alone 40%. The question on the plan's thread is which the scoped tier takes; T-4628 fits either.
- A lane run writes no verify report. Its time is the `integration` step in `.flai-cache/verify/jobs/S-nnnn.state.json`: a median of 19.8 minutes over 13 runs from 22 to 29 December.

**Layers.** T-4622, T-4623, and T-4624 wait for nothing. T-4627 waits for T-4623. T-4628 waits for T-4622, T-4623, and T-4627. T-4629 waits for T-4624 and T-4628, and T-4630 for T-4628.

**Touches.** The story declared none. Every touch is a file.

- Goal and criteria: `system-flow.yaml`, `design/workflows/board.md`, `scripts/integration.sh`, `scripts/close-out.sh`, `design/system/workflow.md`, `docs/users/flai.md`, and the files of I-0505 and I-0560.
- Co-change (`flai touches suggest`): `docs/users/flai-reference.md`, `design/system/flai-cli.md`, `docs/operators/settings.md`, `scripts/README.md`, `docs/operators/index.md`, `design/system/project-manifest.md`, and `design/adrs/README.md`.
- Design and guides that say what a close-out runs today: `design/system/devex.md`, `design/tech/go.md`, `design/tech/ci.md`, `design/conventions/code-quality.md`, `design/conventions/tooling.md`, `docs/contributors/index.md`, and the `Makefile`.
- Layout: the selection and the acceptance's gate with their tests, under `flai/internal/verify`, `flai/internal/preview`, `flai/internal/manifest`, `flai/internal/mcpserver`, and `flai/cmd`; `scripts/smoke.sh`, `flai/internal/check/check_test.go`, and `flai/internal/mdlint/repo_test.go`, whose comments say where the repository check runs; and `design/issues/summary.md`, which closing an issue writes.
- Left out of what co-change lists: `template/root/scripts/close-out.sh` and `template/CHANGELOG.md`, since the template does not change; `flai/internal/preview/orchestrator.go`, `flai/internal/mergequeue/eligible.go`, and `flai/cmd/verify.go`, which already behave as this needs; and the dashboard's documents, since no page changes.
- The ADR's own file has no name yet: `task_done` adds it.

**After.** None: it reads no open story's output.

**Forecast.** 2h20m. `flai forecast` gives 1h40m: 124 s a unit over 265 large improvement stories, times size 48. Raised by 40m for the whole-suite runs T-4622 and T-4630 time, one on one core near 16 minutes and four or more on four. The delivery moves with it.

**Cost of delay.** 112.50 USD a week, `flai cod`'s figure from the 45m a cycle set on TH-1711, taken as it stands.
- 2026-12-30T00:50:22Z: moved to validate: approved by alex at 2026-12-30T00:12:05Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
