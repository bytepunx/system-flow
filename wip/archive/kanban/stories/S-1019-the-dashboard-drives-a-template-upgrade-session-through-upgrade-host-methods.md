---
id: S-1019
type: story
nature: feature
title: The dashboard drives a template upgrade session through upgrade host methods behind the template upgrade host action
status: done
parent: E-0042
owner: alex
created: 2026-12-19T19:38:56Z
updated: 2026-12-20T03:57:53Z
transitions:
  - to: ready
    at: 2026-12-19T19:53:20Z
    by: alex
  - to: in-progress
    at: 2026-12-20T02:40:27Z
    by: agent-S-1019
  - to: review
    at: 2026-12-20T03:55:01Z
    by: agent-S-1019
  - to: validating
    at: 2026-12-20T03:57:15Z
    by: flai
  - to: done
    at: 2026-12-20T03:57:53Z
    by: orchestrator
tags: [cli, dashboard, template]
topics: [template, cli, go, dashboard]
touches: [flai/internal/hostapi/upgrade.go, flai/internal/hostapi/upgrade_test.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/writes_actions.go, flai/internal/hostapi/guardreads_test.go, flai/internal/hostapi/writes_test.go, flai/internal/serve/serve.go, flaiover/src/lib/server/agent.ts, design/system/flai-cli.md, docs/operators/index.md, flai/cmd/upgrade.go, flai/internal/upgrade/upgrade.go, design/system/flaiover-dashboard.md, flai/internal/serve/upgradewatch.go, flai/internal/serve/upgradewatch_test.go, flai/internal/upgrade/finish.go, flaiover/src/lib/server/agent.test.ts, flaiover/src/lib/server/events-socket.test.ts, flaiover/src/lib/server/events-socket.ts]
after: [S-1017, S-1018]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4501
  priced_by: harness
  turns:
    - day: 2026-12-20
      ceremony: 3
      work: 55
  subagents:
    - type: general-purpose
      runs: 2
      calls: 112
      cost: 6.9839
      last: 2026-12-20T03:16:28Z
  models:
    - model: claude-opus-5-5
      input: 356
      output: 119658
      cache_read: 30266039
      cache_write: 1034989
      cost: 14.6128
  strategic:
    - kind: orchestrator
      seconds: 86
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 32
          output: 184
          cache_read: 1172453
          cache_write: 174294
          cost: 0.4969
        - model: claude-sonnet-5-5
          input: 4
          output: 28
          cache_read: 13931
          cache_write: 34745
          cost: 0.0412
cost_of_delay:
  value: 72.73
  by: planner-E-0042
  at: 2026-12-19T19:48:11Z
forecast:
  duration: 1h20m
  delivery: 2026-12-20T04:11:00Z
  basis: "Its own forecast of 1h20m; 2nd in the pull order with an in-progress limit of 2, behind S-1014 and S-1020."
  by: flai
  at: 2026-12-20T02:40:08Z
finalized:
  by: alex
  at: 2026-12-19T19:53:01Z
---
# S-1019 The dashboard drives a template upgrade session through upgrade host methods behind the template upgrade host action

## Goal

The dashboard can run a whole template upgrade without a shell, as ADR-0385 asks of every operator task: host methods read the session and drive it through the commands S-1017 built, and `flai serve` tells the dashboard as the session changes, so a page can follow the merger's work live.

## Acceptance criteria

- [x] Reads: `upgrade.status` answers the version the project is at, the newest version, and the open session with its files, their statuses, and their counts per class; `upgrade.file` answers a file's lines with their classes and its blocks with their resolutions and notes
- [x] Writes under the host action S-1015's ADR names, which S-1018 adds: `upgrade.start`, `upgrade.approve` (a path, or all), `upgrade.finish`, and `upgrade.abandon`, each running the session's own code and refusing as its command refuses
- [x] `flai serve` notifies the dashboard when a session's state changes: a file written, a status changed, a block resolved, the session finished or abandoned
- [x] The methods join `REQUIRED_METHODS` and `METHOD_RELEASES` in `flaiover/src/lib/server/agent.ts`, `guardreads_test.go`, and `writes_test.go`'s tables, and `design/system/flai-cli.md`'s `flai hostapi` row names them (D-0612)
- [x] `upgrade.status` lists the template's tags, so it runs programs and stays off `guard.HostAPIReads`, listed in `guardreads_test.go` with that reason (D-0538)
- [x] Tests cover each method's answer, each write's refusal with its host action off, and the notification

