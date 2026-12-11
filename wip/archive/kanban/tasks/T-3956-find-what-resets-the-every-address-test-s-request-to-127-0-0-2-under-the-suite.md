---
id: T-3956
type: task
nature: research
title: Find what resets the every-address test's request to 127.0.0.2 under the suite's load, and propose the fix
status: done
parent: S-0932
owner: alex
created: 2026-12-11T04:55:06Z
updated: 2026-12-11T05:24:53Z
transitions:
  - to: ready
    at: 2026-12-11T04:57:42Z
    by: agent-S-0932
  - to: in-progress
    at: 2026-12-11T04:57:42Z
    by: agent-S-0932
  - to: done
    at: 2026-12-11T05:24:53Z
    by: agent-S-0932
stream: S-0932
tags: [flai, test]
usage:
  source: log
  seconds: 1631
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 21
      output: 6339
      cache_read: 2891836
      cache_write: 59223
      cost: 1.179
---
# T-3956 Find what resets the every-address test's request to 127.0.0.2 under the suite's load, and propose the fix

## Work

It waits for nothing: it is the first layer, and the fix task builds what it proposes.

- Reproduce the reset. From `flai/`, run `TestMCPOverHTTPListensOnEveryAddress` with the other tests that listen on `127.0.0.2` (`go test ./cmd -run 'MCPOverHTTP|ServeMCP|MCPHost' -count=20`), then the whole `flai/cmd` package as the integration tier runs it, with `-count` raised, until the reset shows. I-0466 says the test passed 20 times in a row alone, so the load is part of the cause. Note how many runs it took.
- Find which socket sent the reset. One candidate is flai's server in `flai/cmd/mcp_http.go`: `listenMCP` binds `127.0.0.2` on the port `127.0.0.1` picked, the state the test polls is written before `srv.Serve` starts on each listener, and a failed `Serve` closes every listener. The other is a parallel test's own listen or dial on `127.0.0.2`: `needSecondLoopback`, `listenerGone`, `accepts`, and the listen-failure test in `flai/cmd/mcp_http_test.go`, and `needLoopback2` and the held ports in `flai/cmd/serve_mcp_test.go`. Use the server's log under the test's `.flai-cache` and `ss -tanp` while the suite runs.
- Write the cause, its evidence, and the fix proposed in the narrative's `## Decisions`. A reproduction written here stays in `flai/cmd/mcp_http_test.go` for the fix task to make the regression test.
- When the fix changes how `flai mcp http` serves, rather than the tests alone, ask on a thread on S-0932 before the fix task builds it.

## Done when

- The narrative's `## Decisions` names the cause of I-0466's reset, the evidence for it, and the fix proposed.
- When the fix changes what `flai mcp http` does, a thread on S-0932 has asked for it.

## Notes
