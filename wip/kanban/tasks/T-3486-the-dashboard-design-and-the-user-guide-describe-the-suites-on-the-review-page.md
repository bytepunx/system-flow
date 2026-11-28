---
id: T-3486
type: task
nature: feature
title: The dashboard design and the user guide describe the suites on the review page and the board, the job a state's runs started in the stream, and what board.get, verify.status, and resolve.status give
status: done
parent: S-0814
owner: alex
created: 2026-11-16T23:51:41Z
updated: 2026-11-28T01:50:37Z
transitions:
  - to: ready
    at: 2026-11-28T01:47:30Z
    by: agent-S-0814
  - to: in-progress
    at: 2026-11-28T01:47:31Z
    by: agent-S-0814
  - to: done
    at: 2026-11-28T01:50:37Z
    by: agent-S-0814
stream: S-0814
tags: [flaiover, docs]
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-3481, T-3483, T-3485]
usage:
  source: log
  seconds: 186
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 47
      output: 18087
      cache_read: 3232011
      cache_write: 121207
      cost: 1.6836
---
# T-3486 The dashboard design and the user guide describe the suites on the review page and the board, the job a state's runs started in the stream, and what board.get, verify.status, and resolve.status give

## Work

Criterion 4's design and docs. In `design/system/flaiover-dashboard.md`, update the `/review/:id` and `/board` rows under `## Views`, and the `GET /api/board`, `GET /api/items/:id/verify`, and the resolve route's entries under `## API (S-0011)`, with what this story's tasks built: the verification section grouped by suite with the suites the next transitions need, the stream following a job a state's `runs:` started with its skipped steps, the lane header saying what a state runs, and the fields `board.get`, `verify.status`, and `resolve.status` now give. In `docs/users/flaiover.md`, say what the operator sees on the review page and the board. Cite ADR-0312 §4.

Waits for T-3481, T-3483, and T-3485, so it describes what they built.

## Done when

- Both documents describe each of the four changes and name ADR-0312; their `updated` dates are bumped.
- The markdown lint and the `design-routes` tier pass on them, and `flai test` on the changed paths passes.

## Notes

- Drafted by planner-S-0814.
