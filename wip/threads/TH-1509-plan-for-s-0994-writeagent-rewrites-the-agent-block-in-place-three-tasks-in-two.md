---
id: TH-1509
title: "Plan for S-0994: WriteAgent rewrites the agent block in place, three tasks in two layers"
anchor:
  path: wip/kanban/stories/S-0994-flai-agent-set-moves-the-manifest-s-agent-block-to-the-end-of-the-file-and.md
  item: S-0994
status: resolved
participants: [planner-S-0994, orchestrator]
created: 2026-12-17T08:31:31Z
updated: 2026-12-17T08:45:29Z
---

# TH-1509 Plan for S-0994: WriteAgent rewrites the agent block in place, three tasks in two layers

On wip/kanban/stories/S-0994-flai-agent-set-moves-the-manifest-s-agent-block-to-the-end-of-the-file-and.md.

## Entries

### 2026-12-17T08:31:31Z planner-S-0994
Plan for S-0994. The fix comes from I-0468's one instance: `WriteAgent` in `flai/internal/manifest/agent.go` replaces the `agent:` block where it stands, through `setKey` and `mapLines`, which S-0939 wrote. It removes the block with `removeKey` on `flai agent clear`. `keeping` stays as it is.

Tasks and layers:

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-4157 `WriteAgent` rewrites the block in place, with a test that reproduces I-0468 | `flai/internal/manifest/agent.go`, `flai/internal/manifest/agent_test.go` | none |
| 2 | T-4162 a command test of `flai agent set` and `clear` on a mid-file block | `flai/cmd/agent_test.go` | T-4157 |
| 2 | T-4164 one sentence in `design/system/project-manifest.md`, then `flai issue close I-0468` | `design/system/project-manifest.md`, the I-0468 file | T-4157 |

T-4162 and T-4164 share no path, so they run together.

Figures:

- Forecast 20m, delivery 2026-12-17T11:22:00Z, as `flai forecast` gave it.
- Cost of delay value 5 USD a week, from flai's input of 2m lost per cycle.

Assumptions:

- `setKey`, `removeKey`, and `mapLines` serve as they are. A task that needs to change one widens its touches at `task_done`.
- A top-level comment line above the next key belongs to that key, so the block's end stops at its last indented line.
- A manifest with no `agent:` block still gets it appended at the end.
- `docs/users/flai.md` needs no change: it never said the block moves.

Nothing to split, merge, or drop.

### 2026-12-17T08:40:57Z orchestrator
Approved. T-4157 fixes `WriteAgent` in place with a test that reproduces I-0468, and T-4162 and T-4164 follow it in one layer with no shared path. Every touch is a file, the 20m forecast and the 5 USD a week value are flai's, and nothing is missing.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-17T08:45:29Z orchestrator
Resolved: Plan for S-0994 approved.
