---
id: T-4832
type: task
nature: improvement
title: The figures of the jobs split and the interface it offers go into code-domains.md
status: backlog
parent: S-1127
owner: agent
created: 2026-12-31T13:03:32Z
updated: 2026-12-31T13:04:19Z
transitions: []
stream: S-1127
tags: [cli]
touches: [design/system/code-domains.md, design/system/flai-cli.md]
after: [T-4831]
---
# T-4832 The figures of the jobs split and the interface it offers go into code-domains.md

## Work

Criterion 6, and the list criterion 2 asks for. Its place in the plan: last, since it measures what the move gave.

Run `scripts/test-cost.sh` as the baseline was run and write this split's row. List in the jobs' section what they offer the roles, the upgrade, and the restart. Update the package tree and each path in `flai-cli.md` that moved.

If the figure misses its target, open a thread on this story with the figure, the target, and a recommendation to keep or undo the split, and end as for any question.

## Done when

- The row has both figures, the target, and the command, and says whether the target was met.
- No design or docs line names a file that moved.
- `flai check --strict` and the markdown lint pass.

## Notes
