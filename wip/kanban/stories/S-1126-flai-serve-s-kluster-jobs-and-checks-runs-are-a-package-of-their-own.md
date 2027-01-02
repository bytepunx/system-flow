---
id: S-1126
type: story
nature: improvement
title: flai serve's kluster jobs and checks runs are a package of their own
status: backlog
parent: E-0048
owner: agent
created: 2026-12-31T13:01:03Z
updated: 2027-01-02T12:08:20Z
transitions: []
tags: [cli]
topics: [testing, architecture, kluster]
touches: [flai/internal/serve/checks.go, flai/internal/serve/checks_config.go, flai/internal/serve/checks_test.go, flai/internal/serve/checks_thread.go, flai/internal/serve/checks_thread_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_awaited.go, flai/internal/serve/kluster_checks.go, flai/internal/serve/kluster_env.go, flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_requests_test.go, flai/internal/serve/kluster_test.go, flai/internal/serve/kluster_tried.go, flai/internal/serve/serve.go, flai/internal/serve/statejob.go, flai/cmd/checks.go, flai/cmd/serve_checks.go, flai/domains.yaml, design/system/code-domains.md, design/system/flai-cli.md, flai/internal/serve/base.go, flai/internal/serve/base_test.go, flai/internal/serve/imagejob_test.go, flai/internal/serve/jobwait_test.go, flai/internal/serve/lane_land.go, flai/internal/serve/lane_land_test.go, flai/internal/serve/launcher_test.go, flai/internal/serve/operator_text_test.go, flai/internal/serve/statejob_test.go, flai/internal/serve/suites_e2e_test.go, flai/internal/serve/upgrade.go, flai/internal/serve/upgrade_test.go, flai/internal/serve/verifyjob_container.go, flai/internal/serve/verifyjob_test.go, flai/cmd/checks_test.go, flai/cmd/import_commit.go, flai/cmd/serve_actions_test.go, flai/cmd/serve_agent.go, flai/cmd/serve_view.go, design/system/flaiover-dashboard.md, design/system/kluster.md, design/system/project-manifest.md]
after: [S-1122]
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
      seconds: 577
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 74
          output: 51752
          cache_read: 13431841
          cache_write: 444269
          cost: 7.2759
    - kind: orchestrator
      seconds: 231
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 57
          output: 419
          cache_read: 2440454
          cache_write: 437966
          cost: 3.6957
draft: true
cost_of_delay:
  value: 0
  by: system-flow
  at: 2027-01-02T09:34:25Z
forecast:
  duration: 2h
  delivery: 2027-01-03T23:55:00Z
  basis: "Its own forecast of 2h; 28th in the pull order with an in-progress limit of 2, behind S-1148, S-1160, S-1167, S-1159, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124 and S-1125."
  by: flai
  at: 2027-01-02T12:08:20Z
---
# S-1126 flai serve's kluster jobs and checks runs are a package of their own

## Goal

A story that changes how a story's namespace is deployed, checked, or torn down tests the kluster pass alone. It no longer runs the tests of the agents, the roles, and the validating lane.

## Acceptance criteria

- [ ] A package holds the kluster pass, the requests of a story's agent, the namespaces it tried, and the checks runs with their configuration and thread. It imports the base and launcher packages, and not `serve` or the jobs.
- [ ] What the state job and the lane need of it, such as a deploy's or a checks run's state, is an interface or exported functions listed in `code-domains.md`.
- [ ] Behaviour is unchanged. Every test function of the moved files still exists and passes, in the package of the code it tests, and the narrative holds the count before and after.
- [ ] A test in `serve` covers the boundary: a state job that waits on a deploy goes on when the deploy ends, and stops when it fails.
- [ ] `flai/domains.yaml` holds the package, and the domain check passes with no new exception.
- [ ] `code-domains.md` has this split's row in its table of figures: the packages and test time a change to the kluster pass selects, before and after, against the target named there. If the target is not met, the operator has decided on a thread whether the split is kept.

## Tasks
- T-4828 The kluster pass, its requests, and the checks runs move to a package over the base and the launcher
- T-4829 The figures of the kluster split and the interface it offers go into code-domains.md
- T-4853 The kluster pass and the checks runs take what they use of serve, the lane, and the upgrade through their own options, and their tests stand on a lab of their own

## Notes

- Move, do not rewrite.
- Land it while no other story that changes `serve` is in progress.

### Planning

**Dropped. Do not finalize this story.** The delegate decided it for the operator on TH-1826, 2027-01-02. The planner may not cancel a story, so it waits in the backlog until the operator does.

