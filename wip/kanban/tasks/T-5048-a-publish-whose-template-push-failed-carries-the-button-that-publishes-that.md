---
id: T-5048
type: task
nature: improvement
title: A publish whose template push failed carries the button that publishes that component
status: backlog
parent: S-1168
owner: alex
created: 2027-01-02T12:04:11Z
updated: 2027-01-02T12:04:11Z
transitions: []
stream: S-1168
tags: [cli]
touches: [flai/cmd/release.go, flai/cmd/release_pending_test.go, flai/cmd/push.go, flai/cmd/push_test.go, docs/users/flai.md]
after: [T-5047]
---
# T-5048 A publish whose template push failed carries the button that publishes that component

## Work

It waits for T-5047, whose `actions.PublishComponent` it uses. It runs beside T-5049, which changes other files.

`publishPending` in `flai/cmd/release.go` and `newPushCmd` in `flai/cmd/push.go` push the project, then each template component to its own remote. When a template's push fails, both end with "Run flai template push <path> --tag when it is put right" and nothing else (row B15 of the inventory in `design/system/flaiover-dashboard.md`).

- Give both errors, with `withActions`, a `PublishComponent` for the component that failed and for each template component after it, which the loop never reached.
- Word the message for the operator and for an agent asked to publish: what was published and pushed, what failed and git's reason, then the button by its label, and the command as the way in a shell.
- A template whose `template.yaml` names no `publish.repo` gets no button, since pressing it would fail the same way. The message says to set `publish.repo` there.

`publish.run` passes a failed command's actions into its refusal already, so the host API needs no change for this.

Say in `docs/users/flai.md` § on publishing what happens when a template's own push fails, beside the paragraph on a push that fails.

## Done when

- [ ] A test of `flai release --pending` with a template whose remote refuses the push shows that the project is published and pushed, that the command exits non-zero, and that its fatal event carries the component's action.
- [ ] The same is tested for `flai push --pending --publish`.
- [ ] Tests cover two templates of which the first fails, where both get a button, and one with no `publish.repo`, which gets none and is told what to set.
- [ ] A publish that succeeds says what it said before.
- [ ] `docs/users/flai.md` says it, and `flai test` on the changed paths passes, the `operator-text` tier among them.

## Notes
