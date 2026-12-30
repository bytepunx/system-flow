---
id: T-4695
type: task
nature: improvement
title: splitIds finds whether an ID sits in a path in time linear in the text's length
status: done
parent: S-1049
owner: alex
created: 2026-12-30T07:57:51Z
updated: 2026-12-30T08:03:04Z
transitions:
  - to: ready
    at: 2026-12-30T07:58:25Z
    by: agent-S-1049
  - to: in-progress
    at: 2026-12-30T07:58:26Z
    by: agent-S-1049
  - to: done
    at: 2026-12-30T08:03:04Z
    by: agent-S-1049
stream: S-1049
tags: [dashboard]
touches: [flaiover/src/lib/idlinks.ts, flaiover/src/lib/idlinks.test.ts]
usage:
  source: log
  seconds: 278
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 95
      output: 2585
      cache_read: 1846830
      cache_write: 23394
      cost: 0.5954
    - model: claude-sonnet-5-6
      input: 40
      output: 17390
      cache_read: 893190
      cache_write: 198154
      cost: 0.7587
---
# T-4695 splitIds finds whether an ID sits in a path in time linear in the text's length

## Work

Taken into the story on TH-1756, as the orchestrator recommended: `LogText` is the first renderer to run `splitIds` on page text, and agent stream lines and errors can be long. It waits for nothing; T-4460 waits for it, since `LogText` calls `splitIds`.

- `inPath` in `flaiover/src/lib/idlinks.ts` walks outward from the ID to the nearest whitespace on each side, in place of slicing and searching all the text before the ID. What is linked stays the same.
- One test in `idlinks.test.ts` with a long text holding many IDs, which finishes within a bound a quadratic scan misses.

## Done when

- S-1048's tests in `idlinks.test.ts` pass unchanged, and the new test passes.
- `flai test` on the changed paths passes.

## Notes

The orchestrator's figures on TH-1756, from S-1048's verifier: 3.7 s for 148 KB holding 4,000 IDs.
