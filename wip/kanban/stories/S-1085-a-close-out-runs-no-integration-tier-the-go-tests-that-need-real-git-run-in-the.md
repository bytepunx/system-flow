---
id: S-1085
type: story
nature: improvement
title: "A close-out runs no integration tier: the Go tests that need real git run in the validate lane alone"
status: backlog
owner: alex
created: 2026-12-30T03:04:30Z
updated: 2026-12-30T03:54:31Z
transitions: []
tags: [cli]
topics: [testing, verify, workflow]
touches: [design/workflows/board.md, system-flow.yaml, design/system/workflow.md, design/adrs, design/adrs/README.md, flai/internal/verify/select_test.go, flai/cmd/suites_e2e_test.go, flai/internal/serve/statejob_test.go, flai/internal/closeout/integration_script_test.go, design/system/project-manifest.md, design/system/devex.md, design/system/server-performance.md, design/system/workflow-agents.md, design/tech/go.md, design/conventions/code-quality.md, design/conventions/tooling.md, docs/contributors/index.md, docs/operators/index.md, docs/users/flai.md, scripts/close-out.sh, scripts/integration.sh, scripts/README.md]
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
      seconds: 505
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 60
          output: 34770
          cache_read: 9582151
          cache_write: 401075
          cost: 5.8207
    - kind: orchestrator
      seconds: 154
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 36
          output: 296
          cache_read: 1293046
          cache_write: 298227
          cost: 1.9959
cost_of_delay:
  inputs:
    time_lost_per_cycle: 45m
    by: orchestrator
    at: 2026-12-30T03:10:10Z
  value: 112.5
  by: planner-S-1085
  at: 2026-12-30T03:10:28Z
forecast:
  duration: 1h25m
  delivery: 2026-12-30T18:18:00Z
  basis: flai's 1h3m, a median of 125 s a unit over 268 large improvement stories times size 30, raised by 22m for a second close-out round after the verifier's review.
  by: planner-S-1085
  at: 2026-12-30T03:10:28Z
finalized:
  by: alex
  at: 2026-12-30T03:54:31Z
---
# S-1085 A close-out runs no integration tier: the Go tests that need real git run in the validate lane alone

## Goal

S-1078 ([ADR-0409](../../../design/adrs/0409-this-repository-runs-its-whole-integration-and-smoke-suites-in-the-validating.md)) moved the whole `integration` and `smoke` suites to the validate lane and gave the close-out a scoped tier, `integration-changed`: the Go tests without `-short` of the changed packages and every package that imports them, on one core. That scoped run is hardly shorter than the whole suite, since most stories change a package `flai/cmd` or `flai/internal/mcpserver` imports. The two close-outs since took 13.5 and 15.5 minutes in it (S-1078, S-1067, `.flai-cache/verify`), against 18.4 to 20.5 minutes for the whole tier before, and D-0819 puts its median at 16.8 minutes. The whole suite takes 4m11s in the lane on four cores.

The operator decided on 2026-12-30, in the assistant's conversation:

- The close-out stops using any integration tier. `integration` stays for the validate stage only, for now.
- This is the first step, to make stories faster before any more large work. A new approach that lets each project control its quality and test gates and where they run comes after this story is accepted, and is not in this story's scope.

## Acceptance criteria

- [ ] The close-out of a story that changes `flai/**`, in progress or in review, runs neither `integration-changed` nor `integration`: its `flai verify` report lists neither as run, and neither the move to review nor the move from review to `validate` needs them
- [ ] The close-out still runs the `static` and `behavior` suites its paths select, and a failing `-short` Go test in a changed package or one that imports it still stops the close-out
- [ ] A story that enters `validate` still runs the whole `integration` suite and `smoke` after its rebase over main, a failure there sends it back, and the acceptance from `validate` still needs both passed at the story's head
- [ ] A real-git test broken by a story's change is found in the lane and sends the story back with the failing test named, shown by a test or by one tried run recorded in the narrative
- [ ] `flai check --strict` passes with the changed workflow file and manifest, and no suite or tier is left that no transition, state, point, or documented command names
- [ ] A new ADR records the shape and what it changes of ADR-0409, and `design/workflows/board.md`'s prose, `design/system/workflow.md`, `docs/users/flai.md`, and the comments in `scripts/integration.sh` and `scripts/close-out.sh` say what now runs where
- [ ] The tests that hold the repository's shape, `TestRepositoryRunsIntegrationAndSmokeWholeInTheLaneAlone` and the `TestRepositoryCloseOut` tests, hold the new one
- [ ] The story's narrative records its own close-out's duration by step beside the figures in the Goal, from its verify report, so the operator can judge the change

## Tasks
- T-4659 The moves before the lane name static and behavior alone, and go-test takes the scoped tier's place in the close-out
- T-4660 Write the ADR that takes the Go tests that need real git out of the close-out and leaves them to the validating lane
- T-4661 The design, the guides, the conventions' project additions, and the scripts' comments say that a real-git test first runs in the lane
- T-4662 Time the story's own close-out by step and record it in the narrative beside the figures in the Goal

## Notes

Where things stand, as the assistant read them on 2026-12-30. This was read, not tried.

