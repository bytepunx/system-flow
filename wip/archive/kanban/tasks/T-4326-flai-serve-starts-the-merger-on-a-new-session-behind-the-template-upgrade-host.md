---
id: T-4326
type: task
nature: feature
title: flai serve starts the merger on a new session behind the template upgrade host action
status: done
parent: S-1018
owner: alex
created: 2026-12-19T19:43:12Z
updated: 2026-12-20T02:15:11Z
transitions:
  - to: ready
    at: 2026-12-20T01:49:21Z
    by: agent-S-1018
  - to: in-progress
    at: 2026-12-20T01:49:21Z
    by: agent-S-1018
  - to: done
    at: 2026-12-20T02:15:11Z
    by: agent-S-1018
stream: S-1018
tags: [cli, agents]
touches: [flai/internal/serve/role.go, flai/internal/serve/merger.go, flai/internal/serve/merger_test.go, flai/internal/hostapi/writes_actions.go, flai/cmd/serve_actions_test.go, docs/operators/settings.md, flai/internal/agentimage/agentimage.go, flai/internal/harness/adapters.go, flai/internal/harness/harness.go, flai/internal/serve/agents_start.go, flai/cmd/serve_agent.go, flai/internal/agentimage/status_test.go, flai/internal/harness/harness_test.go, flai/internal/serve/agents.go, flai/internal/serve/serve.go]
after: [T-4323, T-4324]
usage:
  source: log
  seconds: 1550
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1601
      output: 75572
      cache_read: 18148891
      cache_write: 571144
      cost: 8.4949
---
# T-4326 flai serve starts the merger on a new session behind the template upgrade host action

## Work

Add the host action S-1015's ADR names to `writes_actions.go` and `flai/cmd/serve_actions.go`, with its row in `docs/operators/settings.md`. In `flai/internal/serve/merger.go`, start the merger when a session starts, behind that action, in the session's worktree, with the start prompt its role file renders over the session; add it to `builtinRoles` in `role.go`, so its run shows and its activity is logged as any strategic role's. Test that a session start starts one run, that the host action off starts none, and that a second start while one runs starts none. It waits for T-4324, whose role file it starts, and for T-4323, since `docs/operators/settings.md` is in both and T-4323's resolve command is what the started run calls.

## Done when

A session start starts the merger once behind its host action, under tests, and the settings index names the action.

## Notes

- The `template-upgrade` host action is added, off by default; `AgentConfig.TemplateUpgrade` carries it into serve (`flai/cmd/serve_agent.go`, `flai/internal/serve/agents.go`).
- `mergerWatch` (started per served project in `serve.go`) reads `session.json` every 2 s and starts the merger once per session, keyed by branch and `started_at`, unless a recorded merger run started at or after it, so a restart of serve does not start it again.
- Runs go through `roleRun(..., builtin=true)` with role `merge`, in the main checkout (not the worktree, per the story's decision), recorded under `roles.merger`, journalled under `template-upgrade`, and logged in `wip/agents/merger.md`.
- `serve.Merge` is the asked start; no command calls it yet (S-1021's `block --say` will).
- The harness runs role `merge` (`--agent merger`, `FLAI_ROLE=merge`); the merger is in `agentimage.builtinRoles`. The container harness refuses it, as it does the assistant.
- Tests: three in `merger_test.go`, `TestClaudeCodeStartsTheMerger`, `TestServeTemplateUpgradeAction`.
