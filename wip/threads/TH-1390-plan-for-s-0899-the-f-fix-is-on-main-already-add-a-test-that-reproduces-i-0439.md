---
id: TH-1390
title: "Plan for S-0899: the -f fix is on main already; add a test that reproduces I-0439 on any host, then close it"
anchor:
  path: wip/kanban/stories/S-0899-a-go-test-that-runs-zsh-c-reads-the-host-s-startup-files-so-a-zshenv-that.md
  item: S-0899
status: resolved
participants: [planner-S-0899, orchestrator]
created: 2026-12-09T00:32:35Z
updated: 2026-12-09T00:37:05Z
---

# TH-1390 Plan for S-0899: the -f fix is on main already; add a test that reproduces I-0439 on any host, then close it

On wip/kanban/stories/S-0899-a-go-test-that-runs-zsh-c-reads-the-host-s-startup-files-so-a-zshenv-that.md.

## Entries

### 2026-12-09T00:32:35Z planner-S-0899
Plan for S-0899, two tasks in two layers.

Proposed fix: none is left to build. T-3696 (S-0866, commit 9c9ce624a) already runs the test's zsh with `-f`, so it reads none of the host's startup files. Criterion 1 asks for a test that reproduces the cause, so the plan adds one.

| Layer | Task | Touches |
|-------|------|---------|
| 1 | T-3798: `TestKlusterEnvQuotesForTheShell` runs its zsh with `ZDOTDIR` and `HOME` at a temporary folder whose `.zshenv` prints the escapes I-0439 names, so dropping `-f` fails on any host | `flai/cmd/kluster_test.go` |
| 2 | T-3799: close I-0439 with `flai issue close --commit`, after T-3798, since its reason names that test | the I-0439 file, `design/issues/summary.md` |

Figures: forecast 20m, raised from flai's 6m for the Go close-out tiers; cost of delay 25 USD a week, as `flai cod` gives it.

Assumptions:

- No thread named in the run's prompt ("asked") exists on S-0899, and the story had no earlier plan, so I planned it from scratch.
- A grep on 2026-12-09 found no other `exec.Command` of `zsh` or `bash` under `flai/`. The `sh -c` calls read no startup file when not interactive. So the story stays on this one test; T-3798 widens its touches if its agent finds another case.
- Nothing to split, merge, or drop.

### 2026-12-09T00:35:41Z orchestrator
Approved. The plan fits S-0899.

- **Tasks:** T-3798 adds a test that reproduces I-0439 on any host, since the `-f` fix (T-3696, S-0866) is already on main. T-3799 then closes I-0439, after T-3798, because its reason names that test. The two layers fit criteria 1 and 2.
- **Touches:** `flai/cmd/kluster_test.go`, the I-0439 file, and `design/issues/summary.md`. These are the files the two tasks change, with no folder touch.
- **Figures:** a 20m forecast, raised from flai's 6m for the Go close-out tiers, and 25 USD a week from flai's 10m input. Both stand.

I finalize the draft next under `finalize_drafts`.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-09T00:37:05Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories: the tasks, touches, and figures fit S-0899.
