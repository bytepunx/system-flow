---
id: S-0884
type: story
nature: remediation
title: A checks run's state, cancel file, and log are kept under its project, so a story ID two projects share no longer shares a run
status: done
parent: E-0037
owner: alex
created: 2026-12-08T03:13:33Z
updated: 2026-12-08T04:52:04Z
transitions:
  - to: ready
    at: 2026-12-08T03:43:11Z
    by: alex
  - to: in-progress
    at: 2026-12-08T03:43:16Z
    by: agent-S-0884
  - to: review
    at: 2026-12-08T04:50:40Z
    by: agent-S-0884
  - to: done
    at: 2026-12-08T04:52:04Z
    by: orchestrator
tags: [flai]
topics: [checks, kluster]
touches: [flai/internal/serve/checks.go, flai/internal/serve/checks_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go, flai/cmd/checks.go, flai/cmd/checks_test.go, flai/internal/hostapi/writes_host.go, flai/internal/hostapi/writes_test.go, flai/internal/hostapi/logs.go, flai/internal/hostapi/logs_test.go, design/system/kluster.md, design/system/flai-cli.md, docs/operators/index.md, docs/operators/runbooks/backup.md, docs/users/flai.md, flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_requests_test.go, docs/users/flai-reference.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4051
  priced_by: harness
  turns:
    - day: 2026-12-08
      ceremony: 2
      work: 47
  models:
    - model: claude-opus-5-5
      input: 298
      output: 81195
      cache_read: 18897063
      cache_write: 726383
      cost: 9.9032
  strategic:
    - kind: orchestrator
      seconds: 119
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 36
          output: 324
          cache_read: 1107371
          cache_write: 239461
          cost: 0.4453
        - model: claude-sonnet-5-5
          input: 8
          output: 100
          cache_read: 77298
          cache_write: 35854
          cost: 0.0942
forecast:
  duration: 1h30m
  delivery: 2026-12-08T04:50:00Z
  basis: "flai forecast's 27m (median 122 s per unit over 95 done large-band remediation stories on claude-opus-5-5, size 13), raised to 1h30m: the change runs through serve, cmd, and hostapi with a two-project concurrency test, and its close-out runs flai's integration and smoke tiers and flaiover's tests of the built flai"
  by: planner-E-0037
  at: 2026-12-08T03:17:43Z
finalized:
  by: alex
  at: 2026-12-08T03:42:55Z
---
# S-0884 A checks run's state, cancel file, and log are kept under its project, so a story ID two projects share no longer shares a run

## Goal

A checks run is kept under the project it ran for. Its state, cancel file, and log live in the project's `.flai-cache`, keyed by story there, as the close-out's and the merge queue's state are, in place of `~/.flai/serve/checks/<story>.json`, `<story>.cancel`, and `<story>-<time>.log` beside the host configuration. So two projects served by one `flai serve`, each with a story `S-0007`, each run, read, cancel, and tail their own run, and neither refuses the other's run as one already running.

## Acceptance criteria

- [x] A checks run writes its state, cancel file, and log under the main checkout's `.flai-cache` of the project it ran for, and nothing under the host's serve folder
- [x] Two projects with a story of the same ID can run their checks at once; each run's state and log are its own, and a cancel in one stops only its own run, with a test that proves it
- [x] `flai checks status`, `cancel`, and `tail` in a project read that project's run, and the host API's `checks.status`, `checks.tail`, `checks.run`, and `checks.cancel` read and write the run of the project the request names
- [x] The kluster pass's checks run and the namespace record's `checks_log` name the run kept under the project, and the dashboard's `log.read` reads that log
- [x] `design/system/kluster.md`, `design/system/flai-cli.md`, `docs/operators/index.md`, `docs/operators/runbooks/backup.md`, and `docs/users/flai.md` say where a run is kept, and that the old folder `~/.flai/serve/checks/` is no longer written

## Tasks
- T-3742 Keep a checks run's state, cancel file, and log under its project's .flai-cache
- T-3744 flai checks and the host API's checks methods read and write the run of the project they act for
- T-3745 Say in the design and the docs that a checks run is kept under its project

## Notes

The epic decides where a run goes ("Under the project, keyed by project and story"), so this story waits for no ADR and can go first. An old run under `~/.flai/serve/checks/` is left where it is: it is history, not read again, and the docs say it may be deleted.

Each document this story writes, and the part of it that is its own, so that the epic's other stories write elsewhere:

- `design/system/kluster.md` § What is recorded and read: the **checks status** item (`serve/checks/<story>.json` beside the host configuration).
- `design/system/flai-cli.md` § Commands: the `flai checks run|status|cancel|tail` row.
- `docs/operators/index.md`: the Logs row of the first table, and one paragraph in § The checks host action (S-0082) on where a run is kept.
- `docs/operators/runbooks/backup.md`: the `~/.flai/serve/agents.json`, `agents/`, `checks/` row.
- `docs/users/flai.md`: the example log path under § A story's agent checks its story before review.

### Planning

Tasks, in two layers:

1. T-3742 keeps the run under the project, in `flai/internal/serve`.
2. T-3744 (the CLI and the host API) and T-3745 (the design and the docs) both wait for T-3742, whose root-keyed calls and place they use and describe. They share no path and run together.

Touches, and where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/serve/checks.go` | declared in the epic: `Dir.checksState`, `checksCancel`, and the log path |
| `flai/internal/serve/kluster.go` | layout: `runChecks` calls `RunChecksAs` and `kluster.RecordChecks` |
| `flai/internal/serve/kluster_test.go` | co-change: `flai touches suggest`, 42%; holds checks tests of the kluster pass |
| `flai/internal/serve/statejob_test.go` | layout: holds the state job's checks tests |
| `flai/cmd/checks.go` | layout: `status`, `cancel`, `tail`, and `run` read the state |
| `flai/internal/hostapi/writes_host.go` | layout: `checks.status`, `checks.tail`, `checks.run`, `checks.cancel` |
| `flai/internal/hostapi/writes_test.go` | co-change: `flai touches suggest`, 12% |
| `flai/internal/hostapi/logs.go` | layout: `serveChecks` and `checksLogOwned` read a run's log from the serve folder |
| `flai/internal/serve/checks_test.go`, `flai/cmd/checks_test.go`, `flai/internal/hostapi/logs_test.go` | layout: the tests beside the changed files |
| `design/system/kluster.md`, `design/system/flai-cli.md`, `docs/operators/index.md`, `docs/operators/runbooks/backup.md`, `docs/users/flai.md` | design: each names `~/.flai/serve/checks/` or `serve/checks/<story>.json` today |

Left out of `flai touches suggest`'s list: `flai/internal/kluster/deploy.go` (18%), since `RecordChecks` takes the log's path from its caller, and `flai/internal/serve/kluster_requests.go` (18%), which answers requests and keeps no run.

No folder touches. No `after`: the run's place is decided in E-0037's outcome, and this story reads nothing another open story writes.

Figures:

- Forecast 1h30m, raised from `flai forecast`'s 27m. The change runs through `serve`, `cmd`, and `hostapi` with a two-project concurrency test, and its close-out runs flai's integration and smoke tiers and flaiover's tests of the built flai, which a `hostapi` change selects.
- Cost of delay value: waits for the operator's input on E-0037, asked on TH-1367.

### Accepted by the orchestrator

- Verified: d7c36e840631bc9e82bafb25b2017282afc66a95
- At: 2026-12-08T04:52:04Z

Verdict: pass, verified at d7c36e840631bc9e82bafb25b2017282afc66a95; close-out passed every step at that head.
- 1: flai/internal/serve/checks.go, flai/internal/serve/kluster.go
- 2: flai/internal/serve/checks_test.go
- 3: flai/cmd/checks.go, flai/cmd/checks_test.go, flai/internal/hostapi/writes_host.go, flai/internal/hostapi/writes_test.go
- 4: flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_requests_test.go, flai/internal/hostapi/logs.go, flai/internal/hostapi/logs_test.go, flai/internal/serve/kluster_test.go
- 5: design/system/kluster.md, design/system/flai-cli.md, docs/operators/index.md, docs/operators/runbooks/backup.md, docs/users/flai.md, docs/users/flai-reference.md
