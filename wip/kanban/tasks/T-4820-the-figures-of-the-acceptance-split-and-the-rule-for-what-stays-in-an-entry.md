---
id: T-4820
type: task
nature: improvement
title: The figures of the acceptance split and the rule for what stays in an entry point go into code-domains.md
status: backlog
parent: S-1121
owner: agent
created: 2026-12-31T13:02:05Z
updated: 2027-01-02T09:29:41Z
transitions: []
stream: S-1121
tags: [cli]
touches: [design/system/code-domains.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md]
after: [T-4819]
---
# T-4820 The figures of the acceptance split and the rule for what stays in an entry point go into code-domains.md

## Work

Criterion 7. Its place in the plan: last, since it measures what the two moves gave.

Run `scripts/test-cost.sh` as the baseline was run and write this split's row. Write, in a section of its own, what an entry point keeps: which logic and which tests, with the acceptance as the example. Say from the figures whether the next parts of `cmd` are worth moving, and in which order. Update the package tree in `flai-cli.md`.

If the figure misses its target, open a thread on this story with the figure, the target, and a recommendation to keep or undo the split, and end as for any question.

## Done when

- The row has the time of `cmd`'s short tests before and after, the new package's time, the target, and the command.
- The section names the next parts in order, or says that none pays.
- `flai check --strict` and the markdown lint pass.

## Notes

Added by planner-S-1121 on 2026-12-31:

- **A figure to compare with.** In eight whole test runs of 15 and 16 November, from `.flai-cache/merge-queue/batches`, the acceptance's tests took 40 to 45% of the time of `cmd`'s tests, summed test by test. They were 138 to 142 of about 840 tests. Those runs were not `-short`, so take the share again.
- **Measure the time before on the commit the story starts from**, on the same host and in the same session as the time after. Other stories add tests to `cmd` in between, and the host's load changes the time.
- **`flaiover-dashboard.md` names the moved files.** 17 rows of its section on actions a message carries give `flai/cmd/accept*.go` with a line and a function. Give each function that moved its new place.
- **`flai-cli.md` names more than its package tree does.** About a dozen places name `cmd/accept.go`, a neighbour of it, or `cmd/branch.go` with a function.

Added by planner-E-0048 on 2027-01-02:

- **The target:** the short tests of `cmd` take at least 41 s less, four fifths of the 51 s the acceptance's tests took on 2026-12-31. They took 142 s together.
- **The next part of `cmd` is planned.** S-1241 moves publishing a release after this story, and reads the section on what an entry point keeps. The dashboard, host, and MCP over HTTP commands were dropped on TH-1826, since about 6 s could leave. Say of each other part whether this split's figure changes that.
