---
id: T-4030
type: task
nature: research
title: Find what stalls testMCPOverHTTP's dial to 127.0.0.1 under load, and propose the fix
status: done
parent: S-0941
owner: alex
created: 2026-12-11T19:15:51Z
updated: 2026-12-11T19:33:17Z
transitions:
  - to: ready
    at: 2026-12-11T19:18:27Z
    by: agent-S-0941
  - to: in-progress
    at: 2026-12-11T19:18:27Z
    by: agent-S-0941
  - to: done
    at: 2026-12-11T19:33:17Z
    by: agent-S-0941
stream: S-0941
tags: [flai, test]
usage:
  source: log
  seconds: 890
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 46
      output: 11976
      cache_read: 3794139
      cache_write: 110588
      cost: 1.7512
  strategic:
    - kind: orchestrator
      seconds: 6
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 1
          output: 2
          cache_read: 22468
          cache_write: 5051
          cost: 0.0096
---
# T-4030 Find what stalls testMCPOverHTTP's dial to 127.0.0.1 under load, and propose the fix

## Work

It waits for nothing: it is the first layer, and the fix task builds what it proposes.

- Reproduce the stall. From `flai/`, run `go test ./cmd -run 'TestAsTester/MCPOverHTTP' -count=50` under the load D-0492 describes (`GOMAXPROCS=1`, `taskset` on one core beside 40 busy loops), then the whole `flai/cmd` package as the integration tier runs it, until `sending initialize: dial tcp 127.0.0.1:<port>: i/o timeout` shows. Note how many runs it took and how long the failing dial waited: `http.DefaultTransport` bounds a dial at 30 s, so an `i/o timeout` means the SYN or SYN-ACK went unanswered that long.
- Find where the connection stalls. Candidates, each to confirm or rule out with evidence:
  - The host: S-0932 found that on this WSL2 host with mirrored networking a connection from 127.0.0.1 to 127.0.0.1 goes out to Windows and back (`wip/archive/agents/S-0932.md` § Decisions, D-0748), and D-0444 says a dial to a closed local port hangs to the connect timeout instead of being refused. A scratch program dialling a local listener many times under the same load, with no flai code, separates the host from flai; count timeouts, not resets.
  - A port Windows holds: I-0321 records that a port free in Linux can be a Windows listener's here, so the server's `127.0.0.1:0` port may answer from the wrong side.
  - The server: `listenMCP` in `flai/cmd/mcp_http.go` listens, the state the test polls is written, and only then `srv.Serve` starts; a connection made before `Serve` waits in the backlog. Read the server's log under the test's `.flai-cache` for the failing run.
  - The SDK: check go-sdk v1.8.0's `StreamableClientTransport` (`mcp/streamable.go` in the module cache) for a deadline or retry of its own on the `initialize` request.
- Write the cause, its evidence, and the fix proposed in the narrative's `## Decisions`. A reproduction written here stays in `flai/cmd/mcp_http_test.go` for the fix task to make the regression test.
- When the fix changes how `flai mcp http` serves, or retries a dial to hide a stall the host causes, ask on a thread on S-0941 before the fix task builds it: S-0932 chose no retry for a reset the host caused.

## Done when

- The narrative's `## Decisions` names the cause of I-0467's stall, the evidence for it, and the fix proposed.
- When the fix changes what `flai mcp http` does or adds a retry, a thread on S-0941 has asked for it.

## Notes
