---
id: T-4485
type: task
nature: improvement
title: The MCP wait's and the harness refusals carry Start MCP, then Start the agent, or the harness setting that lets the agent start
status: done
parent: S-1056
owner: alex
created: 2026-12-23T20:59:03Z
updated: 2026-12-25T08:11:59Z
transitions:
  - to: ready
    at: 2026-12-25T07:27:37Z
    by: agent-S-1056
  - to: in-progress
    at: 2026-12-25T07:27:37Z
    by: agent-S-1056
  - to: done
    at: 2026-12-25T08:11:58Z
    by: agent-S-1056
stream: S-1056
tags: [cli]
touches: [flai/internal/serve/agents_start.go, flai/internal/serve/agents.go, flai/internal/serve/usage.go, flai/internal/serve/agents_test.go, flai/internal/serve/mcpwait_test.go, flai/internal/serve/usage_test.go, flai/internal/actions/refusal_agent.go, flai/internal/actions/refusal_test.go, flai/internal/serve/container_test.go]
after: [T-4484]
usage:
  source: log
  seconds: 2661
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 363
      output: 10305
      cache_read: 4513245
      cache_write: 118385
      cost: 1.9658
  strategic:
    - kind: orchestrator
      seconds: 10
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 6
          output: 36
          cache_read: 199773
          cache_write: 33503
          cost: 0.0882
---
# T-4485 The MCP wait's and the harness refusals carry Start MCP, then Start the agent, or the harness setting that lets the agent start

## Work

Carry the actions of rows B41, B43, B44, B45, and B75:

- `mcpWait.Error` in `flai/internal/serve/agents_start.go` (B41): `host.process` for `mcp` and `start`, then `agent.start` for the story.
- `providerKeys` in `agents_start.go` (B43): no button can name the variable, so it carries the guide's `reason` and `guide`, as a shell-only step's refusal does, and its words say that the Harnesses page names another variable (TH-1646). Setting the variable itself stays in a shell.
- `startAllowed` in `flai/internal/serve/agents.go` (B44, B45): `settings.harness` with `guard` or `deny_protected`. Turning on `auto-approve` stays in a shell (ADR-0086), with the guide's reason.
- `spendOf` in `flai/internal/serve/usage.go` (B75): as B43, the guide's reason and no button (TH-1646).
- `heldOrphan` in `agents_start.go` (TH-1612 proposal 2): drop `flai serve agent restart` from the failed run's error. It is a run's words, not a refusal, so it carries no action.

The refusal keeps its words for a shell user; they say what stopped the agent and name no command.

## Done when

- [ ] Each refusal carries its actions with the right method and parameters.
- [ ] Tests in `agents_test.go`, `mcpwait_test.go`, and `usage_test.go` find each action, and the shell-only parts carry no action.

## Notes

Second layer, beside T-4486, which changes other files.
