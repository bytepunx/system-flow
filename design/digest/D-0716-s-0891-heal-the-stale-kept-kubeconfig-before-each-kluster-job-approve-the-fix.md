---
id: D-0716
title: "S-0891: heal the stale kept kubeconfig before each kluster job — approve the fix for I-0446: A"
kind: answer
sources: [TH-1377, I-0446, S-0891]
topics: [kluster, flai, cli, go, code, all]
paths: [design/system/kluster.md, flai/internal/kluster/kluster.go, flai/internal/kluster/kluster_test.go, flai/internal/kluster/deploy.go, flai/internal/kluster/deploy_test.go, flai/internal/kluster/agentconfig.go, flai/internal/kluster/agentconfig_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go, docs/users/flai.md, docs/operators/index.md, design/issues/I-0446-after-a-k3d-api-port-moves-flai-kluster-deploy-s-own-flai-agent-serviceaccount.md, design/issues/summary.md]
date: 2026-12-08
status: absorbed
absorbed_by: "design/system/kluster.md#the-projects-cluster"
asked_again: []
cited: []
---

# D-0716 S-0891: heal the stale kept kubeconfig before each kluster job — approve the fix for I-0446: A

The operator chose fix A for I-0446 on TH-1377 (answer "A", 2026-12-08T08:55:05Z): every kluster job heals a stale kept kubeconfig before it uses it, rather than failing after a k3d API port moved.

What was built (S-0891, `wip/archive/agents/S-0891.md` § Decisions):

- `Cluster.Heal` probes the server of context `k3d-<name>` in `.flai-cache/kluster/kubeconfig` with a TLS handshake verified against the kept certificate authority, within 5 seconds. A refused connection, a timeout, a certificate another cluster signed, or no server for that context fails the probe.
- On a failed probe, while `kluster status` lists the cluster running, Heal writes the kubeconfig again with `kluster kubeconfig`, then each story namespace's own kubeconfig, keeping its token. One it cannot write is named in the output and fails no job.
- Deploy, teardown, and promote heal once they hold the project's job lock, not in `Cluster.ready`, which the dashboard calls outside the lock. flai serve's checks job heals after `startAsked` and before `runChecks`, and logs a heal at info, since its jobs keep no output.

I-0446 records the cause: only `Cluster.Up` wrote the kept kubeconfig, and `Cluster.ready` checked only that the file existed.

Sources: TH-1377, I-0446, S-0891.
