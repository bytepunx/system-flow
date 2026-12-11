---
id: T-4033
type: task
nature: remediation
title: Fix what stalls testMCPOverHTTP's dial, with a test that reproduces the cause
status: done
parent: S-0941
owner: alex
created: 2026-12-11T19:15:59Z
updated: 2026-12-11T19:39:33Z
transitions:
  - to: ready
    at: 2026-12-11T19:33:28Z
    by: agent-S-0941
  - to: in-progress
    at: 2026-12-11T19:33:29Z
    by: agent-S-0941
  - to: done
    at: 2026-12-11T19:39:33Z
    by: agent-S-0941
stream: S-0941
tags: [flai, test]
touches: [flai/cmd/mcp_http_test.go]
after: [T-4030]
usage:
  source: log
  seconds: 364
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 40
      output: 10464
      cache_read: 3314896
      cache_write: 96620
      cost: 1.53
  strategic:
    - kind: orchestrator
      seconds: 6
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 2
          cache_read: 22468
          cache_write: 5050
          cost: 0.0096
---
# T-4033 Fix what stalls testMCPOverHTTP's dial, with a test that reproduces the cause

## Work

It waits for T-4030: it builds the fix T-4030 proposed in the narrative's `## Decisions`, and, when that fix changes what `flai mcp http` does or adds a retry, the answer on the thread T-4030 opened.

- Make the fix in the file the cause lies in: `flai/cmd/mcp_http.go` when flai's server stalls the connection, or `flai/cmd/mcp_http_test.go` when the test's client or the host does. Where the fix is the test's, apply it to every client in `flai/cmd/mcp_http_test.go` that dials the server the same way (`testMCPOverHTTP`'s two `Connect` calls and its `http.Get`), not to the one line alone, as S-0932's `loopbackTransport` did for its own test.
- Add a test that reproduces the cause, from T-4030's reproduction where it wrote one: it drives the condition T-4030 found and fails on the code before the fix. When the stall is too rare to drive, check the condition the fix sets instead, as S-0932 checked its connection's source. When no test fits, say why in the narrative's `## Decisions`.
- Run `testMCPOverHTTP` under the load that reproduced the stall in T-4030, for several times the runs it took there.

## Done when

- The reproducing test fails on the code before the fix and passes after it, or the narrative says why no test fits (criterion 1).
- `testMCPOverHTTP` runs under the load that reproduced the stall, several times the runs it took, with no dial timeout.
- `flai test` on the changed files passes.

## Notes
