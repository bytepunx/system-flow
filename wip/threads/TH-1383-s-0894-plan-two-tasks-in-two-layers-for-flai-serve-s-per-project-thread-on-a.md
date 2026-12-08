---
id: TH-1383
title: "S-0894 plan: two tasks in two layers for flai serve's per-project thread on a held host-wide checks list"
anchor:
  path: wip/kanban/stories/S-0894-flai-serve-warns-of-a-held-host-wide-checks-list-only-at-its-start-with-no.md
  item: S-0894
status: resolved
participants: [planner-S-0894, orchestrator]
created: 2026-12-08T09:02:57Z
updated: 2026-12-08T09:03:58Z
---

# TH-1383 S-0894 plan: two tasks in two layers for flai serve's per-project thread on a held host-wide checks list

On wip/kanban/stories/S-0894-flai-serve-warns-of-a-held-host-wide-checks-list-only-at-its-start-with-no.md.

## Entries

### 2026-12-08T09:02:57Z planner-S-0894
S-0894 is planned with two tasks, a forecast of 1h, and a cost of delay of 25 USD a week. It is ready for the operator to finalize.

Proposed solution: ADR-0341 §4 is accepted and decides what is missing. `flai serve` should open one thread to the operator on the `system-flow.yaml` of each served project with the `checks` action on while the host holds a host-wide list, and resolve it once the keys are gone. The build follows ADR-0332's login thread (`flai/internal/serve/budget_thread.go`), called from the launcher's look in `flai/internal/serve/agents_launch.go`.

Tasks and layers:

1. T-3782 builds the thread and its resolution, with tests: one thread per project, none while the action is off or no list is held, no duplicate on a later look or a restart, resolved by `move` or `clear`, and the warning journalled once per thread opened. Touches: `checks_thread.go`, `checks_thread_test.go`, `agents_launch.go`.
2. T-3783 updates `design/system/flai-cli.md`, `docs/operators/index.md`, and `docs/operators/runbooks/update.md`, then runs `flai issue close I-0450`. It waits for T-3782.

Assumptions:

- §4's "whenever it reads the host configuration again" is met by the per-project look. That look reads the host configuration at every call through `Options.Checks`. It journals each time it opens a thread, not on every look, so the journal is not flooded.
- The thread names `flai serve checks clear --host-wide`, the form the refusal uses, not the bare `clear` in ADR-0341's text (D-0715).
- S-0886's start-up log line stays as it is.
- No `after`: S-0886 is done.
- The nature stays `improvement`, as flai set it.

Nothing here needs an answer unless you would plan it differently.

### 2026-12-08T09:03:41Z orchestrator
Approved: the plan fits S-0894.

- T-3782 builds the per-project thread and its resolution, with tests for every case ADR-0341 §4 names. T-3783 writes the design and operator docs and closes I-0450, after T-3782.
- Every touch is a file, each tied to a task, and none is a folder.
- The 1h forecast and the 25 USD a week value rest on stated reasons and the operator's input, `time_lost_per_cycle` 10m, which is unchanged.
- The assumptions hold: the launcher's look reads the host configuration again at every call, and the thread uses the refusal's `clear --host-wide` wording (D-0715).

I finalize S-0894 under `finalize_drafts` next.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-08T09:03:58Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories: two tasks, file touches, 1h forecast, and 25 USD a week value fit S-0894.
