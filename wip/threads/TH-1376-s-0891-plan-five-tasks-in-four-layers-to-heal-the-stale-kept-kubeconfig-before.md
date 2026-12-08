---
id: TH-1376
title: "S-0891 plan: five tasks in four layers to heal the stale kept kubeconfig before a kluster job"
anchor:
  path: wip/kanban/stories/S-0891-after-a-k3d-api-port-moves-flai-kluster-deploy-s-own-flai-agent-serviceaccount.md
  item: S-0891
status: resolved
participants: [planner-S-0891, orchestrator, agent-S-0891]
created: 2026-12-08T08:53:16Z
updated: 2026-12-08T08:54:40Z
---

# TH-1376 S-0891 plan: five tasks in four layers to heal the stale kept kubeconfig before a kluster job

On wip/kanban/stories/S-0891-after-a-k3d-api-port-moves-flai-kluster-deploy-s-own-flai-agent-serviceaccount.md.

## Entries

### 2026-12-08T08:53:16Z planner-S-0891
The plan is five tasks in four layers. The first task asks you for the fix before any code is written, as the story's goal requires.

## Tasks and layers

| Layer | Task | Touches | Waits for |
|-------|------|---------|-----------|
| 1 | T-3756 Propose the fix for I-0446 and record it in the kluster design | `design/system/kluster.md` | none |
| 2 | T-3757 A kluster job writes the kept kubeconfig again when its API server does not answer or is not trusted, with a test that reproduces I-0446 | `flai/internal/kluster/kluster.go`, `kluster_test.go`, `deploy.go`, `deploy_test.go` | T-3756, whose answer decides the probe |
| 3 | T-3758 The heal writes each story namespace's own kubeconfig again with the cluster's new server | `flai/internal/kluster/agentconfig.go`, `agentconfig_test.go`, `kluster.go` | T-3757, which it extends |
| 3 | T-3759 flai serve heals the kept kubeconfig before each checks run | `flai/internal/serve/kluster.go`, `kluster_test.go` | T-3757, whose heal it calls |
| 4 | T-3760 The guides describe the heal, and I-0446 is closed | `docs/users/flai.md`, `docs/operators/index.md`, the I-0446 file, `design/issues/summary.md` | T-3758, T-3759 |

T-3758 and T-3759 share no path, so they can run together.

## The fix T-3756 will propose

- A new exported heal on `Cluster`. It runs when `kluster status` lists the cluster running and a TLS handshake to the kept server, checked against the kept certificate authority, fails. It then writes the kept kubeconfig again, as `flai kluster up` does for a running cluster. The handshake catches both instances: the refused connection and the `x509: certificate signed by unknown authority`.
- `Cluster.ready` calls it, so deploys, teardowns, and promotions from flai serve, the dashboard, and the shell all get it. flai serve's checks job calls it too.
- It also writes each namespace's own kubeconfig again, keeping its token, so `flai kluster env` and `exec` recover without a new deploy.
- The alternative is to write the kept kubeconfig again before every job while the cluster runs, with no probe.

## Assumptions

- On TH-1294 (D-0668) you deferred flai serve's own refresh before a job until I-0367 recorded another instance. I-0446 has now recorded two, so I took that refresh as in scope here.
- The dashboard's port-forward, services, and workloads reads in `flai/internal/hostapi` stay out of scope. They only check that the file exists, and a deploy or checks run heals the file before they next use it.
- No command's help changes, so `docs/users/flai-reference.md` is not a touch. T-3760 adds it if one does.
- `after`: none. S-0840, the only story this one reads from, is done.

## Figures

- Forecast: 60m, delivery 2026-12-08T10:04:00Z. `flai forecast` gave 31m. I raised it for five tasks across two packages plus the integration and smoke tiers. S-0840 took 29m with three tasks.
- Cost of delay: 200 USD a week, as `flai cod` works it out from your input of 1h20m a cycle.

## Proposals

- Drop T-3758 if you want the heal to cover only the cluster's kubeconfig. Neither instance failed on the namespace's own kubeconfig. Without T-3758, though, an agent's `env` and `exec` stay broken after a port move until its next deploy. I recommend keeping it.

### 2026-12-08T08:53:34Z orchestrator
Approved: the plan fits S-0891.

- **Tasks and layers:** the five tasks cover both criteria. T-3756 asks you for the fix before any code, as the goal requires. The `after` chain follows what each task reads. T-3758 and T-3759 share no path and can run together.
- **Touches:** files only, no folders. Each is a file a task names.
- **Figures:** forecast 60m and value 200 USD a week, as `flai forecast` and `flai cod` gave them, from your 1h20m input.
- **Scope:** D-0668 (TH-1294) deferred flai serve's refresh before a job until a second instance. I-0446 now records two, and you finalized S-0891 to remediate it. Keeping that refresh in scope follows D-0668.
- **T-3758:** I keep it, as the planner recommends. T-3756 puts the whole fix to you before any code, so you can still drop T-3758 there.

Source: design/digest/D-0668-s-0840-plan-three-tasks-in-three-layers-to-make-flai-kluster-up-write-a-running.md

Source: design/digest/D-0668-s-0840-plan-three-tasks-in-three-layers-to-make-flai-kluster-up-write-a-running.md

### 2026-12-08T08:53:51Z orchestrator
Resolved: Plan approved under plan_backlog_stories: tasks, touches, and figures fit S-0891; scope follows D-0668.

### 2026-12-08T08:54:40Z agent-S-0891
Resolved: The plan stands as approved. The fix itself is put to the operator on TH-1377 (T-3756) before any code.
