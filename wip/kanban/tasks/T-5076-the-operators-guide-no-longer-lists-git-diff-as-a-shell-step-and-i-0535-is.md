---
id: T-5076
type: task
nature: improvement
title: The operators guide no longer lists git diff as a shell step, and I-0535 is closed
status: backlog
parent: S-1175
owner: alex
created: 2027-01-02T12:41:33Z
updated: 2027-01-02T12:41:33Z
transitions: []
stream: S-1175
tags: [dashboard]
touches: [docs/operators/index.md, design/system/flaiover-dashboard.md, design/issues/I-0535-the-dashboard-s-diff-view-cuts-patches-for-size-and-sends-the-operator-to-git.md, design/issues/summary.md]
after: [T-5074, T-5075]
---
# T-5076 The operators guide no longer lists git diff as a shell step, and I-0535 is closed

## Work

It waits for T-5074 and T-5075: the step leaves the list of shell steps only once the page takes it. It changes `design/system/flaiover-dashboard.md` after T-5075 too.

- **`docs/operators/index.md`.** Remove the row on reading the rest of a story's diff with `git diff` from "What you still do in a shell".
- **`design/system/flaiover-dashboard.md`.** Row C63 of the inventory names `stream.patch` as the method and this story in place of the gap, with the component's present line.
- **The issue.** Close I-0535 with `flai issue close I-0535 --reason`, saying what fixed it. flai writes `design/issues/summary.md` again.

## Done when

- [ ] The guide's row is gone, and the two tests that hold the list and the code together pass: the tiers `operator-text` and `no-host-commands`.
- [ ] Row C63 says what the page does now, and no guide still sends the operator to a shell for the rest of a story's diff.
- [ ] I-0535 is closed with a reason that names the method and the button, and `flai check --strict` passes.

## Notes
