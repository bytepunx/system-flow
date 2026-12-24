---
id: T-4399
type: task
nature: improvement
title: The curator's limit thread carries Curate now, and the strategic agents' host action texts carry Turn on
status: done
parent: S-1034
owner: alex
created: 2026-12-23T03:53:39Z
updated: 2026-12-24T17:37:58Z
transitions:
  - to: ready
    at: 2026-12-24T16:54:55Z
    by: agent-S-1034
  - to: in-progress
    at: 2026-12-24T16:54:55Z
    by: agent-S-1034
  - to: done
    at: 2026-12-24T17:37:58Z
    by: agent-S-1034
stream: S-1034
tags: [cli]
touches: [flai/internal/serve/curate.go, flai/internal/serve/curate_test.go, flai/internal/serve/role.go, flai/internal/serve/role_test.go, flai/internal/serve/plan.go, flai/internal/serve/plan_test.go, flai/internal/serve/analyze.go, flai/internal/serve/analyze_test.go, flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, flai/cmd/analyze_test.go, flai/cmd/assistant_test.go, flai/cmd/curate_test.go, flai/cmd/plan_test.go, flai/cmd/role_test.go, flai/internal/serve/assistanthost_test.go]
after: [T-4397]
usage:
  source: log
  seconds: 2583
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 620
      output: 32669
      cache_read: 8700076
      cache_write: 311291
      cost: 4.1866
---
# T-4399 The curator's limit thread carries Curate now, and the strategic agents' host action texts carry Turn on

## Work

Criteria 2, 5, and 6. It waits for T-4397, whose constructors it uses.

- `curateLimitText` (`flai/internal/serve/curate.go`, about line 353, row A20): `curate.run`. `curateCheck` (B38): `settings.action` for `curate`.
- `roleCheck` in `flai/internal/serve/role.go` (about line 176, B34): `settings.action` for the role's host action. The activity-to-command map (`builtinRoles`, `RunRole`, about lines 51–57 and 108, B35) and `definedRole` (about line 209, B132): the method each built-in role starts with (`plan.run`, `orchestrate.start`, `analyze.run`, `curate.run`) as an action where a button can supply its parameters, and words that name no command.
- `planCheck` in `plan.go` (about line 147, B36), `analyzeCheck` in `analyze.go` (about line 161, B37), and `assistantOn` in `assistant.go` (about line 83, B39): `settings.action` for the host action each names.
- `assistantStarter.Check` in `assistant.go` (about line 145, B40): `host.process` to start the project's MCP server, in place of `flai mcp start`.

## Done when

- Tests in each file's `_test.go` find the action with its method and parameters, and the operator's words name no command.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043. Widened by agent-S-1034 to rows B35, B40, and B132.
