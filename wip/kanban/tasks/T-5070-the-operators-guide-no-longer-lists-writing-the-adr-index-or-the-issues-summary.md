---
id: T-5070
type: task
nature: improvement
title: The operators guide no longer lists writing the ADR index or the issues summary again as a shell step, and I-0533 is closed
status: backlog
parent: S-1173
owner: alex
created: 2027-01-02T12:34:30Z
updated: 2027-01-02T12:34:30Z
transitions: []
stream: S-1173
tags: [cli, dashboard]
touches: [docs/operators/index.md, design/system/flaiover-dashboard.md, design/issues/I-0533-the-adr-index-and-the-issues-summary-are-written-again-only-in-a-shell-with.md, design/issues/summary.md]
after: [T-5069]
---
# T-5070 The operators guide no longer lists writing the ADR index or the issues summary again as a shell step, and I-0533 is closed

## Work

It waits for T-5069: the step leaves the list of shell steps only once the page draws its button. It changes `design/system/flaiover-dashboard.md` after that task too.

- **`docs/operators/index.md`.** Remove the row on writing the ADR index or the issues summary again from "What you still do in a shell".
- **`design/system/flaiover-dashboard.md`.** Row B140 of the inventory names `main.generate`, its button on `/ops/checkout`, and this story in place of the gap. It says too that the findings of `flai check` keep their commands, since they answer someone who typed `flai check`, and that no dashboard save is refused for the index any more. Give the functions their present lines.
- **The issue.** Close I-0533 with `flai issue close I-0533 --reason`, saying what fixed it. flai writes `design/issues/summary.md` again.

## Done when

- [ ] The guide's row is gone, and the two tests that hold the list and the code together pass: the tiers `operator-text` and `no-host-commands`.
- [ ] Row B140 says what flai does now.
- [ ] I-0533 is closed with a reason that names the save, the method, and the button, and `flai check --strict` passes.

## Notes
