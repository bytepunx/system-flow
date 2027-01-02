---
id: S-1127
type: story
nature: improvement
title: flai serve's close-out, rebase, and lane jobs and its merge queue pass are a package of their own
status: backlog
parent: E-0048
owner: agent
created: 2026-12-31T13:01:34Z
updated: 2027-01-02T12:36:52Z
transitions: []
tags: [cli]
topics: [testing, architecture, acceptance]
touches: [flai/internal/serve/autoresolve.go, flai/internal/serve/autoresolve_test.go, flai/internal/serve/jobwait.go, flai/internal/serve/jobwait_test.go, flai/internal/serve/jobwatch.go, flai/internal/serve/jobwatch_test.go, flai/internal/serve/landrebase_test.go, flai/internal/serve/landsync.go, flai/internal/serve/landsync_test.go, flai/internal/serve/lane.go, flai/internal/serve/lane_land.go, flai/internal/serve/lane_land_test.go, flai/internal/serve/lane_restart.go, flai/internal/serve/lane_restart_test.go, flai/internal/serve/lane_rework_test.go, flai/internal/serve/lane_test.go, flai/internal/serve/mergequeue.go, flai/internal/serve/mergequeue_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_flai_test.go, flai/internal/serve/statejob_test.go, flai/internal/serve/suites_e2e_test.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_container.go, flai/internal/serve/verifyjob_test.go, flai/internal/serve/serve.go, flai/internal/serve/merger.go, flai/internal/serve/upgrade.go, flai/domains.yaml, design/system/code-domains.md, design/system/flai-cli.md, flai/internal/serve/closeoutcontinue.go, flai/internal/serve/closeoutcontinue_test.go, flai/internal/serve/landsync_edits.go, flai/internal/serve/landsync_edits_test.go, flai/internal/serve/mergestall.go, flai/internal/serve/mergestall_test.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/assistantwatch.go, flai/internal/serve/assistantwatch_test.go, flai/internal/serve/base.go, flai/internal/serve/base_test.go, flai/internal/serve/formula_schedule.go, flai/internal/serve/imagecheck_test.go, flai/internal/serve/imagejob_test.go, flai/internal/serve/jobs_test.go, flai/internal/serve/launcher_test.go, flai/internal/serve/merger_test.go, flai/internal/serve/operator_text_test.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_test.go, flai/internal/serve/orchestrate_timeout.go, flai/internal/serve/role.go, flai/internal/serve/tier_schedule.go, flai/internal/serve/upgrade_test.go, flai/internal/serve/upgradewatch_test.go, design/system/flaiover-dashboard.md, design/system/server-performance.md, design/system/strategic-agents.md, design/system/workflow-agents.md, docs/contributors/index.md]
after: [S-1126]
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
      seconds: 580
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 76
          output: 54417
          cache_read: 13748669
          cache_write: 453778
          cost: 7.4686
    - kind: orchestrator
      seconds: 244
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 38
          output: 285
          cache_read: 2238948
          cache_write: 262166
          cost: 3.2107
draft: true
cost_of_delay:
  value: 0
  by: system-flow
  at: 2027-01-02T09:34:26Z
forecast:
  duration: 2h45m
  delivery: 2027-01-04T05:40:00Z
  basis: "Its own forecast of 2h45m; 29th in the pull order with an in-progress limit of 2, behind S-1148, S-1167, S-1159, S-1166, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125 and S-1126."
  by: flai
  at: 2027-01-02T12:36:52Z
---
# S-1127 flai serve's close-out, rebase, and lane jobs and its merge queue pass are a package of their own

## Goal

A story that changes the close-out job, the rebase and resolve job, the validating lane, or the merge queue pass tests the jobs alone. These are the parts of `serve` where a mistake sends other stories back, so they gain most from a short run of all their tests.

## Acceptance criteria

- [ ] A package holds the close-out, state, and rebase-and-resolve jobs, what asks for them, the lane, the sync when main moves, and the merge queue pass. It imports the base, launcher, and kluster packages, and not `serve` or the roles.
- [ ] What the roles, the upgrade, and the restart need of the jobs is an interface or exported functions listed in `code-domains.md`.
- [ ] Behaviour is unchanged. Every test function of the moved files still exists and passes, in the package of the code it tests, and the narrative holds the count before and after. A job file an older flai serve left is still read.
- [ ] A test in `serve` covers the boundary: a story that enters the lane is rebased, verified, and landed through `serve`'s own look, and one whose suite fails is sent back.
- [ ] `flai/domains.yaml` holds the package, and the domain check passes with no new exception.
- [ ] `code-domains.md` has this split's row in its table of figures: the packages and test time a change to the jobs selects, before and after, against the target named there. If the target is not met, the operator has decided on a thread whether the split is kept.

## Tasks
- T-4830 What the jobs and the strategic roles use of each other moves below both or is passed in
- T-4831 The job, lane, and merge queue files and their tests move to a package of their own
- T-4832 The figures of the jobs split and the interface it offers go into code-domains.md
- T-4854 The jobs and the merge queue pass take what they use of serve, the upgrade, and the launcher through options of their own
- T-4855 The jobs' tests stand on labs of their own, and those that run a job with the merger, the upgrade, or the launcher stay with serve

