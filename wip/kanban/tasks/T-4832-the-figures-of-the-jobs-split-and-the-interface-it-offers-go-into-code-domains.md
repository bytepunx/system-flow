---
id: T-4832
type: task
nature: improvement
title: The figures of the jobs split and the interface it offers go into code-domains.md
status: backlog
parent: S-1127
owner: agent
created: 2026-12-31T13:03:32Z
updated: 2026-12-31T14:54:56Z
transitions: []
stream: S-1127
tags: [cli]
touches: [design/system/code-domains.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/system/server-performance.md, design/system/strategic-agents.md, design/system/workflow-agents.md, docs/contributors/index.md]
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

Added by planner-S-1127 on 2026-12-31:

- **Say which selection a figure is for,** as T-4815's Notes do. The close-out tests the changed packages alone (ADR-0411), so there a change to the jobs alone no longer selects `serve`. Under S-1123, which adds what depends on a change, it selects `serve` again when there is time for it.
- **Give both sides of the gain:** what a story that changes the jobs alone saves, and what one that changes another part of `serve` saves. The second is the time of the jobs' tests, which nobody has measured since they grew. In eight whole runs of 15 and 16 November, 40 to 43 of these tests existed and took 1.5 s of the 61 to 66 s of `serve`'s. There are 229 now.
- **How often it helps.** 90 stories changed `serve` in December. 33 of them changed these files, and 12 changed nothing else in `serve`, 7 of those also `flai/cmd`.
- **Where moved files are named:** about 26 places in `flai-cli.md`, 22 in `flaiover-dashboard.md`, most of them rows of its inventory, 5 in `workflow-agents.md`, and one each in `server-performance.md`, `strategic-agents.md`, and `docs/contributors/index.md`.
- **ADRs, analysis reports, and issues keep the old names.** They are records of their time.
