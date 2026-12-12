---
id: T-3996
type: task
nature: improvement
title: Route a start's model calls, price its usage, and run the Claude Code check from the provider of the harness it started on
status: done
parent: S-0945
owner: alex
created: 2026-12-11T19:12:53Z
updated: 2026-12-12T02:56:46Z
transitions:
  - to: ready
    at: 2026-12-12T02:14:30Z
    by: agent-S-0945
  - to: in-progress
    at: 2026-12-12T02:14:30Z
    by: agent-S-0945
  - to: done
    at: 2026-12-12T02:56:46Z
    by: agent-S-0945
stream: S-0945
tags: [cli]
touches: [flai/internal/serve/agents_start.go, flai/internal/serve/agents.go, flai/internal/serve/agents_test.go, flai/internal/serve/usage.go, flai/internal/serve/usage_test.go, flai/internal/serve/claudecheck.go, flai/internal/serve/claudecheck_test.go, flai/internal/serve/budget.go, flai/internal/serve/budget_test.go, flai/internal/serve/container.go, flai/internal/serve/container_test.go, flai/internal/serve/gateway_test.go, flai/internal/harness/harness.go, flai/internal/harness/adapters.go, flai/internal/harness/harness_test.go, flai/internal/harness/opencode.go, flai/internal/harness/opencode_test.go, flai/internal/harness/container.go, flai/internal/harness/container_test.go, flai/cmd/serve_agent.go, flai/cmd/serve_usage.go]
after: [T-3995]
usage:
  source: log
  seconds: 2536
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1648
      output: 120728
      cache_read: 26808059
      cache_write: 1041939
      cost: 13.3821
---
# T-3996 Route a start's model calls, price its usage, and run the Claude Code check from the provider of the harness it started on

## Work

Implement ADR-0369 §2 and §3, and the refused start of §4:

- `provide` in `flai/internal/serve/agents_start.go` takes the provider from the harness the run starts on (T-3995's reader), and the run record (`agents.go`) keeps the harness's non-secret provider values (`api`, `base_url`, `key_env`, `spend_key_env`) beside the provider name, which is the harness's name. A start whose agent names a `provider` is refused, naming `flai serve agent harness <name> --api ... --base-url ... --key-env ...`.
- Adapters (`flai/internal/harness`): `claude-code` as today from the harness's provider; `opencode` gives OpenCode the gateway as a provider of its own configuration through `OPENCODE_CONFIG_CONTENT` (`@ai-sdk/anthropic` for `anthropic-messages`, `@ai-sdk/openai-compatible` for `openai-chat`, `@ai-sdk/openai` for `openai-responses`; `baseURL`; key from the `key_env` variable as `{env:VAR}`; `models`), replacing its refusal of a provider; `container` passes the key by name and the provider to its inner harness; `command` keeps `FLAI_PROVIDER*` and `{provider}` with the harness's name.
- `usage.go` prices a run from the provider values its start record or spend record keeps (ADR-0132), not by resolving a name; a record naming only a retired provider is priced by the harness or estimated.
- `budget.go`: the budget key is the harness's name when it carries a provider, else `BudgetKey` as now (ADR-0290).
- `claudecheck.go`: recorded per the `claude-code` harness name carrying a provider, else `anthropic`; reads the provider from the default agent's harness.
- Callers in `flai/cmd/serve_agent.go` and `serve_usage.go` whose serve signatures change (e.g. `AgentConfig.Providers`, `Measure`'s providers).

Waits for T-3995, whose fields it reads. Runs alone: T-3997 changes `flai/cmd` callers of what this task changes.

## Done when

Tests cover a start routed through a harness's provider for claude-code, opencode, container, and command, its pricing from the recorded values, the budget key, the check, and the refused old agent, and `flai test` passes on `flai/internal/serve`, `flai/internal/harness`, and `flai/cmd`.

## Notes