## Notes

- Move, do not rewrite.
- Land it while no other story that changes `serve` is in progress.

### Planning

**Dropped. Do not finalize this story.** The delegate decided it for the operator on TH-1826, 2027-01-02. The planner may not cancel a story, so it waits in the backlog until the operator does.

- **Why:** S-1117 measured a mean saving of 4 s a story. The tests take 6 s. What S-1128 needs of T-4830 is in T-4968 now. E-0048 keeps a split only if it moves its target, and the test time of one story's own close-outs varies by more.
- `design/system/code-domains.md` has the figures. S-1129 judges it again with the other parts that remain.
- Cost of delay 0 USD a week, since it is not to be built.

What follows was planned on 2026-12-31 by planner-E-0048, and revisited the same day by planner-S-1127. TH-1816 summarises the plan, which the orchestrator approved there.

- `after` S-1126: the state job reads what the kluster pass recorded, through `klusterSkip`, `readKlusterTried`, `checksFailureTitle`, and `klusterFailureTitle`. So this package imports the one S-1126 writes. Through it, it also has S-1122's launcher and S-1119's base.
- Layers, one task each, since all but the last change one Go package: T-4830 cuts what the jobs and the roles use of each other; T-4854 cuts the options, the drain, and the launcher; T-4855 sorts the tests; T-4831 moves the files; T-4832 measures. The first three leave `serve` working. If the story grows past a few sessions, cut it after the third.
- What crosses, counted again by a scan of the names each file uses:
  - The jobs use six names of the roles that S-1119 leaves there: `queueBatches`, `timeoutText`, `servesRoot`, `hostActionOff`, `MergerCanRun`, and, since S-1102, the reading of a stalled merge in `mergestall.go`. That file holds the merger's half and the job's.
  - The jobs take the whole `Options` of `serve`, hold its `jobDrain`, and read its `Dir` in four places. No task named these, so T-4854 is new.
  - They use four functions of the kluster pass, not the nine names first counted, and three helpers of `checks.go`, which S-1126 moves below both.
  - 16 of their 229 tests make the merger's watch, a launcher, the upgrade, or the image jobs. T-4855 is new for these.
- The part is 8,200 lines of source and 14,700 of tests.
- What there is to gain, for S-1117 to check:
  - Of the 90 stories that changed `serve` in December, 33 changed these files, in every week of the month. 12 of them changed nothing else in `serve`, and 7 of those 12 also `flai/cmd`.
  - The time of these tests today is not known. In eight whole runs of 15 and 16 November, 40 to 43 of them existed and took 1.5 s of the 61 to 66 s of `serve`'s.
- If S-1126 is dropped, as its planner recommends should S-1117 confirm its figures, this story names S-1122 in `after`, takes the four functions as options, and moves the three helpers itself. T-4854's Notes say so. It stays as it is until the operator decides.
- S-1121 is not in `after`, though it moves the thread of a stopped rebase, which the jobs write, out of `resolvejob.go`. The pull order puts it earlier. T-4854's Notes say what this story does should it come first.
- Touches, all files:
  - Declared by planner-E-0048 and kept: the jobs' files are layout, with the tests that follow a story through them. The other files of `serve` use the jobs' names. Five were dropped as TH-1816 approved, since the story changes none of them: `requests.go`, its test, `restart.go`, `review_wait_test.go`, and `orchestrate_reasons.go`.
  - Added as layout: `closeoutcontinue.go`, `landsync_edits.go`, and `mergestall.go`, with their tests, which S-1102 added on the day of the plan. `base.go`, `base_test.go`, and `launcher_test.go` come from S-1119 and S-1122. `jobs_test.go` is new, for the boundary test and the tests that run two parts.
  - Added as callers and definers: `orchestrate.go`, `orchestrate_timeout.go`, `role.go`, `assistantwatch.go`, and the schedules of formulas and test tiers, with the test files of `serve` that use the jobs' names or test helpers.
  - Added as a guard: `operator_text_test.go` reads `flai/internal/serve` by folder and names four functions that move.
  - Added as design and docs: `flaiover-dashboard.md`, `server-performance.md`, `strategic-agents.md`, `workflow-agents.md`, and `docs/contributors/index.md` name files that move.
  - Left out: the new package's folder, which S-1117 names, and the files of the launcher, the base, and the kluster pass, which will be in folders S-1117 names. `flai/cmd` keeps its names through `base.go`. The documents `flai touches suggest` lists, such as `docs/users/flai.md`, change with a command, and this story changes none.
- Forecast 2h45m, up from 2h30m. The size `flai forecast` counts, 63 files and 6 criteria at 128 s each, gives 2h27m. One run of the whole module's tests for the figures adds about 13 minutes, rounded up.
- Delivery 2027-01-03T12:08:00Z is the playout's 11:50, moved by that difference. It counts the stories ahead at an in-progress limit of 1, and no wait for a finalized draft or an answer.
