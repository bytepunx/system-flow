---
id: T-3687
type: task
nature: improvement
title: List the open issues the analyzer's report names
status: done
parent: S-0864
owner: alex
created: 2026-11-30T06:00:36Z
updated: 2026-12-02T20:14:29Z
transitions:
  - to: ready
    at: 2026-12-02T20:14:05Z
    by: agent-S-0864
  - to: in-progress
    at: 2026-12-02T20:14:05Z
    by: agent-S-0864
  - to: done
    at: 2026-12-02T20:14:29Z
    by: agent-S-0864
stream: S-0864
tags: []
after: [T-3686]
usage:
  source: log
  seconds: 24
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 15
      output: 2112
      cache_read: 1339651
      cache_write: 50468
      cost: 0.714
---
# T-3687 List the open issues the analyzer's report names

## Work

Run `scripts/flai.sh issue list --report latest --json` from the project's main checkout, `/home/alex/git/bytepunx/system-flow`, not from this story's worktree.

## Done when

`scripts/flai.sh issue list --report latest --json` exits 0 in the main checkout.

## Notes

- 2026-12-02: ran it in the main checkout. Exit 0. Report: `design/analysis/2026-12-02-all.md`. The 7 open issues it names:

| Issue | Class | Count | Title |
|-------|-------|-------|-------|
| I-0390 | defect | 3 | Design sentences the code contradicts: ci.md's race detector on macOS, markdown.md's yaml in flaiover, metrics |
| I-0391 | impression | 2 | Narrative, index, and notice-log writes take no lock, and docedit's atomic write does not sync before its rename |
| I-0416 | impression | 2 | The HTTP MCP server takes an agent's identity from the X-Flai-Agent header or the client name |
| I-0440 | defect | 1 | The dashboard saves an agent harness flai cannot start, such as analysis.agent harness meclod |
| I-0441 | efficiency | 1 | flai serve confirms after confirm_after a recommendation whose action only the operator can take |
| I-0442 | impression | 1 | flai guard's reading of a shell line passes a refused command inside a double-quoted substitution |
| I-0443 | impression | 1 | flai guard checks no shell write of a strategic role's session |

- I-0440 and I-0441 had the same titles as I-0436 and I-0435, which this story recorded earlier on its branch. I closed those two as duplicates, so only the report's issues remain open.
