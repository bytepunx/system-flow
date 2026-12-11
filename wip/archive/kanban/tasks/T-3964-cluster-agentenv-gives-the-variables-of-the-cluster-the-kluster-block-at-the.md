---
id: T-3964
type: task
nature: remediation
title: "Cluster.AgentEnv gives the variables of the cluster the kluster: block at the namespace record's commit names"
status: done
parent: S-0934
owner: alex
created: 2026-12-11T05:06:03Z
updated: 2026-12-11T06:41:16Z
transitions:
  - to: ready
    at: 2026-12-11T06:20:49Z
    by: system-flow
  - to: in-progress
    at: 2026-12-11T06:20:50Z
    by: system-flow
  - to: done
    at: 2026-12-11T06:41:16Z
    by: agent-S-0934
stream: S-0934
tags: [flai, kluster]
touches: [flai/internal/kluster/agentconfig.go, flai/internal/kluster/agentconfig_test.go, flai/internal/kluster/kluster.go, flai/internal/kluster/kluster_test.go, flai/internal/kluster/deploy.go, flai/internal/serve/kluster_env.go, flai/cmd/kluster.go, flai/internal/kluster/deploy_test.go]
usage:
  source: log
  seconds: 1226
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 682
      output: 12370
      cache_read: 2291567
      cache_write: 143446
      cost: 1.8559
---
# T-3964 Cluster.AgentEnv gives the variables of the cluster the kluster: block at the namespace record's commit names

## Work

This is the core of the fix the story's Planning notes propose for I-0457. Today `Cluster.AgentEnv` (`flai/internal/kluster/agentconfig.go`) reads the namespace's record and sets `t.Commit = r.Commit`. It then calls `c.Env(t)` on whatever cluster its caller built, and `flai kluster env` and `exec` build it from main's manifest. So `FLAI_KLUSTER_NAME` and `FLAI_KLUSTER_CONTEXT` name main's cluster.

- Give the kluster package a way to build the agent's variables from the cluster at the record's commit. One way is a `Cluster.AgentEnvAt(git execx.Runner, dir, story, apiHost string)`, or an option on `AgentEnv`. It reads the record from `AgentFolder`, as `AgentEnv` does. It builds the cluster with `c.AtCommitIn(git, dir, r.Commit)`, as `serve.klusterEnvWhy` does for a checks run (ADR-0353). Then it gives `Env`'s variables with the namespace's own `KUBECONFIG`, the folder's `FLAI_KLUSTER_STATE`, and the container's kubeconfig when `apiHost` is set, as `AgentEnv` does now.
- Let the caller pick the folder git reads the commit in. The record's `Checkout` is the fallback, as `serve.storyCommitsDir` uses it. If the worktree, then checkout, then main checkout choice belongs in this package, move it here and have `flai/internal/serve/kluster_env.go` call it. Add that file to this task's touches with `flai touches` first.
- When the block or its config file cannot be read at the record's commit, return an error that names the story, the namespace, and the commit. Never fall back to main's cluster (ADR-0353 §5).
- Keep `ErrNotDeployed` for a namespace with no record.
- Tests in `flai/internal/kluster/agentconfig_test.go`, with a fake `execx.Runner` for git:
  - The block at the record's commit names a config whose cluster differs from main's. Assert `FLAI_KLUSTER_NAME` and `FLAI_KLUSTER_CONTEXT` name the commit's cluster, and that `KUBECONFIG` and `FLAI_KLUSTER_STATE` are as before. Run it both from the main checkout's folder and from the story's copy.
  - A commit whose manifest or config git cannot show gives the error naming the commit.

It waits for no task: it is the cause I-0457 records.

## Done when

- The agent's variables for a namespace name the cluster of the `kluster:` block and config file at its record's commit, not the cluster the caller passed in.
- An unreadable block at that commit is an error naming the commit, with no variables.
- The new tests pass, the existing `TestAgentEnv*` tests pass, and `flai test` passes on the changed paths.

## Notes
