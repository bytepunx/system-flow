---
id: S-1126
type: story
nature: improvement
title: flai serve's kluster jobs and checks runs are a package of their own
status: backlog
parent: E-0048
owner: agent
created: 2026-12-31T13:01:03Z
updated: 2026-12-31T13:20:53Z
transitions: []
tags: [cli]
topics: [testing, architecture, kluster]
touches: [flai/internal/serve/checks.go, flai/internal/serve/checks_config.go, flai/internal/serve/checks_test.go, flai/internal/serve/checks_thread.go, flai/internal/serve/checks_thread_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_awaited.go, flai/internal/serve/kluster_checks.go, flai/internal/serve/kluster_env.go, flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_requests_test.go, flai/internal/serve/kluster_test.go, flai/internal/serve/kluster_tried.go, flai/internal/serve/serve.go, flai/internal/serve/statejob.go, flai/internal/serve/resolvejob.go, flai/internal/serve/lane.go, flai/internal/hostmigrate/hostmigrate.go, flai/cmd/checks.go, flai/cmd/serve_checks.go, flai/domains.yaml, design/system/code-domains.md, design/system/flai-cli.md]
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
    - kind: orchestrator
      seconds: 4
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 1
          output: 5
          cache_read: 43594
          cache_write: 10148
          cost: 0.0689
draft: true
forecast:
  duration: 1h30m
  delivery: 2027-01-03T08:46:00Z
  basis: "Its own forecast of 1h30m; 31st in the pull order with an in-progress limit of 1, behind S-1102, S-1096, S-1105, S-1108, S-1113, S-1014, S-0241, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1111, S-1114, S-1115, S-1116, S-1117, S-1118, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124 and S-1125."
  by: flai
  at: 2026-12-31T13:20:53Z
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

## Notes

- Move, do not rewrite.
- Land it while no other story that changes `serve` is in progress.

### Planning

Planned on 2026-12-31 by planner-E-0048.

- `after` S-1122: the kluster files use 19 names of the launcher, such as `Started`, `containerImage`, and `TerminateGroup`, so this package imports the one S-1122 writes.
- By the planner's reading the pass uses 14 names of the base, 5 of the strategic files, and 4 each of the job, forge, and host files. The job files use 9 of its names, and the launcher files 5. Those two directions make a cycle unless the names both sides use, such as `carriedActions` and `exitCodeOf`, move below both.
- `kluster.go` is among the files of `serve` most stories changed in December, 13 of 169. The part is 4,100 lines of source and 6,400 of tests.
- Touches: the pass's files are layout. The three job files read its state. `hostmigrate.go`, `flai/cmd/checks.go`, and `flai/cmd/serve_checks.go` use its exported names.
- Forecast 1h30m, against the 1h2m `flai forecast` gives from the touches and the criteria. It is a move of 10,500 lines on a way already set, with a cycle with the jobs to break first.
- Delivery 2027-01-03T07:51:00Z is the playout's, moved by that difference. It counts the stories ahead at an in-progress limit of 1, and no wait for a finalized draft or an answer.
- Cost of delay: no value yet. `flai cod` refuses while E-0048 has no input. TH-1802 recommends `time_lost_per_cycle: 8h` on the epic.