- `design/workflows/board.md`: the story's moves from in-progress to `review` and from `review` to `validate` give `verify: {suites: [static, behavior, integration-changed], severity: warn}`. Taking `integration-changed` out of both lists takes it out of the close-out, since a close-out runs the suites of the moves out of the state its story is in. `validate` keeps `runs: {suites: [integration, smoke], kluster: [deploy, checks]}` and the acceptance keeps `suites: all`.
- `system-flow.yaml`: `integration-changed` is a suite of its own with one tier, which covers `go-test` and is covered by `integration`. Once the close-out does not select it, nothing covers `go-test` there, so `go-test` runs: `go test -short -p 1` at `GOMAXPROCS=1` for the changed packages and their importers. The whole suite that way took 780 s against 1155 s without `-short` (workflow.md, "What a close-out's Go tests run"), so for a story whose importers are nearly the whole module the close-out's Go tests may still take 10 minutes or more. Whether this story also narrows or speeds up `go-test` in the close-out is the operator's to decide before it is finalized; the criteria above do not ask for it.
- Whether the `integration-changed` tier stays in the manifest, for `flai test --suite integration-changed <paths>` between tasks (I-0505 and I-0560 were closed on it), or is removed, is for the planner. If it stays, `flai check` must not report a suite no transition names; if it goes, I-0505's gap opens again and the story says so.
- S-1078 added a gate: an acceptance by hand from the lane is refused until the lane's suites passed at the story's head. It stands and now carries more, since the lane is the first place a real-git test runs.
- Since 15 December `integration` failed in 7 of 130 close-out runs. Those failures become send-backs from the lane, after review.
- The template's board gives `verify: all`; it is not in scope. The merge queue is off for this project and CI keeps its own commands; neither is in scope.

### Planning

Written by planner-S-1085 on 2026-12-30. The plan and its question to the operator are on this story's plan thread.

**What the reading of the code settled.**

- The `integration-changed` tier stays, in no close-out, for `flai test --suite integration-changed <paths>`. With the lane the first place a real-git test runs, that command is the one way to run one before review. `flai check` does not report its suite: `workflow.suite-unnamed` passes over a file that names `all` anywhere, as the acceptance and `verify_at` do. The guides name the command, which criterion 5 allows.
- `go-test` selects only Go files and `testdata`, where `integration-changed` selects `flai/**`. A story that changes only an embedded file, such as `flai/internal/workflow/baseline/board.md` or a baseline role file, would close out with none of its package's tests. T-4659 has `go-test` select `flai/**`, so that criterion 2 holds for it.
- `integration-changed` runs beside `flaiover`, being marked `parallel`; `go-test` does not. Of the 72 stories verified since 15 December that changed Go code in `flai/`, 34 also changed `flaiover/`, whose tier has a median of 5.1 minutes. With `go-test` before it, such a close-out would take about as long as today. T-4659 marks `go-test` `parallel` and moves it beside `flaiover`.
- By the ratio of 780 s to 1155 s, `go-test` should take about 11 minutes where the scoped run's median is 16.8. This is an estimate: no verify report since 15 December has `go-test` run on its own.

**Layers.** T-4659 and T-4660 wait for nothing and share no path. T-4661 waits for both, since it describes the one and links the other. T-4662 waits for all three, since it times the finished branch.

**Touches.** Every touch is a file but `design/adrs`.

- Declared: `design/workflows/board.md`, `system-flow.yaml`, `design/system/workflow.md`, and `design/adrs`. The folder `design/adrs` stays because the new ADR's file has no name yet. It is one of the shared paths, so it holds no other story.
- Goal and criteria: `docs/users/flai.md`, `scripts/integration.sh`, `scripts/close-out.sh`, `flai/internal/verify/select_test.go`, and `flai/cmd/suites_e2e_test.go`; and `flai/internal/serve/statejob_test.go` for criterion 4.
- Files that name `integration-changed` (`flai touches suggest --refs`): `design/system/project-manifest.md`, `design/system/devex.md`, `design/system/server-performance.md`, `design/system/workflow-agents.md`, `design/conventions/code-quality.md`, `design/conventions/tooling.md`, `docs/contributors/index.md`, and `docs/operators/index.md`.
- Layout: `scripts/README.md`, `design/tech/go.md`, and `flai/internal/closeout/integration_script_test.go`, which say what the close-out runs without naming the tier; and `design/adrs/README.md`, the ADR index.
- Left out: `flai/cmd/test.go` and `docs/users/flai-reference.md`, which name the tier only as an example of a run by its suite; ADR-0409, which is accepted and does not change; and the rest that co-change lists, such as `design/system/flai-cli.md`, `docs/operators/settings.md`, and `template/CHANGELOG.md`, since no command, setting, or template file changes.
- `wip/agents/S-1085.md` is T-4662's touch alone.

**After.** None: S-1078 is accepted, and this story reads no open story's output. S-1067 changes some of the same documents, which a trial merge judges.

**Forecast.** 1h25m. `flai forecast` gives 1h3m: 125 s a unit over 268 large improvement stories, times size 30. Raised by 22m for a second close-out round after the verifier's review. S-1078, the larger story before this one, was forecast at 2h20m and took 3h, much of it in close-out rounds. The delivery moves with it.

**Cost of delay.** 112.50 USD a week, `flai cod`'s figure from the 45m a cycle the orchestrator set on TH-1743, taken as it stands. It counts none of the time an agent waits through a close-out.
