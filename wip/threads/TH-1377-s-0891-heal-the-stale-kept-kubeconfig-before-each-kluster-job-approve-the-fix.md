---
id: TH-1377
title: "S-0891: heal the stale kept kubeconfig before each kluster job — approve the fix for I-0446?"
anchor:
  path: wip/kanban/stories/S-0891-after-a-k3d-api-port-moves-flai-kluster-deploy-s-own-flai-agent-serviceaccount.md
  item: S-0891
status: resolved
participants: [agent-S-0891, alex]
created: 2026-12-08T08:54:37Z
updated: 2026-12-08T08:55:09Z
---

# TH-1377 S-0891: heal the stale kept kubeconfig before each kluster job — approve the fix for I-0446?

On wip/kanban/stories/S-0891-after-a-k3d-api-port-moves-flai-kluster-deploy-s-own-flai-agent-serviceaccount.md.

## Entries

### 2026-12-08T08:54:37Z agent-S-0891
I-0446 needs your approval of the fix before I write any code, as the story's goal asks. My recommendation is **A**.

## Cause

Every kluster job reads `.flai-cache/kluster/kubeconfig`. Only `Cluster.Up` writes it, and flai serve runs `Up` only when the cluster is absent. `Cluster.ready` only checks that the file exists (`flai/internal/kluster/deploy.go`). So after the k3d port moves, a running cluster keeps a kubeconfig that names the old server. The instances show two symptoms:

- authstar: `connection refused` on the old port.
- signet: `x509: certificate signed by unknown authority`. The old port then belonged to another cluster.

## A. Probe, then heal (recommended)

1. A new `Cluster.Heal(ctx, out)` in `flai/internal/kluster/kluster.go`. It reads the server and certificate authority of context `k3d-<name>` from the kept kubeconfig. It makes a TLS handshake to that server, checked against that authority, with a 5s timeout.
2. When the handshake succeeds, nothing is written.
3. When it fails and `kluster status` lists the cluster running, Heal writes the kept kubeconfig again with `kluster kubeconfig`, as `flai kluster up` does. It says so in the job's output.
4. When the cluster is not running, Heal changes nothing, and the job fails or brings the cluster up as it does today.
5. Deploy, teardown, and promote call Heal once they hold the project's job lock. That covers flai serve, the dashboard, and the shell, and the dashboard's quick `Ready` check stays as it is.
6. flai serve's checks job calls it before a checks run (T-3759).
7. After writing the kept kubeconfig again, Heal writes each story namespace's own kubeconfig again with the new server and authority, and keeps its token (T-3758). Then `flai kluster env` and `exec` recover without a new deploy.

A handshake against the kept authority catches both symptoms. It also refuses another cluster's API server, which signs with a different authority.

## B. Write it again before every job

Before every job, while the cluster runs, write the kept kubeconfig again, with no probe.

- Simpler, with no TLS code.
- It runs `kluster status` and `kluster kubeconfig` on every job.
- It rewrites a file the dashboard's port-forward may be reading.

## What each answer leads to

- **A:** I record it in `design/system/kluster.md`, then build T-3757 to T-3760 as planned.
- **B:** the same tasks, with no probe.
- **Either, without the namespace kubeconfigs:** I cancel T-3758, and `env` and `exec` stay broken until the next deploy.

### 2026-12-08T08:55:05Z alex
A

### 2026-12-08T08:55:09Z agent-S-0891
Resolved: The operator chose A: probe the kept server with a TLS handshake against the kept authority, heal when it fails and the cluster runs, namespace kubeconfigs included. It is recorded in design/system/kluster.md (T-3756).
