---
id: S-0901
type: story
nature: improvement
title: A story's checks run against its namespace uses main's checks list and checks_timeout_minutes, not its branch's, though the operator wants the branch to control how its namespace is tested
status: done
owner: alex
created: 2026-12-09T00:06:11Z
updated: 2026-12-09T17:04:30Z
transitions:
  - to: ready
    at: 2026-12-09T05:12:09Z
    by: alex
  - to: in-progress
    at: 2026-12-09T10:06:10Z
    by: agent-S-0901
  - to: review
    at: 2026-12-09T17:02:51Z
    by: system-flow
  - to: done
    at: 2026-12-09T17:04:30Z
    by: orchestrator
tags: [flai, serve, checks, kluster]
topics: [kluster, checks]
touches: [design/adrs, design/adrs/README.md, design/system/project-manifest.md, design/system/kluster.md, design/system/flai-cli.md, flai/internal/manifest/manifest_checks.go, flai/internal/manifest/manifest_checks_test.go, flai/internal/manifest/manifest.go, flai/internal/serve/checks_config.go, flai/internal/serve/checks.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_requests.go, flai/internal/serve/checks_test.go, flai/internal/serve/kluster_test.go, flai/cmd/serve_agent.go, flai/cmd/checks.go, flai/cmd/checks_test.go, flai/cmd/serve_actions_test.go, docs/users/flai.md, docs/operators/settings.md, docs/operators/index.md, design/issues/I-0451-a-story-s-checks-run-against-its-namespace-uses-main-s-checks-list-and-checks.md, design/issues/summary.md, design/issues/I-0457-flai-kluster-env-and-flai-kluster-exec-give-a-story-s-agent-main-s-cluster-not.md, flai/internal/kluster/deploy.go, flai/internal/kluster/deploy_test.go, flai/internal/serve/agents_test.go, flai/internal/serve/kluster_env.go, flai/internal/serve/statejob_test.go]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 7741
  estimated: true
  priced_by: estimate
  turns:
    - day: 2026-12-09
      ceremony: 3
      test_runs: 2
      work: 113
  models:
    - model: claude-opus-5-5
      input: 578
      output: 72182
      cache_read: 34658027
      cache_write: 1467110
      cost: 16.5496
  strategic:
    - kind: planner
      seconds: 2
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 5
          output: 1263
          cache_read: 343997
          cache_write: 6433
          cost: 0.1555
    - kind: orchestrator
      seconds: 133
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 30
          output: 246
          cache_read: 1209049
          cache_write: 159577
          cost: 0.4612
        - model: claude-sonnet-5-5
          input: 4
          output: 41
          cache_read: 14566
          cache_write: 31386
          cost: 0.0387
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2026-12-09T00:06:11Z
  value: 25
  by: planner-S-0901
  at: 2026-12-09T05:08:14Z
forecast:
  duration: 1h45m
  delivery: 2026-12-09T12:35:00Z
  basis: "Its own forecast of 1h45m; 1st in the pull order with an in-progress limit of 3, with nothing ahead of it."
  by: flai
  at: 2026-12-09T10:05:54Z
finalized:
  by: alex
  at: 2026-12-09T05:11:53Z
---
# S-0901 A story's checks run against its namespace uses main's checks list and checks_timeout_minutes, not its branch's, though the operator wants the branch to control how its namespace is tested

## Goal

This story remediates [I-0451](../../../design/issues/I-0451-a-story-s-checks-run-against-its-namespace-uses-main-s-checks-list-and-checks.md), "A story's checks run against its namespace uses main's checks list and checks_timeout_minutes, not its branch's, though the operator wants the branch to control how its namespace is tested". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0451 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0451 is closed with `flai issue close I-0451 --reason` saying what fixed it

## Tasks
- T-3853 Parse a manifest's checks and checks_timeout_minutes from bytes read at a commit
- T-3860 Record that a story's checks run reads checks and checks_timeout_minutes from its branch, in an ADR refining ADR-0341 and the design
- T-3865 Resolve a story's checks and timeout from its branch's manifest at the commit the run checks, from every entry point
- T-3870 Give a story's checks run the namespace variables of the kluster block its namespace was deployed with
- T-3872 Say in the operators' and users' guides that a story's checks run takes its checks, timeout, and cluster from its branch
- T-3875 Close I-0451 saying what fixed it

## Notes

Cost of delay inputs set by flai from I-0451. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-08T09:16:08Z, 0.6 days before this story; under one cycle counts as one).

### Planning

The proposed fix comes from two sources on TH-1382: the operator's answer (D-0717), and the recommendation the operator confirmed there on 2026-12-08T09:27:42Z.

