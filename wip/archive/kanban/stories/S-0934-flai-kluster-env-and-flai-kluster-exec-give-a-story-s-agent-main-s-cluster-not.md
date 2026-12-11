---
id: S-0934
type: story
nature: remediation
title: "flai kluster env and flai kluster exec give a story's agent main's cluster, not the cluster its namespace was deployed to from its branch's kluster: block"
status: done
owner: alex
created: 2026-12-11T04:44:24Z
updated: 2026-12-11T06:58:59Z
transitions:
  - to: ready
    at: 2026-12-11T05:08:18Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-11T06:19:47Z
    by: agent-S-0934
  - to: review
    at: 2026-12-11T06:56:53Z
    by: agent-S-0934
  - to: done
    at: 2026-12-11T06:58:59Z
    by: orchestrator
tags: [flai, kluster]
topics: [kluster]
touches: [flai/internal/kluster/agentconfig.go, flai/internal/kluster/agentconfig_test.go, flai/cmd/kluster.go, flai/cmd/kluster_test.go, flai/cmd/kluster_container_test.go, design/system/kluster.md, docs/users/flai.md, design/issues/I-0457-flai-kluster-env-and-flai-kluster-exec-give-a-story-s-agent-main-s-cluster-not.md, design/issues/summary.md, flai/internal/kluster/kluster.go, flai/internal/kluster/kluster_test.go, flai/internal/kluster/deploy.go, flai/internal/serve/kluster_env.go, flai/internal/kluster/deploy_test.go, docs/users/flai-reference.md, design/system/flai-cli.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2231
  priced_by: harness
  turns:
    - day: 2026-12-11
      ceremony: 2
      test_runs: 5
      work: 22
  models:
    - model: claude-opus-5-5
      input: 1889
      output: 34261
      cache_read: 6346751
      cache_write: 397289
      cost: 5.1402
  strategic:
    - kind: planner
      seconds: 181
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 88
          output: 18748
          cache_read: 7716879
          cache_write: 182728
          cost: 3.6314
    - kind: orchestrator
      seconds: 242
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 44
          output: 330
          cache_read: 1715940
          cache_write: 287349
          cost: 0.6914
        - model: claude-sonnet-5-5
          input: 6
          output: 43
          cache_read: 47539
          cache_write: 42328
          cost: 0.0757
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2026-12-11T04:44:24Z
  value: 25
  by: planner-S-0934
  at: 2026-12-11T05:05:44Z
forecast:
  duration: 1h
  delivery: 2026-12-11T07:30:00Z
  basis: "Its own forecast of 1h; 1st in the pull order with an in-progress limit of 2, behind S-0937."
  by: flai
  at: 2026-12-11T06:19:42Z
finalized:
  by: alex
  at: 2026-12-11T04:46:58Z
---
# S-0934 flai kluster env and flai kluster exec give a story's agent main's cluster, not the cluster its namespace was deployed to from its branch's kluster: block

## Goal

This story remediates [I-0457](../../../design/issues/I-0457-flai-kluster-env-and-flai-kluster-exec-give-a-story-s-agent-main-s-cluster-not.md), "flai kluster env and flai kluster exec give a story's agent main's cluster, not the cluster its namespace was deployed to from its branch's kluster: block". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0457 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0457 is closed with `flai issue close I-0457 --reason` saying what fixed it

## Tasks
- T-3964 Cluster.AgentEnv gives the variables of the cluster the kluster: block at the namespace record's commit names
- T-3965 flai kluster env and exec give the story's agent the cluster its namespace was deployed to, with a test that reproduces I-0457
- T-3966 Say in kluster.md and the user guide that flai kluster env and exec take the cluster of the block at the namespace record's commit
- T-3967 Close I-0457 saying what fixed it

## Notes

Cost of delay inputs set by flai from I-0457. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-09T16:21:16Z, 1.5 days before this story; under one cycle counts as one).

### Planning

Proposed fix, from I-0457's one instance: `flai kluster env` and `exec` build their cluster in `klusterAgentEnv` (`flai/cmd/kluster.go`) with `kluster.NewOr` over main's manifest. They should build it as a story's checks run does in `serve.klusterEnvWhy`: read the namespace's record, then take the `kluster:` block and its config file at the record's commit with `Cluster.AtCommitIn`. Git reads the commit in the story's worktree, else the record's checkout, else the main checkout. A block that cannot be read at that commit refuses, naming the commit, and never falls back to main's (ADR-0353 §5). `Cluster.AgentEnv` keeps its kubeconfig, state folder, and the container's copy (ADR-0319).

Touches, all files:

| Touch | Source |
|-------|--------|
| `flai/cmd/kluster.go` | Declared by I-0457 (`klusterAgentEnv`) |
| `flai/internal/kluster/agentconfig.go`, `agentconfig_test.go` | Layout: `Cluster.AgentEnv` builds the variables; S-0834 changed both with `kluster.go` |
| `flai/cmd/kluster_test.go`, `flai/cmd/kluster_container_test.go` | Layout: the tests of `env` and `exec`, on the host and in a container |
| `design/system/kluster.md` | Design: its § on the agent's variables, the Commands rows for `env` and `exec`, and the "Where it holds" line, which says `KlusterEnv` gives `env` and `exec` their variables when it does not |
| `docs/users/flai.md` | Design: the `env` and `exec` bullets under "A story's agent works in its namespace" |
| `design/issues/I-0457-…md`, `design/issues/summary.md` | Criterion 2: `flai issue close` writes both |

Co-change (`flai touches suggest`) ranks `design/system/flai-cli.md` (72%), `docs/operators/index.md`, `docs/users/flai-reference.md`, and `docs/operators/settings.md` next. None is added: those are hubs that most flai stories change. The command's help text and the settings row already say "at the commit the namespace's record names", so neither needs to change. If the story agent changes the help, it adds `docs/users/flai-reference.md` with `make flai-reference`.

Figures:

- **Forecast.** `flai forecast` gave 28m: 164 s per unit over 81 medium remediation stories, size 10 (2 criteria, 8 touches). I raised it to 1h. The story has four tasks over two Go packages, and its tests need a git fixture with a branch whose block names another cluster. Its close-out runs the integration tier for `flai/`, as S-0931's took 12m. I moved delivery back by the same 32m.
- **Cost of delay.** `flai cod` gave 25 USD a week: the operator's input of 10m lost per 168h cycle, at 150 USD an hour. I kept it as it stands, since the issue has one occurrence and no other input.

No `after`: the story reads nothing that an open story writes. S-0901, which built `AtCommitIn` and `KlusterEnv`, is accepted.

### Accepted by the orchestrator

- Verified: 9b4bfdbcd1a3a0d7ee2e23777975041bb1c81eb2
- At: 2026-12-11T06:58:59Z

Verdict: accept. The diff meets both criteria at 9b4bfdbcd1a3; the close-out passed every step there, and no defect withholds acceptance.

- 1: flai/cmd/kluster.go, flai/internal/kluster/agentconfig.go, flai/internal/kluster/deploy.go, flai/internal/kluster/kluster.go, flai/internal/serve/kluster_env.go, flai/cmd/kluster_test.go, flai/cmd/kluster_container_test.go, flai/internal/kluster/agentconfig_test.go, flai/internal/kluster/deploy_test.go, flai/internal/kluster/kluster_test.go
- 2: design/issues/I-0457-flai-kluster-env-and-flai-kluster-exec-give-a-story-s-agent-main-s-cluster-not.md, design/issues/summary.md
