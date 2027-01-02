---
id: T-4820
type: task
nature: improvement
title: The figures of the acceptance split and the rule for what stays in an entry point go into code-domains.md
status: backlog
parent: S-1121
owner: agent
created: 2026-12-31T13:02:05Z
updated: 2027-01-02T10:14:53Z
transitions: []
stream: S-1121
tags: [cli]
touches: [design/system/code-domains.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/system/workflow.md, design/system/devex.md, design/conventions/tooling.md, design/system/strategic-agents.md, design/system/workflow-agents.md, design/system/server-performance.md]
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
- **Three documents list the folders the `operator-text` tier reads.** T-4818 adds `flai/internal/sendback` and `flai/internal/accept`, so add them in `devex.md`, in two sentences of `workflow.md`, and under The guard in `flaiover-dashboard.md`. The last two count the folders as three.

Added on 2027-01-02 by planner-S-1121, which searched the documents again:

- **A fourth document lists the folders of the `operator-text` tier:** `design/conventions/tooling.md`, in its project additions, where a story may edit.
- **Three more documents name a function or file that moves.** `strategic-agents.md` names `mcpserver.EnqueueByOrchestrator`, `workflow-agents.md` names `resolvejob.go`, and `server-performance.md` names `flai/cmd/accept_markdown.go`. Check each, and correct those that are no longer true.
- **Leave `docs/users/flai.md` as it is.** It names `flai/cmd/accept.go` as an example of a path, and that file stays.
- **The time before will not be 142 s.** S-1240, in progress, makes one slow test of `cmd` quick, which takes about 10 s off. The target of 41 s less is not affected, since that test is not one of the acceptance's.
