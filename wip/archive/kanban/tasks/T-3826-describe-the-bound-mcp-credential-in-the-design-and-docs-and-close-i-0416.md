---
id: T-3826
type: task
nature: improvement
title: Describe the bound MCP credential in the design and docs, and close I-0416
status: done
parent: S-0897
owner: alex
created: 2026-12-09T02:16:04Z
updated: 2026-12-09T03:36:46Z
transitions:
  - to: ready
    at: 2026-12-09T03:32:40Z
    by: agent-S-0897
  - to: in-progress
    at: 2026-12-09T03:32:41Z
    by: agent-S-0897
  - to: done
    at: 2026-12-09T03:36:46Z
    by: agent-S-0897
stream: S-0897
tags: [docs, mcp, security]
touches: [design/system/flai-cli.md, design/system/agent-adapters.md, design/system/strategic-agents.md, docs/operators/index.md, docs/operators/settings.md, docs/users/flai.md, design/issues/I-0416-the-http-mcp-server-takes-an-agent-s-identity-from-the-x-flai-agent-header-or.md, design/system/agent-narrative.md]
after: [T-3824, T-3825]
usage:
  source: log
  seconds: 245
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 65
      output: 21952
      cache_read: 4975723
      cache_write: 182169
      cost: 2.486
---
# T-3826 Describe the bound MCP credential in the design and docs, and close I-0416

## Work

Rewrite each passage that says the HTTP MCP server knows a caller by `X-Flai-Agent`, or that a run is handed the project token, to say what T-3824 and T-3825 built, linking the ADR T-3822 wrote. It waits for T-3824 and T-3825 because it describes what they built.

- `design/system/flai-cli.md` § Commands, § pilot, the agent images' entrypoint, § The container harness, and § A strategic agent's container, its paragraph on the orchestrator over HTTP.
- `design/system/agent-adapters.md` § A container harness of flai's own and § Asking the owner before a protected write.
- `design/system/strategic-agents.md` § In a container (S-0509).
- `docs/operators/index.md` § MCP over HTTP; `docs/users/flai.md` § Configuration and § Serving agents over MCP; `docs/operators/settings.md`, the `FLAI_MCP_TOKEN` row.

Then close the issue with `flai issue close I-0416 --reason`, saying what fixed it and naming the ADR.

## Done when

- No design or docs passage says a run is handed the project token or that the header alone sets an agent's role.
- I-0416 is closed with its reason.
- `flai check --strict` and the markdown lint are clean.

## Notes
