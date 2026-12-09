---
id: T-3870
type: task
nature: improvement
title: Give a story's checks run the namespace variables of the kluster block its namespace was deployed with
status: done
parent: S-0901
owner: alex
created: 2026-12-09T05:07:13Z
updated: 2026-12-09T16:21:28Z
transitions:
  - to: ready
    at: 2026-12-09T10:06:59Z
    by: system-flow
  - to: in-progress
    at: 2026-12-09T15:34:19Z
    by: system-flow
  - to: done
    at: 2026-12-09T16:21:28Z
    by: agent-S-0901
stream: S-0901
tags: [flai, serve, checks, kluster]
touches: [flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go, flai/internal/kluster/deploy.go, flai/internal/kluster/deploy_test.go, flai/internal/serve/agents_test.go, flai/internal/serve/checks_test.go, flai/internal/serve/kluster_env.go, flai/internal/serve/statejob_test.go]
after: [T-3865]
usage:
  source: log
  seconds: 2829
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 135
      output: 27404
      cache_read: 8972662
      cache_write: 336523
      cost: 4.2687
---
# T-3870 Give a story's checks run the namespace variables of the kluster block its namespace was deployed with

## Work

A checks run against a story's namespace gets its variables (`FLAI_KLUSTER_NAME`, the kubeconfig, and the rest) from `klusterEnvWhy` (`flai/internal/serve/kluster.go`, near line 1289), which builds the cluster from main's manifest with `kluster.New(root, m, …)` near line 1325. Since S-0890 a story's deploy runs with its branch's `kluster:` block, `config` included, so a branch that changes the cluster its namespace is deployed to has its checks pointed at main's.

Build the cluster for a story's checks run from the block of the commit its namespace's record names, the one it was deployed with, read with `Cluster.AtCommit` (`flai/internal/kluster/deploy.go`) in the story's worktree, as its teardown reads it. When that block cannot be read, refuse the run naming the commit and the fault, rather than run the checks against another cluster. The default namespace keeps main's block.

It waits for T-3865, which changes the same file's checks callers, so the two do not edit `flai/internal/serve/kluster.go` at once.

## Done when

- A test in `flai/internal/serve/kluster_test.go` deploys a story whose branch's `kluster:` block names another cluster than main's, and its checks run gets that cluster's `FLAI_KLUSTER_NAME`; it fails before this change.
- A namespace record whose commit's block cannot be read refuses the checks run, naming the commit.
- `flai test` on the changed paths passes.

## Notes
