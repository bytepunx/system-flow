---
id: S-1127
type: story
nature: improvement
title: flai serve's close-out, rebase, and lane jobs and its merge queue pass are a package of their own
status: backlog
parent: E-0048
owner: agent
created: 2026-12-31T13:01:34Z
updated: 2026-12-31T13:27:00Z
transitions: []
tags: [cli]
topics: [testing, architecture, acceptance]
touches: [flai/internal/serve/autoresolve.go, flai/internal/serve/autoresolve_test.go, flai/internal/serve/jobwait.go, flai/internal/serve/jobwait_test.go, flai/internal/serve/jobwatch.go, flai/internal/serve/jobwatch_test.go, flai/internal/serve/landrebase_test.go, flai/internal/serve/landsync.go, flai/internal/serve/landsync_test.go, flai/internal/serve/lane.go, flai/internal/serve/lane_land.go, flai/internal/serve/lane_land_test.go, flai/internal/serve/lane_restart.go, flai/internal/serve/lane_restart_test.go, flai/internal/serve/lane_rework_test.go, flai/internal/serve/lane_test.go, flai/internal/serve/mergequeue.go, flai/internal/serve/mergequeue_test.go, flai/internal/serve/requests.go, flai/internal/serve/requests_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/review_wait_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_flai_test.go, flai/internal/serve/statejob_test.go, flai/internal/serve/suites_e2e_test.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_container.go, flai/internal/serve/verifyjob_test.go, flai/internal/serve/serve.go, flai/internal/serve/merger.go, flai/internal/serve/orchestrate_reasons.go, flai/internal/serve/upgrade.go, flai/internal/serve/restart.go, flai/domains.yaml, design/system/code-domains.md, design/system/flai-cli.md]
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
    - kind: orchestrator
      seconds: 4
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 0
          output: 5
          cache_read: 43594
          cache_write: 10148
          cost: 0.0689
draft: true
forecast:
  duration: 2h30m
  delivery: 2027-01-03T06:38:00Z
  basis: "Its own forecast of 2h30m; 32nd in the pull order with an in-progress limit of 1, behind S-1102, S-1096, S-1105, S-1108, S-1113, S-1014, S-1117, S-0241, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1111, S-1114, S-1115, S-1116, S-1118, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125 and S-1126."
  by: flai
  at: 2026-12-31T13:27:00Z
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

## Notes

- Move, do not rewrite.
- Land it while no other story that changes `serve` is in progress.

### Planning

Planned on 2026-12-31 by planner-E-0048.

- `after` S-1126: the jobs start and wait for the kluster pass's deploys and checks, by the planner's reading through 9 of its names, so this package imports the one S-1126 writes. Through it, it also has S-1122's launcher and S-1119's base.
- By the same reading the jobs use 14 names of the launcher, 13 of the base, 7 of the strategic files, and 5 of the forge files. The strategic files use 10 of theirs. The 7, among them `queueBatches`, `hostActionOff`, and `MergerCanRun`, must move below both or be passed in, or the two parts make a cycle.
- The part is 7,300 lines of source and 11,900 of tests. `statejob.go`, `verifyjob.go`, and `resolvejob.go` are each among the files of `serve` most stories changed in December, 11 to 13 of 169.
- Touches: the jobs' files are layout, with the three tests that follow a story through them. The other files of `serve` use the jobs' names.
- Forecast 2h30m, against the 1h34m `flai forecast` gives from the touches and the criteria. It is a move of 19,200 lines, with a cycle with the roles to break first and the lane's end-to-end tests to run.
- Delivery 2027-01-03T12:16:00Z is the playout's, moved by that difference. It counts the stories ahead at an in-progress limit of 1, and no wait for a finalized draft or an answer.
- Cost of delay: no value yet. `flai cod` refuses while E-0048 has no input. TH-1802 recommends `time_lost_per_cycle: 8h` on the epic.
