---
id: T-4967
type: task
nature: improvement
title: The figures of the publishing split go into code-domains.md
status: backlog
parent: S-1241
owner: agent
created: 2027-01-02T09:28:07Z
updated: 2027-01-02T10:18:34Z
transitions: []
stream: S-1241
tags: [cli]
touches: [design/system/code-domains.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/system/workflow.md, design/system/devex.md, design/conventions/tooling.md]
after: [T-4966]
---
# T-4967 The figures of the publishing split go into code-domains.md

## Work

Criterion 7. Its place in the plan: last, since it measures what the two moves gave.

Run `scripts/test-cost.sh` as the baseline was run and write this split's row. Measure the time before on the commit this story starts from, on the same host and in the same session as the time after. Update the package tree in `flai-cli.md`.

If the figure misses its target, open a thread on this story with the figure, the target, and a recommendation to keep or undo the split, and end as for any question.

## Done when

- The row has the time of `cmd`'s short tests before and after, the new package's time, the target, and the command, and says whether the target was met.
- No design or docs line names a function in a file it has left.
- `flai check --strict` and the markdown lint pass.

## Notes

- **The target is the one S-1240 wrote,** about 17 s. The 23 s of 2026-12-31 counted a test that waited 10 s for a lock.
- **Where moved functions are named.** Rows B13 to B15 and B163 of `flaiover-dashboard.md` name `release.go`, `push.go`, and `release_publish_suites.go` with a function.
- **ADRs, analysis reports, and issues keep the old names.** They are records of their time.
- **Three documents list the folders the `operator-text` tier reads:** `devex.md`, `workflow.md`, and `flaiover-dashboard.md`. T-4965 adds `flai/internal/releaserun`, so add it where T-4820 of S-1121 added that story's folders.

Added on 2027-01-02 by planner-S-1241, which searched the documents at the commit of flai 1.144.3:

- **A fourth document lists those folders:** `design/conventions/tooling.md`, in its project additions, where a story may edit.
- **A fifth is `design/workflows/board.md`. Leave it as it is.** It is the workflow file, and flai lets the operator alone accept a story whose branch changes it, whatever the change. The plan's thread on this story proposes how its table can stop naming folders.
- **Two rows of `flai-cli.md` name functions that move, without a file:** those of `flai push --pending` and `flai release --pending`. They stay true while the functions keep their names.
