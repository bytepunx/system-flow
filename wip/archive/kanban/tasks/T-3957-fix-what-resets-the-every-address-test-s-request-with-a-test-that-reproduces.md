---
id: T-3957
type: task
nature: remediation
title: Fix what resets the every-address test's request, with a test that reproduces the cause
status: done
parent: S-0932
owner: alex
created: 2026-12-11T04:55:13Z
updated: 2026-12-11T05:59:00Z
transitions:
  - to: ready
    at: 2026-12-11T05:25:20Z
    by: agent-S-0932
  - to: in-progress
    at: 2026-12-11T05:25:20Z
    by: agent-S-0932
  - to: done
    at: 2026-12-11T05:59:00Z
    by: agent-S-0932
stream: S-0932
tags: [flai, test]
touches: [flai/cmd/mcp_http_test.go]
after: [T-3956]
usage:
  source: log
  seconds: 2020
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 15
      output: 4584
      cache_read: 2091144
      cache_write: 42826
      cost: 0.8526
---
# T-3957 Fix what resets the every-address test's request, with a test that reproduces the cause

## Work

It waits for T-3956: it builds the fix T-3956 proposed in the narrative's `## Decisions`, and, when that fix changes what `flai mcp http` does, the answer on the thread T-3956 opened.

- Make the fix in the file the cause lies in: `flai/cmd/mcp_http.go` when flai's server sent the reset, or `flai/cmd/mcp_http_test.go` and `flai/cmd/serve_mcp_test.go` when another test's socket on `127.0.0.2` did. Do not hide the reset with a retry unless T-3956 found it is the operating system's and not flai's or a test's.
- Add a test that reproduces the cause, from T-3956's reproduction where it wrote one: it drives the condition T-3956 found and fails on the code before the fix. When no test fits, say why in the narrative's `## Decisions`.
- Run `TestMCPOverHTTPListensOnEveryAddress` under the load that reproduced the reset in T-3956, for several times the runs it took there.

## Done when

- The reproducing test fails on the code before the fix and passes after it, or the narrative says why no test fits (criterion 1).
- `TestMCPOverHTTPListensOnEveryAddress` runs under the load that reproduced the reset, several times the runs it took, with no reset.
- `flai test` on the changed files passes.

## Notes
