---
id: T-4065
type: task
nature: improvement
title: List the open issues the analyzer's report names
status: done
parent: S-0959
owner: alex
created: 2026-12-14T06:00:14Z
updated: 2026-12-14T06:19:21Z
transitions:
  - to: ready
    at: 2026-12-14T06:19:06Z
    by: agent-S-0959
  - to: in-progress
    at: 2026-12-14T06:19:06Z
    by: agent-S-0959
  - to: done
    at: 2026-12-14T06:19:21Z
    by: agent-S-0959
stream: S-0959
tags: []
after: [T-4064]
usage:
  source: log
  seconds: 15
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 10
      output: 1179
      cache_read: 678857
      cache_write: 32208
      cost: 0.4171
---
# T-4065 List the open issues the analyzer's report names

## Work

Run `scripts/flai.sh issue list --report latest --json` from the project's main checkout, `/home/alex/git/bytepunx/system-flow`, not from this story's worktree.

## Done when

`scripts/flai.sh issue list --report latest --json` exits 0 in the main checkout.

## Notes

- Exit: 0, run in the main checkout at 2026-12-14T06:19Z.
- Report: `design/analysis/2026-12-14-all.md`. It names ten open issues.

| Issue | Class | Count | Cost | Story |
|-------|-------|-------|------|-------|
| I-0470 | defect | 2 | | from S-0944 |
| I-0471 | efficiency | 2 | 10m | from S-0949 |
| I-0472 | defect | 2 | 10m | from S-0956 |
| I-0473 | defect | 1 | 4h | none |
| I-0474 | efficiency | 1 | 1h45m | none |
| I-0475 | efficiency | 1 | 11h44m | none |
| I-0476 | defect | 1 | 1h | none |
| I-0477 | defect | 1 | | none |
| I-0478 | impression | 1 | | none |
| I-0479 | impression | 1 | | none |
