---
id: T-4838
type: task
nature: improvement
title: The figures of the dashboard and host commands' split go into code-domains.md
status: backlog
parent: S-1124
owner: agent
created: 2026-12-31T13:03:47Z
updated: 2026-12-31T14:16:29Z
transitions: []
stream: S-1124
tags: [cli]
touches: [design/system/code-domains.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/system/release-signing.md]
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

Added by planner-S-1124 on 2026-12-31:

- **Expect a small figure.** In eight whole test runs of 15 and 16 November, the tests of these commands that run under `-short` took about 9 s of the 121 s that `cmd`'s tests took, summed test by test. The whole package took between 145 and 178 s in those runs, so one run before and one after cannot show the saving. Compare the sums test by test as well.
- **Measure the time before on the commit the story starts from**, on the same host and in the same session as the time after.
- **Two more documents name files that move.** `flaiover-dashboard.md` lists `dashboard*.go`, `host*.go`, and `mcp_http.go` among the commands run only in a shell. `release-signing.md` names `flai/cmd/dashboard.go` for the build and `flai/cmd/host.go` for the upgrade.
