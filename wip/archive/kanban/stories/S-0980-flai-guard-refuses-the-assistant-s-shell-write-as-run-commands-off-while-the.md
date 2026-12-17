---
id: S-0980
type: story
nature: remediation
title: flai guard refuses the assistant's shell write as run_commands off while the turn's note from flai lists run_commands as on in its settings
status: done
owner: alex
created: 2026-12-17T08:26:21Z
updated: 2026-12-17T10:12:28Z
transitions:
  - to: ready
    at: 2026-12-17T08:38:04Z
    by: assistant-c-20261217T082810Z-f9ac7c
  - to: in-progress
    at: 2026-12-17T09:07:21Z
    by: agent-S-0980
  - to: review
    at: 2026-12-17T10:10:07Z
    by: agent-S-0980
  - to: done
    at: 2026-12-17T10:12:28Z
    by: orchestrator
tags: [cli]
topics: [assistant]
touches: [flai/cmd/guard.go, flai/cmd/guard_test.go, flai/internal/guard/roles.go, flai/internal/guard/assist.go, flai/internal/guard/assist_test.go, design/system/strategic-agents.md, docs/users/flai.md, design/issues/I-0500-flai-guard-refuses-the-assistant-s-shell-write-as-run-commands-off-while-the.md, design/issues/summary.md, flai/cmd/guard_roles_test.go]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 3776
  priced_by: harness
  turns:
    - day: 2026-12-17
      ceremony: 1
      work: 56
  subagents:
    - type: general-purpose
      runs: 1
      calls: 12
      cost: 0.2753
      last: 2026-12-17T09:22:55Z
  models:
    - model: claude-opus-5-5
      input: 152
      output: 29515
      cache_read: 15649753
      cache_write: 439395
      cost: 6.8312
  strategic:
    - kind: planner
      seconds: 148
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 12
          output: 28
          cache_read: 1515244
          cache_write: 18903
          cost: 0.1047
        - model: claude-opus-5-5
          input: 265
          output: 8139
          cache_read: 27643271
          cache_write: 186877
          cost: 7.88
    - kind: orchestrator
      seconds: 220
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 43
          output: 386
          cache_read: 1674601
          cache_write: 194596
          cost: 0.6732
        - model: claude-sonnet-5-5
          input: 6
          output: 48
          cache_read: 44598
          cache_write: 33454
          cost: 0.0655
cost_of_delay:
  inputs:
    penalty_per_week: 100
    by: orchestrator
    at: 2026-12-17T08:30:17Z
  value: 100
  by: planner-S-0980
  at: 2026-12-17T08:36:05Z
forecast:
  duration: 45m
  delivery: 2026-12-17T09:53:00Z
  basis: "Its own forecast of 45m; 1st in the pull order with an in-progress limit of 2, behind S-0987 and S-0989."
  by: flai
  at: 2026-12-17T08:46:18Z
finalized:
  by: alex
  at: 2026-12-17T08:26:39Z
---
# S-0980 flai guard refuses the assistant's shell write as run_commands off while the turn's note from flai lists run_commands as on in its settings

## Goal

This story remediates [I-0500](../../../design/issues/I-0500-flai-guard-refuses-the-assistant-s-shell-write-as-run-commands-off-while-the.md), "flai guard refuses the assistant's shell write as run_commands off while the turn's note from flai lists run_commands as on in its settings". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0500 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0500 is closed with `flai issue close I-0500 --reason` saying what fixed it

## Tasks
- T-4197 flai guard reads a built-in role's roles.<name>.permissions from the manifest when the role is held to flai's baseline file
- T-4199 A role's refusal for a setting that is off names the manifest the guard read it from
- T-4202 The design and the users' guide say the guard reads a role's permissions from the project's manifest with the baseline role file too, and names it when one is off
- T-4204 Close I-0500 with flai issue close, saying the guard now reads the assistant's permissions from the manifest with flai's baseline role file too

## Notes

### Planning

