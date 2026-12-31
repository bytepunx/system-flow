---
id: T-4768
type: task
nature: remediation
title: The design and the guides say how a close-out request is taken and refused, and I-0572 is closed
status: done
parent: S-1105
owner: alex
created: 2026-12-30T15:17:32Z
updated: 2026-12-31T18:32:20Z
transitions:
  - to: ready
    at: 2026-12-31T18:31:25Z
    by: system-flow
  - to: in-progress
    at: 2026-12-31T18:31:26Z
    by: system-flow
  - to: done
    at: 2026-12-31T18:32:20Z
    by: agent-S-1105
stream: S-1105
tags: [cli]
touches: [design/system/flai-cli.md, docs/users/flai.md, docs/operators/index.md, design/issues/I-0572-the-mcp-verify-tool-says-flai-serve-is-not-running-while-it-runs-and-the.md, design/issues/summary.md]
after: [T-4766, T-4767]
usage:
  source: log
  seconds: 54
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 341
      output: 11614
      cache_read: 1300564
      cache_write: 107097
      cost: 1.1785
---
# T-4768 The design and the guides say how a close-out request is taken and refused, and I-0572 is closed

## Work

Waits for T-4766 and T-4767, whose behavior the documents describe and whose tests the closing reason names.

1. In `design/system/flai-cli.md`, say in "The looks" that requests are taken in a loop of their own, and in "The request" what the asker is told when flai serve runs and when it does not.
2. In `docs/users/flai.md`, change the row of the MCP tool `verify` and the paragraph on a request not taken within ten seconds, in the section on the close-out job.
3. In `docs/operators/index.md`, change the paragraph on the close-out job, which says what happens without flai serve.
4. Read I-0572's instances again. Record one added since the plan with another cause in an issue of its own. Then close I-0572 with `flai issue close I-0572 --reason`, naming the loop, the new words, and the test that reproduces the cause.

The conventions need no change: they say what to do where no flai serve runs, which stays true.

## Done when

- Each of the three documents says both cases, and none says that a request not taken always means flai serve is not running.
- I-0572 is closed, with a reason that says what fixed it.
- `design/issues/summary.md` agrees with the issues, as `flai check --strict` finds.

## Notes