- A story's checks run, from every entry point, takes its commands from the host's override when it names any. Otherwise it takes the `checks:` of `system-flow.yaml` at the commit it checks, read with `git show` in the story's worktree. Otherwise it has none.
- Its timeout resolves the same way, field by field, and falls back to 15.
- A manifest at the commit that does not parse refuses the run. The run never falls back to main's.
- Its namespace variables come from the `kluster:` block the namespace was deployed with.
- These stay main's: `flai serve checks show`, the dashboard's settings, `flai import`, `kluster.agent_namespaces`, and the held host-wide refusal.

The plan's thread names the tasks and the assumptions.

Touches, where each came from:

- `design/adrs/` (folder, kept): T-3860 writes a new ADR refining ADR-0341 with `flai adr new`, which picks the number and the file name, so no task can name the file yet. `design/adrs/README.md` is the table `flai adr new` regenerates.
- `design/system/project-manifest.md`, `design/system/kluster.md`, `design/system/flai-cli.md`: design. They describe the checks resolution and say the checks a story's run gets are main's (`kluster.md` § What stays main's).
- `flai/internal/manifest/manifest_checks.go`, `manifest_checks_test.go`, `manifest.go`: layout, beside `manifest.ReadKluster` in `manifest_kluster.go`; `manifest.go` holds the timeout check to share.
- `flai/internal/serve/checks_config.go`, `checks.go`, `kluster.go`, `kluster_requests.go`, `checks_test.go`, `kluster_test.go`: layout, the explorer's reading of `ResolveProjectChecks`, `checksConfigOf`, its callers, and `klusterEnvWhy`; co-change confirms them.
- `flai/cmd/serve_agent.go`, `serve.go`, `checks.go`, `checks_test.go`, `serve_actions_test.go`: layout, `a.checksConfig`, its wiring into `Options.Checks`, the CLI's `flai checks run`, and their tests.
- `docs/users/flai.md`, `docs/operators/settings.md`, `docs/operators/index.md`: design, the guides that say a story's checks are main's.
- `design/issues/I-0451-…md`, `design/issues/summary.md`: the goal's second criterion, which `flai issue close` writes.
- Left out from co-change: `docs/users/flai-reference.md` and `docs/users/flaiover.md`, whose lines on checks describe the project's settings, which do not change; `flai/internal/kluster/deploy.go`, whose `Cluster.AtCommit` the tasks call without changing.

Forecast: `flai forecast` gave 2m from size 2 before the touches were written, and 49m once they were (112 s per unit over 211 large improvement stories, size 26). I raised it to 1h45m. The work is six tasks in four layers across the manifest, serve, and cmd packages, plus an ADR and three design documents, and a `flai/` change runs the integration and smoke tiers. S-0885, which built this resolution, took 80m, and S-0890, which moved the deploy to the branch's block, took 100m. Delivery is flai's 06:18 moved by the 56m added.

Cost of delay: `flai cod` gave 25.00 USD a week from the operator's input, 10m lost per 168h cycle at 150 USD an hour. It stands: there is one occurrence, and until this lands it hurts only a project with no host override and a story that changes its checks.

No `after`: the story reads nothing an open story writes. S-0890 and S-0894, whose code it builds on, are accepted.

### Accepted by the orchestrator

- Verified: 245a914fd117c6a650d6aef7ef89e64259f9c4d8
- At: 2026-12-09T17:04:30Z

Verdict: pass at 245a914fd117c6a650d6aef7ef89e64259f9c4d8
- 1: flai/internal/serve/checks_config.go, flai/internal/manifest/manifest_checks.go, flai/internal/serve/checks.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_env.go, flai/internal/serve/kluster_requests.go, flai/internal/kluster/deploy.go, flai/cmd/checks.go, flai/cmd/serve_agent.go, flai/internal/serve/checks_test.go, flai/internal/serve/kluster_test.go, flai/internal/manifest/manifest_checks_test.go, flai/internal/kluster/deploy_test.go, flai/cmd/checks_test.go, flai/cmd/serve_actions_test.go, design/adrs/0353-a-story-s-checks-run-takes-its-commands-and-timeout-from-the-host-s-override.md, design/adrs/README.md, design/system/flai-cli.md, design/system/kluster.md, design/system/project-manifest.md, docs/operators/index.md, docs/operators/settings.md, docs/users/flai.md
- 2: design/issues/I-0451-a-story-s-checks-run-against-its-namespace-uses-main-s-checks-list-and-checks.md, design/issues/summary.md
