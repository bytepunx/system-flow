---
id: T-5051
type: task
nature: improvement
title: The operators guide no longer lists publishing a component as a shell step, and I-0521 is closed
status: backlog
parent: S-1168
owner: alex
created: 2027-01-02T12:04:38Z
updated: 2027-01-02T12:04:38Z
transitions: []
stream: S-1168
tags: [cli, dashboard]
touches: [docs/operators/index.md, docs/contributors/template.md, design/system/flaiover-dashboard.md, design/issues/I-0521-publishing-a-component-with-flai-template-push-has-no-host-api-method-so-the.md, design/issues/summary.md]
after: [T-5050]
---
# T-5051 The operators guide no longer lists publishing a component as a shell step, and I-0521 is closed

## Work

It waits for T-5050: the step leaves the list of shell steps only once the dashboard draws its button.

- **`docs/operators/index.md`.** Remove the row "Publish a component, with `flai template push --tag`" from § "What you still do in a shell". Say in § "The push host action" that the action also lets the dashboard publish a template component to its own remote, which a publish does by itself and the button does again when that part failed.
- **`design/system/flaiover-dashboard.md`.** Row B15 of the inventory names `publish.component` and this story in place of the gap, with the two functions' present lines.
- **`docs/contributors/template.md` § "Publishing".** The last paragraph says to run `flai template push ./template --tag` after a `flai push --pending` without `--publish`. Name the board's button there too.
- **The issue.** Close it with `flai issue close I-0521 --reason`, saying what fixed it. flai writes `design/issues/summary.md` again.

## Done when

- [ ] The guide's row is gone, and the two tests that hold the list and the code together pass: the tiers `operator-text` and `no-host-commands`.
- [ ] Row B15 and the two guides say what the dashboard does now.
- [ ] I-0521 is closed with a reason that names the method and the button, and `flai check --strict` passes.

## Notes
