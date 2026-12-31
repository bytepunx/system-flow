---
id: T-4767
type: task
nature: remediation
title: A request that a running flai serve did not take says flai serve runs, not that it is not running
status: done
parent: S-1105
owner: alex
created: 2026-12-30T15:17:19Z
updated: 2026-12-31T18:31:05Z
transitions:
  - to: ready
    at: 2026-12-31T18:03:40Z
    by: system-flow
  - to: in-progress
    at: 2026-12-31T18:03:40Z
    by: system-flow
  - to: done
    at: 2026-12-31T18:31:05Z
    by: agent-S-1105
stream: S-1105
tags: [cli]
touches: [design/adrs/README.md, flai/internal/serve/serve.go, flai/internal/serve/serve_test.go, flai/internal/closeout/closeout.go, flai/internal/closeout/closeout_test.go, flai/internal/mcpserver/verify.go, flai/internal/mcpserver/verify_test.go, flai/cmd/mcp.go, flai/cmd/mcp_http.go, flai/cmd/verify.go, flai/cmd/verify_test.go, flai/cmd/accept_resolve.go, flai/cmd/accept_resolve_test.go, docs/users/flai-reference.md, design/adrs/0430-the-asker-of-a-close-out-is-told-flai-serve-is-not-running-only-when-it-is-not.md, flai/cmd/accept.go, flai/internal/mcpserver/server.go]
usage:
  source: log
  seconds: 1645
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 731
      output: 24940
      cache_read: 2792758
      cache_write: 229973
      cost: 2.5307
---
# T-4767 A request that a running flai serve did not take says flai serve runs, not that it is not running

## Work

Waits for no task. It shares no file with the task on the request loop, so the two run together.

`closeout.Ask` says flai serve is not running whenever a request is not taken in time. It never checks.

1. Write an ADR with `flai adr new` that refines ADR-0229 §1: the asker is told flai serve is not running only when it is not, or does not serve the project. When it runs and serves it, the asker is told so, and to ask again.
2. Let the caller of `closeout.Ask` say whether flai serve runs for the project, as a function on `closeout.Wait`, so that `closeout` reads no state of flai serve's itself. The answer comes from `serve.Dir.ReadStatus` and the project's root among its connections, as `StoryAgentCanRun` reads them.
3. Give the case its own error beside `ErrServeNotTaking`, naming flai serve's process. The request is withdrawn in both cases.
4. Use it in the MCP tool `verify` over stdio and over HTTP, in `flai verify --job`, and in `flai accept --resolve`, whose refusal says to start flai serve.
5. Say both cases in the tool's description and in the help of `flai verify`, then regenerate `docs/users/flai-reference.md` with `make flai-reference`.

## Done when

- With flai serve's status fresh and serving the project, a request not taken is withdrawn and the error says flai serve runs and to ask again. It does not say to run the close-out by hand.
- Tests cover the other paths: no status file, a stale status, a dead process, and a flai serve that does not serve the project each keep today's words; and a caller that cannot tell keeps them too.
- A test covers each of the three callers in the new case.
- The ADR is accepted and in the index, and `TestReferenceIsCurrent` passes.

## Notes
