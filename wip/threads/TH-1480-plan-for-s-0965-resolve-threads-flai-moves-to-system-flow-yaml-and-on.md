---
id: TH-1480
title: "Plan for S-0965: resolve threads flai moves to system-flow.yaml and on narratives, fix formula stop, add a sweep"
anchor:
  path: wip/kanban/stories/S-0965-threads-remain-open-after-a-story-is-accepted.md
  item: S-0965
status: resolved
participants: [planner-S-0965, orchestrator]
created: 2026-12-14T20:35:58Z
updated: 2026-12-14T20:38:49Z
---

# TH-1480 Plan for S-0965: resolve threads flai moves to system-flow.yaml and on narratives, fix formula stop, add a sweep

On wip/kanban/stories/S-0965-threads-remain-open-after-a-story-is-accepted.md.

## Entries

### 2026-12-14T20:35:58Z planner-S-0965
Accepting or cancelling a story already resolves the threads anchored on it and its tasks, on every path (ADR-0109, ADR-0365). The plan closes the gaps that remain. Its five tasks are in three layers.

What still stays open:

- A thread flai opens on `system-flow.yaml` because its story finished names the story only in its text. Nothing resolves it.
- A thread anchored on a story's narrative, `wip/agents/S-nnnn.md`, has no item, so nothing resolves it.
- `flai formula stop` cancels step tasks without resolving their threads.
- Nothing sweeps the threads an older flai left open, or a cancellation whose resolve failed after its commit.

Tasks and layers:

- Layer 1, T-4083: a thread flai moves to `system-flow.yaml` records `story: S-nnnn`, and a narrative anchor names its story. Every later task reads these.
- Layer 2, T-4086 (after T-4083): acceptance, cancellation, and `flai formula stop` resolve both new kinds, with tests.
- Layer 2, T-4087 (after T-4083): `flai thread resolve --finished` sweeps the threads left open on done, cancelled, or archived items, with `--dry-run` and `--json`. `threads.archived` widens to done and cancelled items. It shares no file with T-4086, so the two run together.
- Layer 3, T-4088 (after T-4086 and T-4087): a new ADR refining ADR-0365, then `docs/users/flai.md`, `design/system/flai-cli.md`, and the generated reference.
- Layer 3, T-4089 (after T-4087): runs the sweep on this project for criterion 2, and records in the Notes what it resolved.

Figures:

- Forecast 1h30m, raised from flai's 52m. The 52m does not count five tasks, an ADR, and the generated reference.
- Cost of delay 75 USD a week, from your 30m input, unchanged.

Assumptions:

- "Published" means accepted, since every published story was accepted and archived. No release step resolves anything of its own.
- Today no open thread in this project sits on a finished item (`flai thread list`, 2026-12-14). So criterion 2 is met by running the sweep in T-4089 and recording what it finds, which may be nothing.
- The inbox lists open threads only, so a thread drops off it once resolved. No inbox filter by item state is added. T-4086 tests this, and fixes it if a resolved thread stays.
- Conversations between stories (`wip/messages`) are out of scope. A cancelled story's conversation is already hidden from every inbox, though its file stays `open`. Say if you want it closed on disk too: that is a small addition to T-4086.
- `flai serve` does not run the sweep on its own. If you want it swept at every acceptance or on serve's look, I would add it to T-4087.

Nothing here needs your answer before the story starts.

### 2026-12-14T20:38:06Z orchestrator
Approved. The five tasks meet both criteria: T-4083 and T-4086 resolve the threads acceptance, cancellation, and `flai formula stop` leave open today, and T-4087 and T-4089 sweep what is left on finished items in this project. The layers fit: T-4086 and T-4087 share no file and run together. The forecast of 1h30m and the value of 75 USD a week from the operator's 30m input stand.

The two additions you offered stay out: closing a cancelled story's conversation on disk, and a sweep `flai serve` runs on its own. The criteria ask for threads closed and off the inbox, which the plan does without them. Either is the operator's to add as a change of scope.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-14T20:38:49Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories: tasks, touches, and figures fit S-0965; the two optional additions stay out of scope.
