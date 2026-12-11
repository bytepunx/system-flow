---
id: T-3965
type: task
nature: remediation
title: flai kluster env and exec give the story's agent the cluster its namespace was deployed to, with a test that reproduces I-0457
status: done
parent: S-0934
owner: alex
created: 2026-12-11T05:06:14Z
updated: 2026-12-11T06:41:48Z
transitions:
  - to: ready
    at: 2026-12-11T06:41:44Z
    by: agent-S-0934
  - to: in-progress
    at: 2026-12-11T06:41:44Z
    by: agent-S-0934
  - to: done
    at: 2026-12-11T06:41:48Z
    by: agent-S-0934
stream: S-0934
tags: [flai, kluster]
touches: [flai/cmd/kluster.go, flai/cmd/kluster_test.go, flai/cmd/kluster_container_test.go, docs/users/flai-reference.md]
after: [T-3964]
usage:
  source: log
  seconds: 4
  estimated: true
  priced_by: harness
  models: []
---
# T-3965 flai kluster env and exec give the story's agent the cluster its namespace was deployed to, with a test that reproduces I-0457

## Work

Today `klusterAgentEnv` in `flai/cmd/kluster.go` builds the cluster with `kluster.NewOr(root, repo.WorktreePath(story), repo.Manifest, …)`. That is main's manifest. Make it use T-3964's call instead, so that `flai kluster env` and `exec` get the cluster of the block at the namespace record's commit.

- Git reads that commit in the story's worktree when it is there. Otherwise it reads it in the record's checkout, else in the main checkout, as `serve.storyCommitsDir` chooses. In a story's container git works in the worktree (ADR-0246), and the record is read from the copy (ADR-0319).
- Keep each refusal `klusterAgentEnv` gives now: another story's namespace, and no record, with the deploy hint. Add the refusal for a block that cannot be read at the commit, in T-3964's words.
- Keep `exec` and `env` running before a deploy step passes, with `warnNoAgentKubeconfig`'s line. They need the record, not one that passed, and not one at the head.
- Tests in `flai/cmd/kluster_test.go` that reproduce I-0457, in a real git repository:
  - Main's `kluster:` block names a config whose cluster is `main-cluster`.
  - The story's branch commits a `kluster.config` naming a file whose cluster is `branch-cluster`.
  - The namespace's record is at that branch commit.
  - `flai kluster env S-nnnn --json` gives `FLAI_KLUSTER_NAME=branch-cluster` and `FLAI_KLUSTER_CONTEXT=k3d-branch-cluster`, and `exec` runs its command with them. Before the fix the test fails, giving `main-cluster`.
  - Add one test for the refusal on a block unreadable at the record's commit.
- Extend `flai/cmd/kluster_container_test.go` with the same case read from the story's copy, with no `.flai-cache/kluster` in the main checkout.

It waits for T-3964, whose call it uses.

## Done when

- On a branch whose `kluster:` block names another cluster than main's, `flai kluster env` and `exec` give that branch's cluster name and context, on the host and from the story's copy.
- A block unreadable at the record's commit refuses with the commit named and runs nothing.
- The new tests fail without the fix and pass with it, and `flai test` passes on the changed paths.

## Notes
