---
id: T-4379
type: task
nature: research
title: Settle each inventory row's place with the operator, and write it in the design table and the operators guide's shell list
status: done
parent: S-1030
owner: alex
created: 2026-12-23T03:49:24Z
updated: 2026-12-23T20:54:42Z
transitions:
  - to: ready
    at: 2026-12-23T04:44:11Z
    by: agent-S-1030
  - to: in-progress
    at: 2026-12-23T04:44:13Z
    by: agent-S-1030
  - to: done
    at: 2026-12-23T20:54:42Z
    by: agent-S-1030
stream: S-1030
tags: [dashboard, docs]
touches: [design/system/flaiover-dashboard.md, design/system/flai-cli.md, docs/operators/index.md]
after: [T-4378]
usage:
  source: log
  seconds: 375
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 305
      output: 23251
      cache_read: 3179617
      cache_write: 152165
      cost: 2.1887
---
# T-4379 Settle each inventory row's place with the operator, and write it in the design table and the operators guide's shell list

## Work

Criteria 5 and 6. It waits for T-4378, since a row's place depends on the ADR's shape and its follow mechanism.

- Propose a place for each row of the table T-4377 wrote: an existing method, a new method, or the shell with a reason. Ask the operator on one thread on the story, with the recommended place first, row group by row group. Settle the rows E-0043 left open: `git worktree repair`, `flai mcp start`, `flai design init`, back-filling usage, and putting the main checkout right.
- Compare what was settled with E-0043's new-method drafts, one story per method. Name on the thread each draft to drop, and each new method that has no draft yet. Do not edit or cancel those drafts: the operator does, or asks the planner.
- Fill the place column of the table in `design/system/flaiover-dashboard.md`, naming the story that delivers each button.
- Update [What you still do in a shell](../../../docs/operators/index.md#what-you-still-do-in-a-shell): a row for each step kept in a shell with its reason, and on each gap row the E-0043 story that removes it.

## Done when

- Every row has a place the operator agreed to on the thread.
- The table and the operators guide say the same.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-E-0043.