- **Why:** S-1117 measured a mean saving of 5 s a story. The tests take 7 s. E-0048 keeps a split only if it moves its target, and the test time of one story's own close-outs varies by more.
- `design/system/code-domains.md` has the figures. S-1129 judges it again with the other parts that remain.
- Cost of delay 0 USD a week, since it is not to be built.

What follows was planned on 2026-12-31 by planner-E-0048, and revisited the same day by planner-S-1126. TH-1815 summarises the plan, which the orchestrator approved there.

- `after` S-1122: the checks start and stop their processes, and find a container's image, through the launcher, with `Started`, `Detach`, `TerminateGroup`, and `containerImageJudged`. So this package imports the one S-1122 writes. Through it, it also has S-1119's base.
- Layers, one task each, since the first two change one Go package: T-4853 cuts what crosses, inside `serve`; T-4828 moves the files; T-4829 measures.
- What crosses, counted again by a scan of the names each file uses:
  - The pass takes the whole `Options` of `serve`, holds its `jobDrain`, and calls three functions of the lane to send a story back out of it. Three methods on `Dir` stand in `checks_thread.go`. No task named these, so T-4853 is new.
  - The jobs use four functions of the pass, all in `statejob.go`: `klusterSkip`, `readKlusterTried`, `checksFailureTitle`, and `klusterFailureTitle`.
  - The close-out job also uses three helpers `checks.go` defines: `exitCodeOf` and `terminateThenKill` in `verifyjob.go`, and `containerImageAsked` in `verifyjob_container.go`.
  - 17 tests of the files that move stand on a lab of the jobs, the roles, or the upgrade.
- What there is to gain, for S-1117 to check:
  - In eight whole runs of 15 and 16 November, the tests of these files took 2.6 to 3.2 s of the 61 to 66 s of `serve`'s. So a story that changes the pass alone saves nearly all of `serve`'s time, and one that changes another part of `serve` saves about 3 s. 63 of the 133 tests in these files existed then, so their share may be larger today.
  - How to check the 3 s: `scripts/test-cost.sh` prints one time for the whole of `serve`. S-1117's agent sums the times of the tests in this story's four test files, from the `go test -json` output of the same run.
  - Of the 90 stories that changed `serve` in December, 22 changed these files, and 10 changed nothing else in `serve`. 8 of the 10 landed in the week of 7 December, and one since 21 December.
- Whether to build it is the operator's decision, to be asked on a new thread once S-1117 is accepted, with its figures. The planner recommends dropping it if they confirm the ones above. S-1127 would then take the four functions as options, move the three helpers itself, and name S-1122 in its `after`. S-1127 stays as it is until then.
- Decided on TH-1815: the first part of T-4828's Work went to T-4853, and three touches were dropped.
- Touches, all files:
  - Declared by planner-E-0048 and kept: the pass's files are layout, `statejob.go` uses its names, and `flai/cmd/checks.go` and `flai/cmd/serve_checks.go` name the checks. `hostmigrate.go`, `lane.go`, and `resolvejob.go` were dropped as TH-1815 approved: the first two name nothing of the pass, and the third uses only `carriedActions`, which S-1119 puts in the base.
  - Added as layout: `base.go`, `lane_land.go`, `upgrade.go`, and `verifyjob_container.go` hold what crosses.
  - Added as callers: three more files of `flai/cmd` with two tests, which name the checks, and the tests of `serve` that make a pass or use its helpers. `launcher_test.go` and `base_test.go` come from S-1122 and S-1119.
  - Added as a guard: `operator_text_test.go` reads `flai/internal/serve` by folder and names four of the functions that move.
  - Added as design: `flaiover-dashboard.md`, `kluster.md`, and `project-manifest.md` name files or functions that move.
  - Left out: the new package's folder, which S-1117 names, and the launcher's files, which S-1122 moves to a folder S-1117 names. The documents `flai touches suggest` lists, such as `docs/users/flai.md`, change with a command, and this story changes none. A comment in `flaiover/src/lib/settings.ts` names `ResolveProjectChecks` without its package, so it stays true.
- Forecast 2h, up from 1h30m. The size `flai forecast` counts, 42 files and 6 criteria at 128 s each, gives 1h43m. One run of the whole module's tests for the figures adds about 13 minutes, rounded up.
- Delivery 2027-01-03T06:49:00Z is the playout's 06:32, moved by that difference. It counts the stories ahead at an in-progress limit of 1, and no wait for a finalized draft or an answer.
