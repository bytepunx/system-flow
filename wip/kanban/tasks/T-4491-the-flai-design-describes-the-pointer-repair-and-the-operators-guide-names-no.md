---
id: T-4491
type: task
nature: improvement
title: The flai design describes the pointer repair, and the operators guide names no git worktree repair
status: done
parent: S-1057
owner: alex
created: 2026-12-23T21:00:04Z
updated: 2026-12-26T00:01:24Z
transitions:
  - to: ready
    at: 2026-12-25T23:50:57Z
    by: agent-S-1057
  - to: in-progress
    at: 2026-12-25T23:51:00Z
    by: agent-S-1057
  - to: done
    at: 2026-12-26T00:01:24Z
    by: agent-S-1057
stream: S-1057
tags: [cli]
touches: [design/system/flai-cli.md, docs/operators/index.md, docs/users/flai.md]
after: [T-4489]
usage:
  source: log
  seconds: 624
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 122
      output: 5599
      cache_read: 1312087
      cache_write: 75319
      cost: 0.8826
---
# T-4491 The flai design describes the pointer repair, and the operators guide names no git worktree repair

## Work

- `design/system/flai-cli.md`, where the close-out section describes `gitPointers`: say that flai serve writes the pointers from the main checkout before the job, only while no container of the story runs, logs what it found, and still refuses a change during the job.
- `docs/operators/index.md`: drop any row or sentence that tells the operator to run `git worktree repair` for a close-out.
- `docs/users/flai.md`: the close-out table's row that says the close-out is refused, naming `git worktree repair`, says instead what flai serve does.

## Done when

- [ ] The three documents match T-4489's behaviour, and the markdown lint passes.

## Notes

Second layer, beside T-4490. The other `git worktree repair` mentions in `docs/users/flai.md` (a missing registration, relative worktree paths) are not row A30's and stay.
