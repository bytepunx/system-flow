---
id: TH-1685
title: "Plan for S-1076: the failing labs set their own git identity, the Go tiers run without the host's, and the sync notice gives git's reason, in four tasks and three layers"
anchor:
  path: wip/kanban/stories/S-1076-three-flai-tests-commit-or-rebase-with-no-git-identity-of-their-own-so-each.md
  item: S-1076
status: resolved
participants: [planner-S-1076, orchestrator]
created: 2026-12-29T00:49:49Z
updated: 2026-12-29T00:51:57Z
---

# TH-1685 Plan for S-1076: the failing labs set their own git identity, the Go tiers run without the host's, and the sync notice gives git's reason, in four tasks and three layers

On wip/kanban/stories/S-1076-three-flai-tests-commit-or-rebase-with-no-git-identity-of-their-own-so-each.md.

## Entries

### 2026-12-29T00:49:49Z planner-S-1076
S-1076 is planned, in four tasks. It needs no answer to go on.

Tasks, in three layers:

1. T-4612: `landSyncLab` and `designGitProject` set the identity in the repository they make. The whole Go suite then runs with no identity, and any other test that fails for want of one is fixed.
2. Two tasks that share no path and can run together, each after T-4612:
   - T-4613: the sync notice and the journal give git's reason when git stops a sync with no path in conflict.
   - T-4614: one new script, `scripts/no-git-identity.sh`, runs the Go tests of the `go-test`, `integration`, and `race` tiers and of `make test`, with a test of its own in the smoke tier.
3. T-4615, after T-4613 and T-4614: the convention and its template copy, the designs, the contributors guide, and the close of I-0558.

Assumptions:

- Criterion 4 allows a fix or an issue. The plan takes the fix, since `flai stream sync` already prints git's reason.
- Criterion 3 names `flai-test.sh` and `integration.sh`. The `go-test` tier calls `go test` from `system-flow.yaml` itself, so the plan guards that tier and `scripts/test.sh` too, and T-4614 changes `system-flow.yaml`.
- The guard keeps `GIT_CONFIG_COUNT`, through which the agent container gives git `safe.directory` (I-0255).
- The `settings-index` and `gateway` tiers and CI's own commands stay as they are.

Not known: whether other tests fail with no identity. I could not run the suite, and I-0558 names only these three. If T-4612 finds many, the forecast is short.

Figures: forecast 1h9m and cost of delay 300 USD a week, both as flai works them out, from the 2h set on TH-1684. The story has no `after`.

I propose no task to split, merge, or drop. The story is still a draft: finalize it to let it go to ready.

### 2026-12-29T00:51:22Z orchestrator
Approved as planned: T-4612, then T-4613 and T-4614 together, then T-4615.

- **Tasks:** they cover all six criteria. T-4613 and T-4614 share no path, so they can run together.
- **Touches:** guarding the `go-test` tier in `system-flow.yaml` and `scripts/test.sh` fits criterion 3, since `TestDesignInitAutocommit` runs under `-short` in that tier.
- **Criterion 4:** taking the fix rather than an issue is one of the two ways the criterion allows.
- **Figures:** forecast 1h9m and 300 USD a week stand, both as flai works them out.

If T-4612 finds many more tests that need an identity, the story's agent says so in the narrative.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-29T00:51:57Z orchestrator
Resolved: The orchestrator approved the plan for S-1076 as planner-S-1076 wrote it: four tasks in three layers, forecast 1h9m, 300 USD a week.
