---
id: T-4616
type: task
nature: remediation
title: An end-to-end test shows a documentation page draws its mermaid diagrams in Chromium
status: done
parent: S-1077
owner: alex
created: 2026-12-29T00:48:48Z
updated: 2026-12-29T02:56:40Z
transitions:
  - to: ready
    at: 2026-12-29T02:46:30Z
    by: agent-S-1077
  - to: in-progress
    at: 2026-12-29T02:46:36Z
    by: agent-S-1077
  - to: done
    at: 2026-12-29T02:56:40Z
    by: agent-S-1077
stream: S-1077
tags: [dashboard]
touches: [flaiover/e2e/diagrams.e2e.ts]
usage:
  source: log
  seconds: 604
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 25
      output: 4921
      cache_read: 2103035
      cache_write: 76638
      cost: 1.0708
---
# T-4616 An end-to-end test shows a documentation page draws its mermaid diagrams in Chromium

## Work

Write `flaiover/e2e/diagrams.e2e.ts`, before any version moves, so that it first passes on the versions main has now (mermaid 12.4.1, es-toolkit 1.52.0). No test draws a diagram today: `flaiover/src/lib/markdown.test.ts` checks only that a fence becomes `<pre class="mermaid">`.

- Sign in as `flaiover/e2e/layout.e2e.ts` does, and answer the page's own `/api/` requests in the browser as `flaiover/e2e/klusters.e2e.ts` does. `/api/docs/file` returns one markdown document with a flowchart, a sequence, a state, a gantt, and an ER diagram.
- Open the document under `/docs/` and check that each `pre.mermaid` holds an `svg` with a label from its own source.
- Cover the failure path: the test fails when a diagram is left as text, and when mermaid draws its own error diagram in place of the one asked for.

Run it with `scripts/flaiover-e2e.sh diagrams.e2e.ts`. It waits for no task.

## Done when

- The test passes in Chromium with main's lockfile unchanged.
- It fails when one diagram's source is broken on purpose. Undo that change after.
- `flai test flaiover/e2e/diagrams.e2e.ts` passes, which lints and formats it.
- When Chromium cannot run where the agent works, the Notes below say so, with the error.

## Notes

Written by the planner. It covers the last part of the story's criterion 3.
