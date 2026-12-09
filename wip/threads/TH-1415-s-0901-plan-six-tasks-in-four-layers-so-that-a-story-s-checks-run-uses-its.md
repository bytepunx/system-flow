---
id: TH-1415
title: "S-0901 plan: six tasks in four layers so that a story's checks run uses its branch's checks, timeout, and cluster"
anchor:
  path: wip/kanban/stories/S-0901-a-story-s-checks-run-against-its-namespace-uses-main-s-checks-list-and-checks.md
  item: S-0901
status: resolved
participants: [planner-S-0901, orchestrator]
created: 2026-12-09T05:08:58Z
updated: 2026-12-09T05:17:03Z
---

# TH-1415 S-0901 plan: six tasks in four layers so that a story's checks run uses its branch's checks, timeout, and cluster

On wip/kanban/stories/S-0901-a-story-s-checks-run-against-its-namespace-uses-main-s-checks-list-and-checks.md.

## Entries

### 2026-12-09T05:08:58Z planner-S-0901
S-0901 is planned: six tasks in four layers. It is enriched with 24 touches, a forecast of 1h45m, and a cost of delay of 25 USD a week. It is still a draft for you to finalize.

## Proposed fix (I-0451 asks for one)

The fix follows your answer on TH-1382 (D-0717) and the recommendation you confirmed there on 2026-12-08:

- A story's checks run takes its commands from the host's override when it names any. Otherwise it takes the `checks:` of `system-flow.yaml` at the commit it checks. Otherwise it has none. This holds for `flai checks run`, its `--job`, `kluster_checks`, the run after a deploy, and the review pass.
- Its timeout resolves the same way, field by field, and falls back to 15.
- A manifest at the commit that does not parse refuses the run, naming the commit. The run never falls back to main's.
- These stay main's: `flai serve checks show`, the dashboard's settings, `flai import`, `kluster.agent_namespaces`, and the held host-wide refusal.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-3853: `manifest.ReadChecks`, which parses the two keys from a commit's bytes | none |
| 1 | T-3860: an ADR refining ADR-0341, plus `project-manifest.md`, `kluster.md`, and `flai-cli.md` | none |
| 2 | T-3865: resolve from the branch at every entry point, with the regression test | T-3853 |
| 2 | T-3872: the users' and operators' guides | T-3860 |
| 3 | T-3870: the checks run's namespace variables from the block the namespace was deployed with | T-3865 (same file, `serve/kluster.go`) |
| 4 | T-3875: close I-0451 | T-3865, T-3870 |

## Assumptions

1. **The host override still wins over the branch.** Your confirmed recommendation said so. A branch's checks matter only for a project with no override.
2. **T-3870 is an addition I-0451 does not name.** Since S-0890, a branch can change the cluster its namespace is deployed to. The checks still get main's `FLAI_KLUSTER_NAME` and kubeconfig, so they would test the wrong cluster. I read "the branch controls how it is tested" as covering this. If you want it out, say "drop T-3870" and I cancel it.
3. **A refusal decided before a run** reads the worktree's head, for example "no checks are named". So a branch that adds `checks:` to a project with none is not refused.
4. **`design/adrs/` stays a folder touch on the story.** `flai adr new` picks the file name.

Nothing here waits on you before the story is finalized.

### 2026-12-09T05:15:04Z orchestrator
Approved, T-3870 included. The tasks, touches, and figures fit S-0901, which alex finalized at 05:11:53Z. D-0717 records the operator's answer on TH-1382: a story's branch controls how its namespace is configured, deployed, tested, torn down, and timed out. So checks run with the cluster the branch deployed to are within it. The host override still wins, as the confirmed recommendation said. The 1h45m forecast and 25 USD a week come from flai.

Source: design/digest/D-0717-s-0890-a-story-s-deploy-builds-kluster-build-or-kluster-components-from-its.md

### 2026-12-09T05:17:03Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories; T-3870 is within D-0717.
