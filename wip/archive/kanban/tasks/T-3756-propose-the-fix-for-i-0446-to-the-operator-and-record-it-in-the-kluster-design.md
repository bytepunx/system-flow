---
id: T-3756
type: task
nature: remediation
title: Propose the fix for I-0446 to the operator and record it in the kluster design
status: done
parent: S-0891
owner: alex
created: 2026-12-08T08:51:27Z
updated: 2026-12-08T08:55:29Z
transitions:
  - to: ready
    at: 2026-12-08T08:54:28Z
    by: agent-S-0891
  - to: in-progress
    at: 2026-12-08T08:54:28Z
    by: agent-S-0891
  - to: done
    at: 2026-12-08T08:55:29Z
    by: agent-S-0891
stream: S-0891
tags: [kluster, design]
touches: [design/system/kluster.md]
usage:
  source: log
  seconds: 46
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 28
      output: 9145
      cache_read: 1979331
      cache_write: 122343
      cost: 1.2884
---
# T-3756 Propose the fix for I-0446 to the operator and record it in the kluster design

## Work

The story's goal asks for a fix proposed from I-0446's instances before any code is written. This task makes that proposal, asks the operator on a thread on S-0891, and records the answer in the design.

The cause, from the code:

- flai keeps one kubeconfig for the cluster at `.flai-cache/kluster/kubeconfig` (`kluster.KubeconfigPath`).
- Only `Cluster.Up` writes it again, through the unexported `writeKubeconfig` in `flai/internal/kluster/kluster.go`. S-0840 made `Up` write it for a running cluster too (D-0670).
- Every job reads the kept file as `KUBECONFIG` and never checks that its server answers:
  - deploys, teardowns, and promotions, through `Cluster.ready` in `deploy.go`, which only checks that the file exists;
  - the `flai-agent` ServiceAccount step, `writeAgentKubeconfig` in `agentconfig.go`;
  - flai serve's checks job, `checksJob` in `flai/internal/serve/kluster.go`.
- flai serve's `deployOnce` brings the cluster up only when the file is absent.
- A story's agent may not run `flai kluster up`, so it cannot use the remedy the refusals name.
- The namespace's own kubeconfig copies the cluster's server when a deploy writes it, so it goes stale with the cluster's file.

The fix to propose, recommended first:

1. A new exported `Cluster.Heal`, or a name the agent picks. It runs before a job when the kept kubeconfig's API server does not answer or is not trusted, and `kluster status` lists the cluster running. Its probe is a TLS handshake to the kept server against the kept certificate authority, bounded by a few seconds, so that it catches both the refused connection of the first instance and the `x509: certificate signed by unknown authority` of the second. `Heal` then writes the kept kubeconfig again, as `Up` does for a running cluster, and says so in the job's log.
2. `Cluster.ready` calls `Heal`, so deploys, teardowns, and promotions from flai serve, the dashboard, and the shell all get it. flai serve's checks job calls it before it reads the namespace's variables.
3. `Heal` also writes each story namespace's own kubeconfig again with the cluster's new server and certificate authority, keeping its token, and the agent's copy with it. Then `flai kluster env` and `exec` recover without a new deploy.

The alternative: write the kept kubeconfig again before every job while the cluster runs, with no probe. It costs one `kluster status` and one `kluster kubeconfig` per job and needs no probe seam in the tests.

Ask on a thread on S-0891 with `thread_open`. Wait for the answer. Then write what the operator decided into `design/system/kluster.md`:

- § The project's cluster: the heal before a job.
- § flai serve (S-0579): the deploy's and checks run's bring-up.
- § The namespace's own kubeconfig (S-0763): its rewrite, if point 3 is kept.

Cite I-0446, the thread, and D-0670.

## Done when

- The operator has answered the thread on S-0891 that proposes the fix.
- `design/system/kluster.md` describes the decided fix in the three sections above, or in those the answer keeps.
- The narrative's `## Decisions` names the thread and the answer.

## Notes
