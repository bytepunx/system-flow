---
id: T-3823
type: task
nature: improvement
title: The HTTP MCP server takes the caller's name from a credential bound to it, and serves the project token's caller unbound
status: done
parent: S-0897
owner: alex
created: 2026-12-09T02:15:44Z
updated: 2026-12-09T02:39:22Z
transitions:
  - to: ready
    at: 2026-12-09T02:22:04Z
    by: agent-S-0897
  - to: in-progress
    at: 2026-12-09T02:22:04Z
    by: agent-S-0897
  - to: done
    at: 2026-12-09T02:39:22Z
    by: agent-S-0897
stream: S-0897
tags: [mcp, security, go]
touches: [flai/internal/mcphttp/credential.go, flai/internal/mcphttp/credential_test.go, flai/internal/mcphttp/mcphttp.go, flai/internal/mcphttp/mcphttp_test.go]
after: [T-3822]
usage:
  source: log
  seconds: 1038
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 36
      output: 12172
      cache_read: 2758918
      cache_write: 101008
      cost: 1.3784
---
# T-3823 The HTTP MCP server takes the caller's name from a credential bound to it, and serves the project token's caller unbound

## Work

Build the credential T-3822's ADR decides, in `flai/internal/mcphttp`. It waits for T-3822 because the ADR fixes the credential's form.

- `credential.go`: make the credential for an agent name from the project token, and check one against a name in constant time, as the ADR says.
- `mcphttp.go` `handler.ServeHTTP`: after the `Origin` refusal, read the bearer. A bound credential gives the caller its name, whatever `X-Flai-Agent` or the client name says. The project token gives the name the caller claims, marked unbound. Anything else is refused with 401, as today.
- Pass whether the name is bound to `Options.NewServer`, and key the pool on the name and that mark, so that an unbound caller never reaches a server built for a bound one.
- Keep the request log naming the agent and never the token or the credential.

## Done when

- `credential_test.go` covers making and checking a credential, and a wrong name or a wrong project token failing the check.
- `mcphttp_test.go` shows: a bound credential for one name with `X-Flai-Agent` naming another is served as the credential's name; the project token with `X-Flai-Agent: orchestrator` is served unbound; an unknown bearer gets 401; the log holds no credential.
- `flai test flai/internal/mcphttp` passes.

## Notes
