---
id: T-4824
type: task
nature: improvement
title: The figures of the launcher split and the interface it offers go into code-domains.md
status: backlog
parent: S-1122
owner: agent
created: 2026-12-31T13:02:47Z
updated: 2026-12-31T13:55:11Z
transitions: []
stream: S-1122
tags: [cli]
touches: [design/system/code-domains.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/system/agent-adapters.md, design/system/agent-coordination.md, design/system/agent-prose.md, design/system/design-system-tool.md, design/system/kluster.md, design/system/server-performance.md, design/system/strategic-agents.md, design/system/workflow-agents.md]
after: [T-4823]
---
# T-4824 The figures of the launcher split and the interface it offers go into code-domains.md

## Work

Criterion 6, and the list criterion 2 asks for. Its place in the plan: last, since it measures what the move gave.

Run `scripts/test-cost.sh` as the baseline was run and write this split's row. List in the launcher's section what it offers the passes and the roles. Update the package tree and each path in `flai-cli.md` that moved.

If the figure misses its target, open a thread on this story with the figure, the target, and a recommendation to keep or undo the split, and end as for any question.

## Done when

- The row has both figures, the target, and the command, and says whether the target was met.
- No design or docs line names a file that moved.
- `flai check --strict` and the markdown lint pass.

## Notes

Added by planner-S-1122 on 2026-12-31:

- **Say which selection a figure is for,** as T-4815's Notes do. `serve` imports the launcher, so a change to it still selects `serve` wherever importers are tested. The close-out tests the changed packages alone (ADR-0411).
- **What to expect.** In the recorded runs of 15 and 16 November, the launcher's tests took about 22% of the time of `serve`'s, 13 to 15 s of 61 to 66 s. This split's own gain is therefore small. If it misses its target, weigh with it S-1126, S-1127, and S-1128, which cannot leave `serve` without it.
- **Where moved files are named.** About 29 places in `flai-cli.md` and 30 in `flaiover-dashboard.md`, most of them rows of its inventory, and one to nine in each other document in the touches. In row B126 there, the first `container.go` is that of `flai/internal/harness` and stays.
- **ADRs, analysis reports, and issues keep the old names.** They are records of their time.
