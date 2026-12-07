---
id: T-3728
type: task
nature: improvement
title: List the open issues the analyzer's report names
status: done
parent: S-0877
owner: alex
created: 2026-12-07T06:00:55Z
updated: 2026-12-07T06:10:51Z
transitions:
  - to: ready
    at: 2026-12-07T06:10:43Z
    by: agent-S-0877
  - to: in-progress
    at: 2026-12-07T06:10:43Z
    by: agent-S-0877
  - to: done
    at: 2026-12-07T06:10:51Z
    by: agent-S-0877
stream: S-0877
tags: []
after: [T-3727]
usage:
  source: log
  seconds: 8
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 5
      output: 573
      cache_read: 342846
      cache_write: 14246
      cost: 0.194
---
# T-3728 List the open issues the analyzer's report names

## Work

Run `scripts/flai.sh issue list --report latest --json` from the project's main checkout, `/home/alex/git/bytepunx/system-flow`, not from this story's worktree.

## Done when

`scripts/flai.sh issue list --report latest --json` exits 0 in the main checkout.

## Notes

- Exit: 0, run at 2026-12-07T06:10Z in the main checkout.
- Report: `design/analysis/2026-12-07-all.md`. Open issues it names, none linked to a story:

| Issue | Class | Count | Cost | Title |
|-------|-------|-------|------|-------|
| I-0390 | defect | 4 | 15m | Design sentences the code contradicts |
| I-0441 | efficiency | 2 | 48h | flai serve confirms after confirm_after a recommendation whose action only the operator can take |
| I-0444 | efficiency | 1 | 13m | A close-out runs its slow tiers again whole each time main moves under it |
| I-0445 | efficiency | 1 | 1m | Each entry flai serve writes on the starved board's thread starts the orchestrator |
