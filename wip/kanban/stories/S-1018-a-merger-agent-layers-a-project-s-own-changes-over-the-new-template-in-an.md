---
id: S-1018
type: story
nature: feature
title: A merger agent layers a project's own changes over the new template in an upgrade's worktree, block by block, and records how it settled each
status: in-progress
parent: E-0042
owner: alex
created: 2026-12-19T19:38:44Z
updated: 2026-12-20T00:48:18Z
transitions:
  - to: ready
    at: 2026-12-19T19:53:18Z
    by: alex
  - to: in-progress
    at: 2026-12-20T00:48:18Z
    by: agent-S-1018
tags: [cli, template, agents]
topics: [template, cli, go, strategic-agents]
touches: [flai/internal/upgrade/resolve.go, flai/internal/upgrade/resolve_test.go, flai/cmd/upgrade_resolve.go, flai/cmd/upgrade_resolve_test.go, template/root/design/workflows/roles/merger.md, design/workflows/roles/merger.md, flai/internal/roles/baseline/merger.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, template/CHANGELOG.md, flai/internal/roles/baseline.go, flai/internal/roles/roles.go, flai/internal/conventions/conventions.go, flai/internal/guard/roles.go, flai/internal/guard/roles_test.go, flai/cmd/guard.go, flai/internal/serve/role.go, flai/internal/serve/merger.go, flai/internal/serve/merger_test.go, flai/internal/hostapi/writes_actions.go, flai/cmd/serve_actions.go, flai/cmd/serve_actions_test.go, docs/operators/settings.md, docs/operators/index.md, docs/users/flai.md, docs/users/flai-reference.md, design/system/flai-cli.md, design/system/strategic-agents.md]
after: [S-1015, S-1017]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 6
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 2
          output: 8
          cache_read: 94249
          cache_write: 14728
          cost: 0.0401
cost_of_delay:
  value: 109.09
  by: planner-E-0042
  at: 2026-12-19T19:47:59Z
forecast:
  duration: 2h
  delivery: 2026-12-20T06:03:00Z
  basis: "Its own forecast of 2h; 5th in the pull order with an in-progress limit of 2, behind S-1014, S-1020, S-1019, S-1021 and S-1022."
  by: flai
  at: 2026-12-20T00:48:05Z
finalized:
  by: alex
  at: 2026-12-19T19:52:59Z
---
# S-1018 A merger agent layers a project's own changes over the new template in an upgrade's worktree, block by block, and records how it settled each

## Goal

When a template upgrade session starts, a merge agent carries the project's own changes, such as its build and test customizations, over the new template, so that the operator reviews a merge rather than doing it. `flai serve` starts the merger, a built-in role, on the session's worktree; it reads each file's base, new template, and project versions, writes the merged file there, and records for each block how it settled it and why, leaving to the operator the blocks it cannot settle.

## Acceptance criteria

- [ ] A built-in role file, `merger.md`, in ADR-0207's format and as S-1015's ADR fixes it, is in `template/root/design/workflows/roles/`, `design/workflows/roles/`, and flai's baseline copy, alike byte for byte as `TestBaselineIsTheTemplatesRoles` requires (D-0433), and the roles README, here and in the template, names it
- [ ] `flai upgrade resolve <path> <block>` records a block's resolution and its note in the session's state, and the merger uses it, or the command the ADR names, for every block it settles
- [ ] `flai serve` starts the merger when a session starts, behind the host action the ADR names, on the session's worktree; its run shows as any strategic role's does, and its activity is logged
- [ ] `flai guard` lets the merger write only inside the upgrade's worktree and run only the commands its role file allows, and refuses it every other write
- [ ] A block the merger cannot settle stays a conflict, with its note saying why
- [ ] After the merger's run, each file whose project changes it carried over shows them as project lines in `flai upgrade status`; one session run by hand over a project with customized build and test scripts keeps those customizations, recorded in the narrative
- [ ] `design/system/strategic-agents.md` gains a section, `The merger`; `docs/operators/settings.md` names its host action; and the reference is regenerated

## Tasks
- T-4323 flai upgrade resolve records a block's resolution and note in the session's state
- T-4324 The merger's role file, in the template, in this repository, and in flai's baseline
- T-4325 flai guard holds the merger to the upgrade's worktree and the calls its role file allows
- T-4326 flai serve starts the merger on a new session behind the template upgrade host action
- T-4327 Run one session by hand over customized scripts, and describe the merger in the designs and guides

## Notes

- The last built-in role added, the assistant (S-0953 to S-0956), shows the footprint: its role files, `flai/internal/serve/assistant.go` for its launcher, `flai/internal/serve/role.go`'s `builtinRoles`, `flai/internal/guard/roles.go` and `flai/cmd/guard.go` for its rules, `flai/internal/conventions/conventions.go` for its verb, and `writes_actions.go` for its host action.
- The merger answers the operator's questions on a block in the story that builds block discussion; this story writes the merge and its notes.

### Planning

- Touches, all files:
  - `flai/internal/upgrade/resolve.go`, `flai/cmd/upgrade_resolve.go`, and their tests: layout.
  - The three `merger.md` copies, both roles READMEs, and `template/CHANGELOG.md`: design (criterion 1, D-0433). The changelog takes a line because the template's files change.
  - `flai/internal/roles/baseline.go`, `roles.go`, `flai/internal/conventions/conventions.go`, `flai/internal/guard/roles.go` and its test, `flai/cmd/guard.go`, `flai/internal/serve/role.go`, `merger.go` and its test, and `flai/internal/hostapi/writes_actions.go`: layout, from the files the assistant's stories, S-0953 to S-0956, changed for the same parts.
  - `flai/cmd/serve_actions.go` and its test: co-change with `writes_actions.go` (6% in S-1019's suggestion); they list the host actions `flai serve enable` takes.
  - `docs/operators/settings.md` (the host action's row and the flag tables), `docs/operators/index.md` (12%), `docs/users/flai.md` (39%), `design/system/flai-cli.md` (33%), `design/system/strategic-agents.md` (criterion 7), and `docs/users/flai-reference.md` (generated).
  - Left out: `design/conventions/strategic-agents.md` and its template copy (6%). The convention governs the four roles it names, and the assistant has no section there either; the ADR says if the merger needs one. `flai/internal/manifest/*` and `flai/internal/harness/*` (5% to 6%): a role's agent settings come through the existing roles map, and a task widens to them if the merger needs a setting of its own.
- `after`: S-1015, whose ADR names the role, its host action, and the commands it uses; and S-1017, whose session state, worktree, and commands the merger reads and calls.
- Tasks: layer 1 holds T-4323 (resolve) and T-4324 (the role file); layer 2 T-4325 (the guard, after T-4324) and T-4326 (the launcher and the host action, after T-4324, and after T-4323 since both write `docs/operators/settings.md`); layer 3 T-4327 (a run by hand and the documents).
- Forecast 2h, over the 1h9m `flai forecast` gives for size 35. S-0953, the last built-in role with a launcher, guard rules, and role files, took 2h24m against its 53m forecast; this story adds a command but keeps no conversation store. The delivery is the 18:44 `flai forecast` plays out, moved by the 51m added.
- Cost of delay 109.09 USD a week: `flai cod`'s share of E-0042's 500 USD a week by its 2h of 9h10m. Kept as given.
