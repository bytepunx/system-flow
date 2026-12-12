---
id: T-3991
type: task
nature: feature
title: Start each agent on the harness its name resolves to, refuse a disabled harness, and start nothing for a disabled agent
status: done
parent: S-0944
owner: alex
created: 2026-12-11T19:12:23Z
updated: 2026-12-12T21:11:39Z
transitions:
  - to: ready
    at: 2026-12-12T20:22:11Z
    by: agent-S-0944
  - to: in-progress
    at: 2026-12-12T20:22:11Z
    by: agent-S-0944
  - to: done
    at: 2026-12-12T21:11:38Z
    by: agent-S-0944
stream: S-0944
tags: [cli]
touches: [flai/internal/serve/agents_start.go, flai/internal/serve/agents_test.go, flai/internal/serve/role.go, flai/internal/serve/role_test.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/harness/adapters.go, flai/cmd/serve_agent.go, flai/internal/serve/agents.go, flai/internal/serve/agents_harness.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_restart.go, flai/internal/serve/analyze.go, flai/internal/serve/budget.go, flai/internal/serve/commit.go, flai/internal/serve/curate.go, flai/internal/serve/default_agent_test.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_hold.go, flai/internal/serve/plan.go, flai/internal/serve/restart.go, flai/internal/serve/start.go]
after: [T-3990]
usage:
  source: log
  seconds: 2967
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1732
      output: 72996
      cache_read: 14986501
      cache_write: 749901
      cost: 8.7441
---
# T-3991 Start each agent on the harness its name resolves to, refuse a disabled harness, and start nothing for a disabled agent

## Work

In `flai/internal/serve/agents_start.go` and `role.go`, resolve the agent's harness name through the project's named harnesses (`harness.For`), refuse a start on a disabled harness with a reason naming it and the Harnesses page, and start nothing for an agent with `enabled: false`, giving the run's reason as the agent disabled, for a story's agent, a sub-agent role, each built-in strategic role, and each defined role. Waits for T-3990, whose manifest fields it reads.

## Done when

`agents_test.go`, `role_test.go`, and `harness_test.go` cover the name resolved, the old adapter-type name, the disabled harness, and the disabled agent for a story and a strategic role, and `flai test` passes on the changed packages.

## Notes