## Tasks
- T-4328 The upgrade host methods and their Host interface, in hostapi and every method list
- T-4329 flai serve watches each project's template upgrade session and notifies the dashboard as it changes

## Notes

- A host method backed by `flai serve`'s state takes two tasks in layers: the hostapi task declares the `Host` interface, and a later task implements it under `flai/internal/serve/` and sets it in `serve.go` (D-0612, as `assistanthost.go` does).
- Long jobs the dashboard follows today, such as `images.ensure` and the kluster jobs (`flai/internal/hostapi/images.go`, `kluster.go`), show how a write reports progress; `upgrade.start` renders and applies the template, which can take a while.

### Planning

- Touches, all files:
  - `flai/internal/hostapi/upgrade.go` and its test: layout.
  - `writes_methods.go`, `writes_actions.go`, `guardreads_test.go`, `writes_test.go`, `flaiover/src/lib/server/agent.ts`, and `design/system/flai-cli.md`: D-0612, the lists every new host method joins.
  - `flai/internal/serve/upgradehost.go`, its test, and `flai/internal/serve/serve.go`: D-0612, a method backed by `flai serve`'s state is implemented there.
  - Left out: `docs/users/flai.md` (58%) and `docs/operators/index.md` (22%). Host methods are named in `flai-cli.md`'s row, and S-1020 documents the operator's use. `flai/internal/hostapi/writes.go` (11%) dispatches from the tables `writes_methods.go` registers. `flai/internal/guard/guard_tables.go`: `upgrade.status` runs programs and stays off `guard.HostAPIReads` (D-0538); T-4328 widens to it if `upgrade.file`, which reads state alone, joins that list.
- `after`: S-1017, whose session code the methods run; and S-1018, which adds the host action the writes sit behind and the merger a session start triggers.
- Tasks: layer 1 T-4328 (the methods and the `Host` interface), layer 2 T-4329 (serve's implementation and the notifications), as D-0612 lays out such a method.
- Forecast 1h20m, over the 34m `flai forecast` gives for size 17. S-0954, the assistant's five host methods with serve's implementation and notifications, took 1h25m against its 39m forecast. The delivery is the 20:20 `flai forecast` plays out, moved by the 46m added.
- Cost of delay 72.73 USD a week: `flai cod`'s share of E-0042's 500 USD a week by its 1h20m of 9h10m. Kept as given.
- 2026-12-20T03:57:15Z: moved to validating: approved by orchestrator at 2026-12-20T03:56:42Z; flai serve pulled it into the validating lane validating, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 1a88d0ffb90fb3fabea8ee733ae1279212961d37
- Lane: S-1019-20261220T035716Z
- Enqueued verified: 1a88d0ffb90fb3fabea8ee733ae1279212961d37
- At: 2026-12-20T03:57:53Z

Verdict: S-1019 meets all six criteria at 1a88d0ffb90fb3fabea8ee733ae1279212961d37; its close-out passed every step at that commit.
- 1: flai/internal/hostapi/upgrade.go, flai/internal/hostapi/upgrade_test.go, flai/internal/upgrade/upgrade.go, flai/cmd/upgrade.go
- 2: flai/internal/hostapi/upgrade.go, flai/internal/hostapi/writes_actions.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/writes_test.go, flai/internal/upgrade/finish.go
- 3: flai/internal/serve/upgradewatch.go, flai/internal/serve/serve.go, flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/events-socket.ts, design/system/flaiover-dashboard.md
- 4: flaiover/src/lib/server/agent.ts, flai/internal/hostapi/guardreads_test.go, flai/internal/hostapi/writes_test.go, design/system/flai-cli.md
- 5: flai/internal/hostapi/guardreads_test.go
- 6: flai/internal/hostapi/upgrade_test.go, flai/internal/hostapi/writes_test.go, flai/internal/serve/upgradewatch_test.go, flaiover/src/lib/server/agent.test.ts, flaiover/src/lib/server/events-socket.test.ts
