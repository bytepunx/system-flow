---
id: T-4295
type: task
nature: feature
title: This repository's board gains the validating lane, running integration and smoke for the stories whose paths select them
status: done
parent: S-1013
owner: alex
created: 2026-12-18T00:38:30Z
updated: 2026-12-19T02:45:27Z
transitions:
  - to: ready
    at: 2026-12-19T01:39:17Z
    by: agent-S-1013
  - to: in-progress
    at: 2026-12-19T01:39:17Z
    by: agent-S-1013
  - to: done
    at: 2026-12-19T02:45:27Z
    by: agent-S-1013
stream: S-1013
tags: [template]
touches: [design/workflows/board.md, design/workflows/README.md]
usage:
  source: log
  seconds: 3970
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 263
      output: 13525
      cache_read: 2354772
      cache_write: 100339
      cost: 1.31
---
# T-4295 This repository's board gains the validating lane, running integration and smoke for the stories whose paths select them

## Work

- In `design/workflows/board.md`, add `validating` as the template's file has it (S-1008's ADR): `waiting` kind, `limit: true`, after `review`. Add the move into it, the `accept` transition leaving from it, and its `send-back` transition. Keep this repository's `when` keys.
- Give `validating` the `runs` that run `integration` and `smoke` only for stories whose paths select them. Use the same patterns as the `when` on today's acceptance `verify`: `flai/**` and `template/**`. If `runs` takes no `when`, do what the ADR says, and record it in the narrative's `## Decisions`.
- Line 8 of `design/workflows/README.md` says this repository's file is the template's byte for byte. It has not been since the `when` keys. Say how the two differ.
- Run `flai check --strict` and `flai board` in the worktree. The worktree reads the story branch's board (ADR-0307 §1), so check that `validating` is laid out after `review`.
- Before the story goes to review, run `flai stats --json` on main and read its `rework` section (S-1009). Record in the story's Notes, with `flai edit`, how many whole weeks before the lane it holds, and their figures. There must be at least two.
- The story branch cannot set this repository's limit, because `wip/` is main's. `flai board limit validating 1` refuses until main's file has the state. Say in the narrative and on the story's review that the operator runs it right after accepting. Until then, a waiting state with no limit falls back to the default S-1012 found.

This task waits for no other task. It waits for the story's `after`: S-1008's ADR and S-1012's lane, and S-1009's `rework` section.

## Done when

- `flai check --strict` passes in the story's worktree with the lane.
- `flai board --json` in the worktree lays `validating` out after `review`, with `runs` naming `integration` and `smoke`.
- The story's Notes record at least two whole weeks of S-1009's `rework` figures from before the lane.

## Notes
