---
id: T-4841
type: task
nature: improvement
title: The figures of the thinner MCP server go into code-domains.md
status: backlog
parent: S-1125
owner: agent
created: 2026-12-31T13:03:59Z
updated: 2026-12-31T13:04:26Z
transitions: []
stream: S-1125
tags: [cli]
touches: [design/system/code-domains.md, design/system/flai-cli.md]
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
