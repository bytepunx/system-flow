---
id: T-3757
type: task
nature: remediation
title: A kluster job writes the kept kubeconfig again when its API server does not answer or is not trusted, with a test that reproduces I-0446
status: done
parent: S-0891
owner: alex
created: 2026-12-08T08:51:37Z
updated: 2026-12-08T09:18:06Z
transitions:
  - to: ready
    at: 2026-12-08T08:55:56Z
    by: agent-S-0891
  - to: in-progress
    at: 2026-12-08T08:55:56Z
    by: agent-S-0891
  - to: done
    at: 2026-12-08T09:18:06Z
    by: agent-S-0891
stream: S-0891
tags: [flai, kluster]
touches: [flai/internal/kluster/kluster.go, flai/internal/kluster/kluster_test.go, flai/internal/kluster/deploy.go, flai/internal/kluster/deploy_test.go, design/system/kluster.md]
after: [T-3756]
usage:
  source: log
  seconds: 1330
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 64
      output: 21143
      cache_read: 4576151
      cache_write: 282853
      cost: 2.9786
---
# T-3757 A kluster job writes the kept kubeconfig again when its API server does not answer or is not trusted, with a test that reproduces I-0446

## Work

This task builds the heal T-3756 settles with the operator. It waits for T-3756, because the answer on that thread decides whether there is a probe and when the heal runs.

In `flai/internal/kluster/kluster.go`:

- Add the exported heal on `Cluster`. It reads `kluster status`. For a cluster that runs whose kept kubeconfig fails the probe, or on every call if the operator chose the alternative, it writes the kubeconfig again through `writeKubeconfig` and writes one line to the job's output saying so and why. For a cluster that is stopped or not listed it changes nothing and leaves the refusals as they are. It never runs `kluster up`.
- Make the probe a value on `Cluster` that the tests replace. It is a TLS handshake to the kept server with the kept certificate authority, within a few seconds. The fakes cannot open a real API server, and D-0618 asks for a check made a value over real ports.

In `flai/internal/kluster/deploy.go`:

- `Cluster.ready` calls the heal after its existing checks. Deploys, teardowns, and promotions then get it from flai serve, the dashboard, and the shell alike. The `flai-agent` ServiceAccount step, and the project's deploy script through `KUBECONFIG`, then read a kubeconfig that answers.

Tests, with the fake `kluster` of `kluster_test.go` and the fake `kubectl` of `deploy_test.go`:

- A running cluster whose kept kubeconfig names a server that refuses is written again before the deploy's steps. The `flai-agent` step then reads the new server. This is I-0446's first instance.
- One whose server's certificate does not verify against the kept authority is written again. This is the second instance.
- One whose probe passes runs no `kluster kubeconfig`.
- A stopped cluster is not healed and keeps today's refusal.

## Done when

- The heal is exported from `flai/internal/kluster` and `Cluster.ready` calls it.
- The tests above pass, and a test fails on the code before this task with the stale kept kubeconfig of I-0446.
- `flai test` passes on the changed paths.

## Notes
