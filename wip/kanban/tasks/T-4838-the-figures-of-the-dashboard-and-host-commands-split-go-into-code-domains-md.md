---
id: T-4838
type: task
nature: improvement
title: The figures of the dashboard and host commands' split go into code-domains.md
status: backlog
parent: S-1124
owner: agent
created: 2026-12-31T13:03:47Z
updated: 2026-12-31T13:04:24Z
transitions: []
stream: S-1124
tags: [cli]
touches: [design/system/code-domains.md, design/system/flai-cli.md]
after: [T-4837]
---
# T-4838 The figures of the dashboard and host commands' split go into code-domains.md

## Work

Criterion 7. Its place in the plan: last, since it measures what the two moves gave.

Run `scripts/test-cost.sh` as the baseline was run and write this split's row. Say in the section on entry points whether the next parts of `cmd` are still worth moving. Update the package tree in `flai-cli.md`.

If the figure misses its target, open a thread on this story with the figure, the target, and a recommendation to keep or undo the split, and end as for any question.

## Done when

- The row has the time of `cmd`'s short tests before and after, the target, and the command, and says whether the target was met.
- `flai check --strict` and the markdown lint pass.

## Notes
