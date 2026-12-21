---
id: T-4352
type: task
nature: improvement
title: List the open issues the analyzer's report names
status: done
parent: S-1025
owner: alex
created: 2026-12-21T06:00:06Z
updated: 2026-12-21T07:57:41Z
transitions:
  - to: ready
    at: 2026-12-21T07:57:27Z
    by: agent-S-1025
  - to: in-progress
    at: 2026-12-21T07:57:27Z
    by: agent-S-1025
  - to: done
    at: 2026-12-21T07:57:41Z
    by: agent-S-1025
stream: S-1025
tags: []
after: [T-4351]
usage:
  source: log
  seconds: 14
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 5
      output: 605
      cache_read: 392543
      cache_write: 12183
      cost: 0.1881
---
# T-4352 List the open issues the analyzer's report names

## Work

Run `scripts/flai.sh issue list --report latest --json` from the project's main checkout, `/home/alex/git/bytepunx/system-flow`, not from this story's worktree.

## Done when

`scripts/flai.sh issue list --report latest --json` exits 0 in the main checkout.

## Notes

Exit: 0. It printed the report `design/analysis/2026-12-21-all.md` and eight open issues: I-0478, I-0479, I-0483, I-0506, I-0510, I-0512, I-0513, and I-0514. Their titles and classes are in S-1025's Notes.
