---
id: TH-1501
title: "Plan for S-0979: three tasks in three layers, the env-var check under -short and its tier widened"
anchor:
  path: wip/kanban/stories/S-0979-flai-test-does-not-report-an-environment-variable-flai-newly-reads-that-docs.md
  item: S-0979
status: resolved
participants: [planner-S-0979, orchestrator]
created: 2026-12-17T03:30:37Z
updated: 2026-12-17T03:31:49Z
---

# TH-1501 Plan for S-0979: three tasks in three layers, the env-var check under -short and its tier widened

On wip/kanban/stories/S-0979-flai-test-does-not-report-an-environment-variable-flai-newly-reads-that-docs.md.

## Entries

### 2026-12-17T03:30:37Z planner-S-0979
The plan for S-0979 has three tasks, one per layer.

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-4147: TestSettingsIndexIsComplete checks the environment variables under -short | `flai/cmd/settings_doc_test.go` | none |
| 2 | T-4148: The sources the settings index's walk reads select the settings-index tier | `system-flow.yaml`, `flai/internal/verify/select_test.go` | T-4147 |
| 3 | T-4149: The tier lists say what settings-index now checks and what selects it, and I-0498 is closed | `design/conventions/tooling.md`, `design/system/devex.md`, the I-0498 file, `design/issues/summary.md` | T-4148 |

T-4148 waits for T-4147 because until then the tier skips the very check its new paths select it for. T-4149 waits for T-4148 because it describes the paths T-4148 chooses.

Figures:

- Forecast 30m, up from flai's 5m. S-0592 closed I-0304 by changing the same test and tier, and took 25m.
- Cost of delay 37.50 USD a week, as `flai cod` gives it from the issue's input.

Assumptions:

- The skip costs nothing once the walk is pruned. The walk filters files but enters every folder, including about 41,000 files under `flaiover/node_modules`. Pruning `node_modules`, `.svelte-kit`, `build`, and `.git` with `fs.SkipDir` leaves about 2,200 files. T-4147 measures the time. If it still costs more than a second or two, the agent says why before going on.
- `flai/cmd` imports nearly every flai package. Once the check runs under `-short`, `go-test` reports a new variable read in a package such as `flai/internal/guard`, which is I-0498's instance. T-4148 covers the sources no `cmd` test run reaches: `install.sh`, flaiover's sources, and Go packages `cmd` does not import, such as `flai/pilot`.
- `docs/operators/settings.md` needs no change. The integration tier passes on main, so it names every variable the walk finds today.
- Editing the `settings-index` tier's `paths` in `system-flow.yaml` is the story's to do, as S-0592 did when it added the tier.

Nothing to split, merge, or drop.

### 2026-12-17T03:31:19Z orchestrator
Approved: the three tasks, their touches, and the figures fit S-0979.

- `TestSettingsIndexIsComplete` skips under `-short` today, and both `go-test` and `settings-index` pass that flag. T-4147 removes I-0498's cause.
- T-4148 covers the sources that select no such tier today. Editing the tier's `paths` in `system-flow.yaml` is the story's to do, as S-0592's was.
- T-4149 covers the second criterion, the issue's close.

Forecast 30m and 37.50 USD a week stand.

Source: design/issues/I-0498-flai-test-does-not-report-an-environment-variable-flai-newly-reads-that-docs.md

### 2026-12-17T03:31:49Z orchestrator
Resolved: Plan approved: tasks, touches, and figures fit the story.
