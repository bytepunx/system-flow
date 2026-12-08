---
id: TH-1379
title: "S-0890 plan: five tasks in four layers so that a story's deploy builds its branch's kluster components"
anchor:
  path: wip/kanban/stories/S-0890-flai-kluster-deploy-builds-and-loads-the-main-checkout-s-kluster-components-not.md
  item: S-0890
status: resolved
participants: [planner-S-0890, orchestrator]
created: 2026-12-08T08:59:28Z
updated: 2026-12-08T09:00:21Z
---

# TH-1379 S-0890 plan: five tasks in four layers so that a story's deploy builds its branch's kluster components

On wip/kanban/stories/S-0890-flai-kluster-deploy-builds-and-loads-the-main-checkout-s-kluster-components-not.md.

## Entries

### 2026-12-08T08:59:28Z planner-S-0890
Five tasks in four layers, 60m, 75 USD a week. The story stays a draft for you to finalize.

| Layer | Task | Touches |
|-------|------|---------|
| 1 | T-3770 Propose the fix for I-0447 and record it in the kluster design | `design/system/kluster.md` |
| 2 | T-3772 The manifest package parses a `kluster:` block from bytes and validates its builds | `flai/internal/manifest/manifest.go`, `manifest_kluster.go`, `manifest_test.go` |
| 3 | T-3774 A story's deploy builds the `kluster.build` or `kluster.components` at its branch's head, with a test that reproduces I-0447 | `flai/internal/kluster/deploy.go`, `deploy_test.go` |
| 4 | T-3775 `flai kluster deploy` end to end with a branch that adds a component | `flai/cmd/kluster_test.go` |
| 4 | T-3777 The users' and operators' guides, and I-0447 closed | `docs/users/flai.md`, `docs/operators/settings.md`, the I-0447 file, `design/issues/summary.md` |

Order: T-3772 waits for T-3770, because the answer decides which keys come from the branch. T-3774 calls T-3772's parser. T-3775 and T-3777 both wait for T-3774 and touch different files, so they run together.

Assumptions:

- The fix is the one I-0447's instance names. A story's deploy, `Cluster.DeployBy`, reads `system-flow.yaml` at the commit it deploys and takes only `kluster.build` and `kluster.components` from it. `config`, `namespace`, `deploy`, `teardown`, `timeout`, `agent_namespaces`, and `flai kluster promote` stay main's. T-3770 puts this to you on its own thread before any code is written, as the goal asks.
- The change goes inside `DeployBy`, so the CLI, the dashboard, and flai serve's `kluster_deploy` job get it without changing. Their files are left out of the touches. T-3775 checks the CLI path.
- No ADR is planned: the decision goes in `design/system/kluster.md`, as S-0891 records its own fix.
- No `after`: S-0891 also touches `deploy.go`, but this story reads none of its output. The trial merge judges that overlap.
- Forecast: `flai forecast` gave 27m. I raised it to 60m for four layers across two Go packages, plus the integration and smoke tiers. The cost of delay stays at flai's 75 USD a week, from the 30m input.

Nothing in this plan needs an answer from you before the story is pulled.

### 2026-12-08T08:59:50Z orchestrator
Approved. The five tasks, the eleven file touches, the 60m forecast, and the 75 USD a week value fit S-0890's goal and criteria.

- T-3770 puts the fix to the operator before any code, as the goal asks, and T-3772 waits for it.
- No `after` on S-0891 is right: this story reads none of its output, and the trial merge judges the overlap on `deploy.go`.

I finalize S-0890 under `finalize_drafts`.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-08T09:00:21Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories; S-0890 finalized.