Planned by planner-S-0980. The plan's thread is on S-0980.

Proposed fix, found by reading the code; nothing was run. In `flai/cmd/guard.go`, `guardRole` sets `g.RolePermissions` from `repo.Manifest.Roles[r.Name].Permissions` only inside its loop over the project's own role files. A project with no `design/workflows/roles/assistant.md` takes the `builtIn` case, which returns with `RolePermissions` left at its zero value. `guard.setting` in `flai/internal/guard/roles.go` then reads every assistant permission as off. The turn's note reads the same manifest through `Manifest.AssistantPermitted` (`flai/internal/serve/assistant.go`), so it lists them as on. Both instances fit: `run_commands`, then `commit_repos`, each refused while the note listed it on.

- T-4197 reads the manifest's permissions on the baseline path too, and reproduces I-0500 through `flai guard` in `flai/cmd/guard_test.go`. The existing rows there pass only through `FLAI_ALLOW`, never through the manifest.
- T-4199 makes a refusal for a role's setting name the manifest it read, so a disagreement of this kind shows at once.

A second possible cause stays open for the story's agent to rule out: the guard reads the project from `CLAUDE_PROJECT_DIR` or the hook's working directory (`assistantsProject`), and a project it cannot read falls back to all off with only a Debug log. T-4197 raises that log to Warn. T-4199's refusal would name such a case. authstar's role files could not be checked from here, since its checkout is not on this host's paths.

Touches:

- Design and layout: `flai/cmd/guard.go` and `flai/cmd/guard_test.go`, where the cause and its test are. `flai/internal/guard/roles.go`, `assist.go`, and `assist_test.go`, where the refusal text is.
- Co-change, from `flai touches suggest S-0980` seeded with `flai/cmd/guard.go`, `flai/cmd/guard_test.go`, and `flai/internal/guard/roles.go`: `design/system/strategic-agents.md` (9%), the design of the assistant's guard, and `docs/users/flai.md` (14%), the users' guide to its permissions. Left out from that list: `flai/internal/guard/guard.go`, `call.go`, the `.claude/settings.json` files, and `docs/users/flai-reference.md`. No field, rule, hook, or flag changes.
- Criterion 2: I-0500's file and `design/issues/summary.md`, which `flai issue close` writes.
- The story declared no touches. It keeps no folder touch.

No `after`. The story reads no output of an open story. S-0981 also changes `flai/internal/guard/roles.go` and `flai/cmd/guard.go` for the assistant, but this story builds on nothing S-0981 writes, so a trial merge judges the overlap.

Forecast 45m, delivery 2026-12-17T13:46:00Z.

- `flai forecast` gave 31m: 166 s per unit of size over 84 done remediation stories on claude-opus-5-5, times size 11 (2 criteria, 9 touches). The story is eleventh in the pull order.
- Raised by 14m for four tasks in three layers, and for a close-out that runs the integration and smoke tiers for a change under `flai/`. Those close-outs took 13m36s for S-0978 and 15m33s for S-0979 today.
- Delivery is flai's 13:32, moved by the 14 minutes added.

Cost of delay 100 USD a week, as `flai cod` works it out from `penalty_per_week: 100`. The orchestrator set that input on TH-1503, as the planner recommended there. It matches S-0976 and S-0981, which also hold back the assistant's fix of an upstream repository a story is blocked on. The figure stands.

### Accepted by the orchestrator

- Verified: 022d21602a3ee23ec4afe43cd058244566aebf84
- At: 2026-12-17T10:12:28Z

Verdict: pass
- 1: flai/cmd/guard.go, flai/cmd/guard_test.go, flai/cmd/guard_roles_test.go, flai/internal/guard/roles.go, flai/internal/guard/assist.go, flai/internal/guard/assist_test.go, design/system/strategic-agents.md, docs/users/flai.md
- 2: design/issues/I-0500-flai-guard-refuses-the-assistant-s-shell-write-as-run-commands-off-while-the.md, design/issues/summary.md
