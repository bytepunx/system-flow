---
id: S-0891
type: story
nature: remediation
title: After a k3d API port moves, flai kluster deploy's own flai-agent ServiceAccount step reads the stale kept kubeconfig and fails a deploy whose deploy script passed
status: done
owner: alex
created: 2026-12-08T08:46:51Z
updated: 2026-12-08T09:57:51Z
transitions:
  - to: ready
    at: 2026-12-08T08:53:19Z
    by: alex
  - to: in-progress
    at: 2026-12-08T08:53:39Z
    by: agent-S-0891
  - to: review
    at: 2026-12-08T09:56:40Z
    by: agent-S-0891
  - to: done
    at: 2026-12-08T09:57:51Z
    by: orchestrator
blocked:
  - from: 2026-12-08T08:54:53Z
    until: 2026-12-08T08:55:05Z
    reason: awaiting the operator on TH-1377
tags: [flai, kluster]
topics: [kluster]
touches: [design/system/kluster.md, flai/internal/kluster/kluster.go, flai/internal/kluster/kluster_test.go, flai/internal/kluster/deploy.go, flai/internal/kluster/deploy_test.go, flai/internal/kluster/agentconfig.go, flai/internal/kluster/agentconfig_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go, docs/users/flai.md, docs/operators/index.md, design/issues/I-0446-after-a-k3d-api-port-moves-flai-kluster-deploy-s-own-flai-agent-serviceaccount.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 3776
  priced_by: harness
  turns:
    - day: 2026-12-08
      ceremony: 1
      work: 53
  models:
    - model: claude-opus-5-5
      input: 294
      output: 97562
      cache_read: 21115849
      cache_write: 1305175
      cost: 13.7444
  strategic:
    - kind: planner
      seconds: 356
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 56
          output: 31287
          cache_read: 2555773
          cache_write: 167924
          cost: 0.2256
        - model: claude-opus-5-5
          input: 56
          output: 22764
          cache_read: 4316651
          cache_write: 206635
          cost: 2.9719
    - kind: orchestrator
      seconds: 113
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 50
          output: 366
          cache_read: 1618671
          cache_write: 259880
          cost: 0.6235
        - model: claude-sonnet-5-5
          input: 6
          output: 43
          cache_read: 44707
          cache_write: 37605
          cost: 0.0686
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1h20m
    by: flai
    at: 2026-12-08T08:46:51Z
  value: 200
  by: planner-S-0891
  at: 2026-12-08T08:52:42Z
forecast:
  duration: 60m
  delivery: 2026-12-08T10:04:00Z
  basis: "flai forecast's 31m (122 s per unit over 97 large remediation stories, size 15) raised to 60m for five tasks in four layers across two Go packages and the integration and smoke tiers a flai/ change runs; S-0840, the same cause's first half, took 29m with three tasks."
  by: planner-S-0891
  at: 2026-12-08T08:52:42Z
finalized:
  by: alex
  at: 2026-12-08T08:52:52Z
---
# S-0891 After a k3d API port moves, flai kluster deploy's own flai-agent ServiceAccount step reads the stale kept kubeconfig and fails a deploy whose deploy script passed

## Goal

This story remediates [I-0446](../../../design/issues/I-0446-after-a-k3d-api-port-moves-flai-kluster-deploy-s-own-flai-agent-serviceaccount.md), "After a k3d API port moves, flai kluster deploy's own flai-agent ServiceAccount step reads the stale kept kubeconfig and fails a deploy whose deploy script passed". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0446 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0446 is closed with `flai issue close I-0446 --reason` saying what fixed it

## Tasks
- T-3756 Propose the fix for I-0446 to the operator and record it in the kluster design
- T-3757 A kluster job writes the kept kubeconfig again when its API server does not answer or is not trusted, with a test that reproduces I-0446
- T-3758 The heal writes each story namespace's own kubeconfig again with the cluster's new server, so flai kluster env and exec recover without a deploy
- T-3759 flai serve heals the kept kubeconfig before each checks run against a story's namespace
- T-3760 The users' and operators' guides say flai heals a stale kept kubeconfig before a job, and I-0446 is closed

## Notes

Cost of delay inputs set by flai from I-0446. time_lost_per_cycle 1h20m: 40m per occurrence × 2 occurrences ÷ 1 cycle of 168h (first reported 2026-12-07T19:57:37Z, 0.5 days before this story; under one cycle counts as one).

### Planning

The cause is in `flai/internal/kluster`. Every kluster job reads the kubeconfig flai keeps at `.flai-cache/kluster/kubeconfig` and never checks that its server answers. `Cluster.ready` in `deploy.go` only checks that the file exists. Only `Cluster.Up` writes the file again (S-0840, D-0670), and a story's agent may not run `flai kluster up`. On TH-1294 (D-0668) the operator left flai serve's own refresh before a job out of S-0840 until the issue came back. I-0446 now has two instances, a refused connection and an untrusted certificate. The fix the issue names, a heal before the job, covers both. T-3756 puts that fix to the operator before any code is written, as the goal asks.

Touches, and where each came from:

| Touch | Source | Why |
|-------|--------|-----|
| `design/system/kluster.md` | design | § The project's cluster, § flai serve (S-0579), § The namespace's own kubeconfig (S-0763) |
| `flai/internal/kluster/kluster.go` | design, layout | `Cluster.Up` and `writeKubeconfig`; the heal goes beside them |
| `flai/internal/kluster/kluster_test.go` | co-change, layout | The fake `kluster` and the test that reproduces I-0446 |
| `flai/internal/kluster/deploy.go` | co-change (24%), layout | `Cluster.ready`, which deploys, teardowns, and promotions pass through |
| `flai/internal/kluster/deploy_test.go` | co-change (24%) | The fake `kubectl` and the deploy's `flai-agent` step |
| `flai/internal/kluster/agentconfig.go` | layout | `writeAgentKubeconfig`; the namespace's own kubeconfig copies the stale server |
| `flai/internal/kluster/agentconfig_test.go` | layout | Its tests |
| `flai/internal/serve/kluster.go` | co-change, design | `checksJob` and `KlusterRunner` |
| `flai/internal/serve/kluster_test.go` | co-change (52%) | The pass's fake `Kluster` |
| `docs/users/flai.md` | layout | § Run a project's kluster names `flai kluster up` as the only remedy today |
| `docs/operators/index.md` | layout | § The kluster host action (S-0577) |
| `design/issues/I-0446-…md`, `design/issues/summary.md` | goal | Closing I-0446 writes both |

Left out:

- `flai/internal/serve/checks.go` and `kluster_requests.go` (co-change): the checks job's heal goes in `kluster.go`, and the requests are unchanged.
- `flai/cmd/kluster.go` and `docs/users/flai-reference.md` (co-change, 14%): no command changes. T-3760 adds them if a help text changes.
- `flai/internal/hostapi/kluster_forward.go`: the dashboard's port-forward only checks that the kubeconfig exists. A deploy or checks run heals the file before it is next used.
- `docs/operators/settings.md` (co-change): the story adds no setting.

The touches name no folders.

Forecast: `flai forecast` gave 31m, from 122 s per unit of size over 97 large remediation stories on claude-opus-5-5, times size 15. I raised it to 60m. The story has five tasks in four layers across two Go packages, and a change under `flai/` makes the close-out run the integration and smoke tiers, about 10m. S-0840, the first half of this cause, took 29m with three tasks. I moved the delivery later by the same 29m.

Cost of delay: `flai cod` gives 200 USD a week, from 1h20m lost per 168h cycle at 150 USD an hour. The value stands as flai worked it out from the inputs, which are the operator's.

`after`: none. S-0840, the only story whose output this one reads, is done.

### Accepted by the orchestrator

- Verified: 9699b73a521a9821f531feffcdef134684b866c1
- At: 2026-12-08T09:57:51Z

Verdict: pass. Both criteria met; close-out passed every step at 9699b73, no convention breach.
- 1: flai/internal/kluster/kluster.go, flai/internal/kluster/kluster_test.go, flai/internal/kluster/deploy.go, flai/internal/kluster/deploy_test.go, flai/internal/kluster/agentconfig.go, flai/internal/kluster/agentconfig_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go
- 2: design/issues/I-0446-after-a-k3d-api-port-moves-flai-kluster-deploy-s-own-flai-agent-serviceaccount.md, design/issues/summary.md
