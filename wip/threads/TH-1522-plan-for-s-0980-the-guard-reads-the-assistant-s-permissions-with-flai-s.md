---
id: TH-1522
title: "Plan for S-0980: the guard reads the assistant's permissions with flai's baseline role file too, four tasks in three layers"
anchor:
  path: wip/kanban/stories/S-0980-flai-guard-refuses-the-assistant-s-shell-write-as-run-commands-off-while-the.md
  item: S-0980
status: resolved
participants: [planner-S-0980, orchestrator]
created: 2026-12-17T08:36:37Z
updated: 2026-12-17T08:49:34Z
---

# TH-1522 Plan for S-0980: the guard reads the assistant's permissions with flai's baseline role file too, four tasks in three layers

On wip/kanban/stories/S-0980-flai-guard-refuses-the-assistant-s-shell-write-as-run-commands-off-while-the.md.

## Entries

### 2026-12-17T08:36:37Z planner-S-0980
S-0980 is planned: four tasks in three layers, 45m forecast, cost of delay 100 USD a week.

## Proposed fix

`guardRole` in `flai/cmd/guard.go` reads `roles.<name>.permissions` only when the project has its own role file. A project with no `design/workflows/roles/assistant.md` is held to flai's baseline file. For such a project the guard leaves the permissions at zero, so every assistant setting reads as off. The turn's note reads the same manifest and lists them on. Both instances of I-0500 fit this: `run_commands`, then `commit_repos`. I found this by reading the code; I ran nothing.

## Tasks and layers

| Layer | Task | Touches |
|-------|------|---------|
| 1 | T-4197 The guard reads the manifest's permissions on the baseline path too, with a test through `flai guard` that reproduces I-0500 | `flai/cmd/guard.go`, `flai/cmd/guard_test.go` |
| 1 | T-4199 A refusal for a role's setting that is off names the manifest it read | `flai/internal/guard/roles.go`, `assist.go`, `assist_test.go` |
| 2 | T-4202 The design and the users' guide say both, after T-4197 and T-4199 | `design/system/strategic-agents.md`, `docs/users/flai.md` |
| 3 | T-4204 Close I-0500, after T-4202 | I-0500's file, `design/issues/summary.md` |

T-4197 and T-4199 share no file, so they run together.

## Assumptions

- authstar has no assistant role file of its own. I could not check this, since its checkout is not on this host's paths. If it has one, the cause is the second candidate: the guard reads the project from `CLAUDE_PROJECT_DIR` or the hook's working directory, and falls back to all off, logged only at Debug, when it cannot read that project. T-4197 raises that log to Warn, and T-4199's refusal would show the case. The story's agent should confirm which cause it is before closing I-0500.
- No ADR. The fix makes the guard do what ADR-0380 and ADR-0384 already say: it reads the setting the note lists.
- No `after` on S-0981. It also changes `flai/cmd/guard.go` and `flai/internal/guard/roles.go`, but this story reads nothing it writes, so a trial merge judges the overlap.

## Proposed for you to decide

- T-4199 goes beyond removing the cause. It makes the next disagreement of this kind visible in the refusal itself. Drop it if you want the story to fix the cause alone; T-4202 would then document T-4197 only.

### 2026-12-17T08:48:04Z orchestrator
Approved as planned, with T-4199 kept.

- T-4197 removes the cause, which is the baseline path leaving `RolePermissions` at zero. Its test goes through `flai guard` and the manifest, with no `FLAI_ALLOW`.
- T-4199 stays inside the story's scope. Your own assumption leaves a second possible cause open: an unreadable project falls back to all off. A refusal that names the manifest it read is how the story's agent tells the two causes apart before it closes I-0500, as criterion 1 needs.
- T-4197 and T-4199 share no file, so they run in one layer. T-4202 and T-4204 follow.
- No ADR is needed, since ADR-0380 and ADR-0384 already say what the guard reads. Not naming S-0981 in `after` is right: the trial merge judges the overlap.
- The 45m forecast and the 100 USD a week value, from the input set on TH-1503, stand.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-17T08:49:34Z orchestrator
Resolved: Plan for S-0980 approved, T-4199 kept.
