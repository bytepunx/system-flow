---
id: ADR-0348
title: "The HTTP MCP server knows a caller by a credential flai serve makes for each run it starts and records by its hash, and the project token's caller is served under the name it claims with no orchestrator role and no auto-approve"
status: accepted
date: 2026-12-09
supersedes: []
superseded_by: []
refines: [ADR-0216, ADR-0243, ADR-0278]
topics: [mcp, security]
---

# ADR-0348 The HTTP MCP server knows a caller by a credential flai serve makes for each run it starts and records by its hash, and the project token's caller is served under the name it claims with no orchestrator role and no auto-approve

## Context

The HTTP MCP server (`flai mcp start`, [ADR-0030](0030-mcp-is-served-by-flai-on-the-host-over-stdio-and-http-and-the-dashboard-s-api.md)) admits a caller that holds the project's one bearer token ([ADR-0216](0216-the-http-mcp-server-s-gates-are-the-bearer-token-and-the-origin-refusal.md)) and takes its name from the `X-Flai-Agent` header, else from the client name in the request's body. Two grants hang on that name. [ADR-0243](0243-over-http-permission-prompt-honours-the-auto-approve-host-action-only-for-the.md) honours `auto-approve` for the caller whose name is the running agent of the story whose worktree the write is in. [ADR-0278](0278-the-orchestrator-accepts-through-an-mcp-tool-that-runs-flai-accept-on-the-host.md) §3 gives the orchestrator's role, and with it `accept`, `resolve`, `queue_add`, and `release_publish`, to the caller whose name is the orchestrator's running run. Both ADRs say the name alone is not enough, yet over HTTP the name is all the server has.

[I-0416](../issues/I-0416-the-http-mcp-server-takes-an-agent-s-identity-from-the-x-flai-agent-header-or.md) records what follows. `flai serve` hands every run in a container the same project token in `FLAI_MCP_TOKEN`. A story's agent in a container that sends `X-Flai-Agent: orchestrator` while the orchestrator runs is served as the orchestrator, and as another story's agent under `auto-approve`; a prompt injection in a thread or a document is how such a header gets sent. The server also builds one MCP server per name and reads the role once, when it builds it, so a caller under the orchestrator's name keeps the role after that run has ended.

Two ways to make the name more than a claim were weighed.

- **A credential derived from the project token**, such as an HMAC of the agent's name keyed by the token. It needs no store, but anything that can read `.flai-cache/mcp.token` can mint any name's credential, and a strategic agent's container mounts the main checkout read-write ([ADR-0247](0247-a-strategic-agent-s-container-mounts-the-main-checkout-read-write-at-its-host.md)), `.flai-cache` included. A planner in a container could then mint the orchestrator's.
- **A random credential per run**, which `flai serve` makes when it starts the run and records, as a hash, on the run in `agents.json` in its own folder beside the operator's configuration. No container mounts that folder, and the hash does not give the credential back. The server reads `agents.json` already, for ADR-0243 and ADR-0278.

## Decision

**The HTTP MCP server knows a caller by a credential flai serve makes for each run it starts and records by its hash, and the project token's caller is served under the name it claims with no orchestrator role and no auto-approve.** This refines ADR-0216's gates, ADR-0243 §2, and ADR-0278 §3. The stdio server and the folder server are unchanged.

1. **The run's credential.** When `flai serve` starts a run whose harness reaches flai over HTTP, a story's agent or a strategic agent's, it makes a credential of 32 random bytes, hands it to the run in `FLAI_MCP_TOKEN` in place of the project token, and records its SHA-256, in hex, on the run in `agents.json`, never the credential itself. The variable keeps its name, so the container harness, pilot, and the MCP file they write need no change.
2. **Two kinds of bearer.** The server compares the bearer with the project token first, in constant time. A bearer that is not the project token is a run's credential only when its hash is the one recorded on a run of the project that has not ended, has no start error, and whose process, once recorded, is alive and is the one it started. Any other bearer is refused with 401, as today.
3. **A bound caller's name is its run's.** A caller that presents a run's credential is that run's agent: the server takes its name from the run's record and ignores `X-Flai-Agent` and the client name. Every request is checked again, so a run's credential stops admitting the moment its run ends.
4. **The project token's caller is unbound.** A caller that presents the project token, which `flai mcp token` prints for a session the operator starts by hand, is served under the name it claims, from `X-Flai-Agent` or the client name, as before. It gets no orchestrator role, whatever name it claims, and `permission_prompt` asks it on a thread even under `auto-approve`.
5. **The grants follow the binding.** Only a bound caller whose run is the orchestrator's gets the orchestrator's role (ADR-0278 §3), and only a bound caller whose run is the story's agent for the story whose worktree holds the path is allowed a protected write at once under `auto-approve` (ADR-0243 §2). The server keeps a bound caller's MCP server apart from an unbound caller's of the same name, so an unbound caller never reaches a server built with the role. Since each request is authenticated against the live run, a kept server with the role answers only while that run runs.
6. **Logs.** The server logs the name a request is served under and whether it is bound, never the bearer, the credential, or its hash.

## Consequences

- A story's agent in a container can no longer be served as the orchestrator or as another story's agent: its credential names its own run, and the project token it no longer holds would give it neither role nor auto-approve.
- A strategic agent's container can still read the project token through the main checkout it mounts. With it, it is served only as an unbound caller, as a session started by hand is.
- A session the operator starts by hand over HTTP with `flai mcp token` keeps every tool it had; it loses only the orchestrator's role and auto-approve, which it held only by claiming a run's name.
- `flai mcp token --rotate` still replaces the project token. A run's credential ends with its run, and a run started again gets a new one.
- A session of the 2025-11-25 revision is routed by its `Mcp-Session-Id`, which the SDK makes at random. Every request in it is still authenticated, so a run's session ends with its run.
- `agents.json` grows one field per run. A run recorded before this change has no hash and admits no bound caller.

## Alternatives considered

- **A credential derived from the project token.** Rejected above: whatever reads the project token mints any name's credential, and strategic containers can read it.
- **Keep the name from `X-Flai-Agent` and check it against the live run alone.** That is what ADR-0243 and ADR-0278 do today, and I-0416 is the result: every holder of the token can name a live run.
- **Refuse the project token over HTTP.** It would end the sessions the operator starts by hand over HTTP, which use it with `flai mcp token`; they lose nothing they are meant to have under this decision.
- **Keep a store of per-run tokens in the project's `.flai-cache`.** A strategic container mounts that folder read-write and could add one of its own; flai serve's folder is mounted by no container.
