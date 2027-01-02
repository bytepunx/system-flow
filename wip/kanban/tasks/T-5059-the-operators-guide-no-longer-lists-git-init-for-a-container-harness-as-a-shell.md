---
id: T-5059
type: task
nature: improvement
title: The operators guide no longer lists git init for a container harness as a shell step, and I-0523 is closed
status: backlog
parent: S-1170
owner: alex
created: 2027-01-02T12:13:34Z
updated: 2027-01-02T12:13:34Z
transitions: []
stream: S-1170
tags: [cli, dashboard]
touches: [docs/operators/index.md, design/system/flaiover-dashboard.md, design/system/strategic-agents.md, design/issues/I-0523-a-container-harness-refused-for-a-checkout-with-no-git-asks-for-git-init-in-a.md, design/issues/I-0488-a-new-project-is-made-only-in-a-shell-with-flai-new.md, design/issues/summary.md]
after: [T-5057, T-5058]
---
# T-5059 The operators guide no longer lists git init for a container harness as a shell step, and I-0523 is closed

## Work

It waits for T-5057 and T-5058: the step leaves the list of shell steps only once the refusal carries its button and the page draws it. It changes `design/system/flaiover-dashboard.md` after T-5058 too.

- **`docs/operators/index.md`.**
  - Remove the row on making a checkout with no git a repository from "What you still do in a shell".
  - Name the two buttons in the table of "The buttons on flai serve's threads and refusals", in the table of "The thread on agents that cannot be started", and beside the `.git/config` row of "Strategic agents in a container". Say there that a repaired config has lost its remote, and where to add it again.
  - The first commit of a new repository is still made in a shell, after `flai new` as after the button. Add it to the row on making a new project, whose gap is I-0488.
- **`design/system/flaiover-dashboard.md`.** Row B80 of the inventory names `main.init` and this story in place of the gap, with the function's present line.
- **`design/system/strategic-agents.md`.** The row on the checkout's `.git/config` in "In a container" says what the refusal offers.
- **The issues.** Record the first commit as an instance of I-0488 with `flai issue bump`. Close I-0523 with `flai issue close I-0523 --reason`, saying what fixed it. flai writes `design/issues/summary.md` again.

## Done when

- [ ] The guide's row is gone, and the two tests that hold the list and the code together pass: the tiers `operator-text` and `no-host-commands`.
- [ ] Row B80, the guide's three tables, and the row in `strategic-agents.md` say what flai does now.
- [ ] I-0488 has the instance on the first commit, and the guide's row for it names that step.
- [ ] I-0523 is closed with a reason that names the method and the buttons, and `flai check --strict` passes.

## Notes
