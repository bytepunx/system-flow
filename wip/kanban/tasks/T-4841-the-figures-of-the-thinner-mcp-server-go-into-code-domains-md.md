---
id: T-4841
type: task
nature: improvement
title: The figures of the thinner MCP server go into code-domains.md
status: backlog
parent: S-1125
owner: agent
created: 2026-12-31T13:03:59Z
updated: 2026-12-31T14:32:36Z
transitions: []
stream: S-1125
tags: [cli]
touches: [design/system/code-domains.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md]
after: [T-4840]
---
# T-4841 The figures of the thinner MCP server go into code-domains.md

## Work

Criterion 6. Its place in the plan: last, since it measures what the moves gave.

Run `scripts/test-cost.sh` as the baseline was run and write this split's row. Update what `flai-cli.md` says of the packages that gained logic.

If the figure misses its target, open a thread on this story with the figure, the target, and a recommendation to keep or undo the change, and end as for any question.

## Done when

- The row has the time of `mcpserver`'s short tests before and after, the target, and the command, and says whether the target was met.
- `flai check --strict` and the markdown lint pass.

## Notes

- Added by planner-S-1125 on 2026-12-31: `flaiover-dashboard.md` lists functions of `mcpserver` by file and line, such as `issues.go`, `queue.go`, and `server.go`. Correct the rows whose code moved.
- Say in the row how much of the change came from T-4851 and how much from T-4840, so that S-1129 can tell whether moving tests pays.
