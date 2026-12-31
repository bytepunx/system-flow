---
id: T-4829
type: task
nature: improvement
title: The figures of the kluster split and the interface it offers go into code-domains.md
status: backlog
parent: S-1126
owner: agent
created: 2026-12-31T13:03:28Z
updated: 2026-12-31T14:44:18Z
transitions: []
stream: S-1126
tags: [cli]
touches: [design/system/code-domains.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/system/kluster.md, design/system/project-manifest.md]
after: [T-4828]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 6
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 2
          output: 16
          cache_read: 86216
          cache_write: 24814
          cost: 0.1425
---
# T-4829 The figures of the kluster split and the interface it offers go into code-domains.md

## Work

Criterion 6, and the list criterion 2 asks for. Its place in the plan: after the move, since it measures what the move gave.

Run `scripts/test-cost.sh` as the baseline was run and write this split's row. List in the kluster pass's section what it offers the jobs. Update the package tree and each path in `flai-cli.md` that moved.

If the figure misses its target, open a thread on this story with the figure, the target, and a recommendation to keep or undo the split, and end as for any question.

## Done when

- The row has both figures, the target, and the command, and says whether the target was met.
- No design or docs line names a file that moved.
- `flai check --strict` and the markdown lint pass.

## Notes

Added by planner-S-1126 on 2026-12-31:

- **Say which selection a figure is for,** as T-4815's Notes do. The close-out tests the changed packages alone (ADR-0411), so there a change to the pass alone no longer selects `serve`. Under S-1123, which adds what depends on a change, it selects `serve` again when there is time for it.
- **What to expect.** In eight whole runs of 15 and 16 November, the tests of these files took 2.6 to 3.2 s of the 61 to 66 s of `serve`'s. A story that changes the pass alone saves nearly all of `serve`'s time. One that changes another part of `serve` saves about 3 s.
- **How often it helps.** 90 stories changed `serve` in December. 22 of them changed these files, and 10 changed nothing else in `serve`, 6 of those also `flai/cmd`. 8 of the 10 landed in the week of 7 December, and one since 21 December.
- **Where moved files are named:** about 7 places in `flai-cli.md`, 20 in `flaiover-dashboard.md`, most of them rows of its inventory, and 5 in `kluster.md`. `kluster.go` is also the name of a file in `flai/cmd`, `flai/internal/hostapi`, `kluster`, `verify`, and `mcpserver`, which stay.
- **Names in words:** `flai-cli.md`, `project-manifest.md`, and `kluster.md` name `serve.ResolveProjectChecks`, `serve.ChecksOf`, `serve.ChecksConfig`, and `serve.ChecksRun`.
- **ADRs, analysis reports, and issues keep the old names.** They are records of their time.
