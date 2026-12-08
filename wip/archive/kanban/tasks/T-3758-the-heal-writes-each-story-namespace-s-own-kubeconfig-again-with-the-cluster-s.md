---
id: T-3758
type: task
nature: remediation
title: The heal writes each story namespace's own kubeconfig again with the cluster's new server, so flai kluster env and exec recover without a deploy
status: done
parent: S-0891
owner: alex
created: 2026-12-08T08:51:46Z
updated: 2026-12-08T09:44:15Z
transitions:
  - to: ready
    at: 2026-12-08T09:18:31Z
    by: agent-S-0891
  - to: in-progress
    at: 2026-12-08T09:18:31Z
    by: agent-S-0891
  - to: done
    at: 2026-12-08T09:44:15Z
    by: agent-S-0891
stream: S-0891
tags: [flai, kluster]
touches: [flai/internal/kluster/agentconfig.go, flai/internal/kluster/agentconfig_test.go, flai/internal/kluster/kluster.go]
after: [T-3757]
usage:
  source: log
  seconds: 1544
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 25
      output: 8200
      cache_read: 1774727
      cache_write: 109696
      cost: 1.1552
---
# T-3758 The heal writes each story namespace's own kubeconfig again with the cluster's new server, so flai kluster env and exec recover without a deploy

## Work

This task extends the heal T-3757 builds, so it waits for T-3757. If the operator's answer on T-3756's thread leaves out point 3, the namespace's own kubeconfig, ask on that thread whether to cancel this task. Do not cancel it unasked.

A story namespace's own kubeconfig, `.flai-cache/kluster/agents/s-nnnn.kubeconfig`, takes the cluster's server and certificate authority from the kept kubeconfig when a deploy writes it (`writeAgentKubeconfig` and `clusterEntry` in `flai/internal/kluster/agentconfig.go`). When the cluster's port moves, the namespace's kubeconfig names the old one too. `flai kluster env`, `exec`, and the container kubeconfig `withAPIHost` writes then fail until the next deploy.

- In `agentconfig.go`, add a function that writes each namespace's own kubeconfig again with the server and certificate authority of the kept kubeconfig. It keeps the token, the user, the context, and the namespace, and writes the file whole (`atomicfile`, 0600) as today.
- It writes the agent's copy again through the existing copy step, so a story's container reads the new server too.
- In `kluster.go`, the heal calls it after it writes the kept kubeconfig again, and only then.

Tests in `agentconfig_test.go`:

- After a heal, a namespace's kubeconfig names the new server and keeps its token.
- The agent's copy names it too.
- A namespace with no kubeconfig, as after a failed deploy, is left without one.

## Done when

- A heal leaves every namespace's own kubeconfig and its agent's copy naming the kept kubeconfig's server and certificate authority, with their tokens unchanged.
- The tests above pass, and `flai test` passes on the changed paths.

## Notes
