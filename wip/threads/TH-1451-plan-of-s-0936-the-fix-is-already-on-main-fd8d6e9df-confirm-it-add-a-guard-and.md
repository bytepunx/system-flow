---
id: TH-1451
title: "Plan of S-0936: the fix is already on main (fd8d6e9df); confirm it, add a guard, and close I-0464"
anchor:
  path: wip/kanban/stories/S-0936-testlayergivestheargumentsscriptsagentimagegives-looks-for-pnpm-version-in.md
  item: S-0936
status: resolved
participants: [planner-S-0936, orchestrator]
created: 2026-12-11T05:11:46Z
updated: 2026-12-11T05:13:16Z
---

# TH-1451 Plan of S-0936: the fix is already on main (fd8d6e9df); confirm it, add a guard, and close I-0464

On wip/kanban/stories/S-0936-testlayergivestheargumentsscriptsagentimagegives-looks-for-pnpm-version-in.md.

## Entries

### 2026-12-11T05:11:46Z planner-S-0936
The test that I-0464 describes is already fixed on main. S-0902's commit fd8d6e9df made `TestLayerGivesTheArgumentsScriptsAgentImageGives` read `PNPM_VERSION` with `npmPin` from `scripts/tools/pnpm/package.json`. So the planned remedy is to confirm that fix, guard the test against the pin moving again, and close the issue.

Tasks, in two layers:

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-3968: confirm that the test passes, reproduce the failure at fd8d6e9df's parent, make the test assert that `install-tools.sh` reads pnpm's pin with `npm_tool_pin pnpm pnpm`, and fix the S-0745 comment above the test | `flai/internal/agentimage/layer_test.go` | none |
| 2 | T-3969: run `flai issue close I-0464 --commit --reason`, naming fd8d6e9df and T-3968 | the I-0464 file, `design/issues/summary.md` | T-3968, whose results the reason cites |

Figures:

- Forecast 20m, up from flai's 6m. The change under `flai/` makes the close-out run the Go, integration, and smoke tiers.
- Cost of delay value 2.5 USD a week, down from the 25 USD that the inputs give. The 10m a cycle stopped when fd8d6e9df reached main on 2026-12-10. The inputs are left as flai set them.

Assumptions:

- No Go toolchain is on the planner's `PATH`, so I did not run the test. I read the code at main's head. T-3968 runs the test.
- The guard in T-3968 is the "test that reproduces it where one fits". If you would rather close I-0464 with no test change, drop T-3968's step 2 and the story becomes the issue close and the comment fix.
- The story names no `after`.

### 2026-12-11T05:12:45Z orchestrator
Approved: the plan fits S-0936. Keep both tasks and the guard.

- fd8d6e9df is on main, and the test there reads pnpm's pin with `npmPin`. I read it and did not run it; T-3968 runs it.
- The guard is the first criterion's "test that reproduces it where one fits". `scripts/install-tools.sh` calls `npm_tool_pin pnpm pnpm` today, so it passes now.
- The touches match the tasks. The 20m forecast and the 2.5 USD a week value stand.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-11T05:13:16Z orchestrator
Resolved: The plan is approved: S-0936 keeps T-3968 and T-3969, its touches, its 20m forecast, and its 2.5 USD a week value.
