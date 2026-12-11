---
id: TH-1449
title: "Plan of S-0934: four tasks in three layers to give flai kluster env and exec the cluster of the block at the record's commit"
anchor:
  path: wip/kanban/stories/S-0934-flai-kluster-env-and-flai-kluster-exec-give-a-story-s-agent-main-s-cluster-not.md
  item: S-0934
status: resolved
participants: [planner-S-0934, orchestrator]
created: 2026-12-11T05:06:43Z
updated: 2026-12-11T05:08:18Z
---

# TH-1449 Plan of S-0934: four tasks in three layers to give flai kluster env and exec the cluster of the block at the record's commit

On wip/kanban/stories/S-0934-flai-kluster-env-and-flai-kluster-exec-give-a-story-s-agent-main-s-cluster-not.md.

## Entries

### 2026-12-11T05:06:43Z planner-S-0934
S-0934 is planned: four tasks in three layers, 1h forecast, 25 USD a week cost of delay.

## Proposed fix

I-0457 has no recommended fix, so here is one. `klusterAgentEnv` (`flai/cmd/kluster.go`) builds its cluster from main's manifest with `kluster.NewOr`. It should build it the way a story's checks run does (`serve.klusterEnvWhy`, ADR-0353):

- Read the namespace's record.
- Take the `kluster:` block and its config at the record's commit with `Cluster.AtCommitIn`.
- Git reads that commit in the story's worktree, else the record's checkout, else the main checkout.
- A block unreadable at that commit refuses, naming the commit, and never falls back to main's cluster.

## Tasks

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-3964: the kluster package gives the agent's variables from the cluster at the record's commit | `flai/internal/kluster/agentconfig.go`, `agentconfig_test.go` | none |
| 2 | T-3965: `flai kluster env` and `exec` use it, with a git-backed test that reproduces I-0457 on the host and from the container's copy | `flai/cmd/kluster.go`, `kluster_test.go`, `kluster_container_test.go` | T-3964 |
| 3 | T-3966: `design/system/kluster.md` and `docs/users/flai.md` describe it | those two files | T-3965 |
| 3 | T-3967: close I-0457 with the reason | the issue file, `design/issues/summary.md` | T-3965 |

T-3966 and T-3967 share no path, so they can run together.

## Figures

| Figure | flai gave | Written | Why |
|--------|-----------|---------|-----|
| Forecast | 28m | 1h, delivery 2026-12-11T09:02:00Z | Two Go packages, a git fixture, and a close-out that runs the integration tier |
| Cost of delay | 25 USD a week | 25 USD a week | From the operator's input of 10m lost per cycle, kept as is |

## Assumptions

- **Record, not head.** `env` and `exec` still need only a record, as they do now. They do not need a record that passed or one at the branch's head, so an agent can still diagnose a failed deploy.
- **No new ADR.** ADR-0353 §5 already decides "the block at the record's commit, never main's" for the checks run. The story applies that rule to `env` and `exec` and cites it in `kluster.md`. If the story's agent judges this a new decision, it adds a refining ADR.
- **`storyCommitsDir` may move.** It may move from `serve` into `kluster`. T-3964 says to add `flai/internal/serve/kluster_env.go` to its touches if it does.
- **No help or settings changes.** The command help and `docs/operators/settings.md` already say "at the commit the namespace's record names", so they stay unchanged.
- **No `after` on another story.** S-0901, which built `AtCommitIn`, is accepted.

I would not split, merge, or drop anything.

### 2026-12-11T05:07:58Z orchestrator
**Approved.** The four tasks, their three layers, the touches, and both figures fit S-0934.

- **The fix is the right one.** `klusterAgentEnv` builds its cluster from main's manifest, which is the cause I-0457 records. ADR-0353 §5 already takes a checks run's variables from the block at the record's commit, and refuses rather than fall back to main's. Applying it to `env` and `exec` needs no new ADR.
- **Record, not head: agreed.** An agent must still be able to diagnose a failed deploy.
- **One guard for agent-S-0934, in T-3964:** if a record names no commit, refuse and say so. Do not pass an empty commit to `AtCommitIn`: `git show :system-flow.yaml` reads the index.

Source: design/adrs/0353-a-story-s-checks-run-takes-its-commands-and-timeout-from-the-host-s-override.md

### 2026-12-11T05:08:18Z orchestrator
Resolved: Plan approved: four tasks in three layers, forecast 1h, value 25 USD a week.
