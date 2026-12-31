---
id: T-4835
type: task
nature: improvement
title: The figures of the roles split and the shape of what is left of serve go into code-domains.md
status: backlog
parent: S-1128
owner: agent
created: 2026-12-31T13:03:43Z
updated: 2026-12-31T13:04:21Z
transitions: []
stream: S-1128
tags: [cli]
touches: [design/system/code-domains.md, design/system/flai-cli.md, design/system/strategic-agents.md]
after: [T-4834]
---
# T-4835 The figures of the roles split and the shape of what is left of serve go into code-domains.md

## Work

Criterion 6, and the list criterion 2 asks for. Its place in the plan: last, since it measures what the moves gave.

Run `scripts/test-cost.sh` as the baseline was run and write this split's row, with the time of what is left of `serve`. Write the list of what stays in `serve` and why. Update the package tree and each path that moved in `flai-cli.md` and `strategic-agents.md`.

If the figure misses its target, open a thread on this story with the figure, the target, and a recommendation to keep or undo the split, and end as for any question.

## Done when

- The row has both figures, the target, and the command, and says whether the target was met.
- No design or docs line names a file that moved.
- `flai check --strict` and the markdown lint pass.

## Notes
