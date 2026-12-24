---
id: T-4506
type: task
nature: remediation
title: Reword the operators guide's five 'Gap until' rows into the planned-work form, and add the git remote steps to its I-0490 row
status: done
parent: S-1059
owner: alex
created: 2026-12-24T04:28:41Z
updated: 2026-12-24T06:17:50Z
transitions:
  - to: ready
    at: 2026-12-24T06:17:40Z
    by: agent-S-1059
  - to: in-progress
    at: 2026-12-24T06:17:40Z
    by: agent-S-1059
  - to: done
    at: 2026-12-24T06:17:50Z
    by: agent-S-1059
stream: S-1059
tags: [docs]
touches: [docs/operators/index.md]
usage:
  source: log
  seconds: 10
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2
      output: 404
      cache_read: 91074
      cache_write: 5664
      cost: 0.0716
---
# T-4506 Reword the operators guide's five 'Gap until' rows into the planned-work form, and add the git remote steps to its I-0490 row

## Work

In `docs/operators/index.md` § What you still do in a shell, rewrite the five rows S-1030 wrote, which read "Gap until S-nnnn adds a method and a button for it". Use the form of the rows above them: "Gap. S-nnnn adds a method and a button for it", in the present tense, naming the story as planned work.

- `flai stream open`: S-1043.
- `flai forge push`: S-1042.
- `flai serve agent usage --all --write`: S-1044.
- `flai design init`: S-1045.
- `git worktree repair`: S-1057, which has `flai serve` repair the pointers itself, in place of "a story E-0043 adds on TH-1582".

Keep each story's link as the row has it, and link S-1057's file the same way.

In the I-0490 row, add adding the remote with `git remote add origin` and deleting a story branch on the remote with `git push origin --delete`. Inventory rows A25, B6, and B87 in `design/system/flaiover-dashboard.md` give both to I-0490.

This task waits for no other: it is the story's first layer.

## Done when

- No line of `docs/operators/index.md` reads "until" followed by a story ID or "a story E-0043 adds".
- The five rows read "Gap. S-nnnn …" and name S-1043, S-1042, S-1044, S-1045, and S-1057.
- The I-0490 row names `git remote add origin` and `git push origin --delete`.
- `flai check --strict` and the markdown lint pass on the file.

## Notes
