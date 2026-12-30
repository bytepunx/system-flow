---
id: T-4552
type: task
nature: improvement
title: List the open issues the analyzer's report names
status: done
parent: S-1068
owner: alex
created: 2026-12-28T06:00:10Z
updated: 2026-12-30T05:58:06Z
transitions:
  - to: ready
    at: 2026-12-30T05:57:51Z
    by: agent-S-1068
  - to: in-progress
    at: 2026-12-30T05:57:52Z
    by: agent-S-1068
  - to: done
    at: 2026-12-30T05:58:06Z
    by: agent-S-1068
stream: S-1068
tags: []
after: [T-4551]
usage:
  source: log
  seconds: 14
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 5
      output: 1117
      cache_read: 485808
      cache_write: 19017
      cost: 0.2717
---
# T-4552 List the open issues the analyzer's report names

## Work

Run `scripts/flai.sh issue list --report latest --json` from the project's main checkout, `/home/alex/git/bytepunx/system-flow`, not from this story's worktree.

## Done when

`scripts/flai.sh issue list --report latest --json` exits 0 in the main checkout.

## Notes

Exit: 0, in the main checkout. It named the report `design/analysis/2026-12-30-all.md` and listed no issue, because the analyzer filed its issues under S-1068 and flai wrote them in S-1068's worktree.

The same command in the worktree, with `--report design/analysis/2026-12-30-all.md`, exited 0 and listed the nine open issues the report names. They are in S-1068's Notes.
