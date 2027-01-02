---
id: T-5049
type: task
nature: improvement
title: The publish preview names each released template version that its own remote lacks
status: backlog
parent: S-1168
owner: alex
created: 2027-01-02T12:04:19Z
updated: 2027-01-02T12:04:19Z
transitions: []
stream: S-1168
tags: [cli]
touches: [flai/internal/release/component_remote.go, flai/internal/release/component_remote_test.go, flai/internal/preview/push.go, flai/internal/hostapi/reads.go, flai/internal/hostapi/writes_host.go, flai/internal/hostapi/publish_component.go, flai/internal/hostapi/publish_component_test.go, design/system/flai-cli.md]
after: [T-5047]
---
# T-5049 The publish preview names each released template version that its own remote lacks

## Work

It waits for T-5047, whose action it serves and whose files it changes. It runs beside the task that gives a failed publish its button, which changes other files.

A failed publish says so once. Once the page is loaded again nothing shows that the template's remote is behind, because the project's own release went through, and the button would be gone with the message. So `publish.preview` says it for as long as it is true.

- In a new file, `flai/internal/release/component_remote.go`, work out the template components whose version their own remote lacks. For each sub-project of kind `template` whose `template.yaml` names a `publish.repo`, ask that remote for its tags with `template.ListRemote`, and compare them with the version in `template.yaml`.
- Leave out a component a pending release covers, since that publish sends it, and every component while the clone is behind its own remote, since its version may be old.
- Keep each remote's answer for `RemoteTTL`, and stop waiting after the time `CheckRemote` allows, since the board asks for the preview on every change. A remote that cannot be asked adds nothing to the list and does not fail the preview.
- Drop the kept answer once `publish.component` or `publish.run` ends, so that a version just published is not listed as missing.
- `preview.Publish` gives the list beside `plans`: each component's name, its version, its remote, and its `PublishComponent` action, which `publish.preview` serves with `host_action` and `enabled`, as it serves the action that takes the remote's commits.

Describe the list under `publish.preview` in `design/system/flai-cli.md`.

## Done when

- [ ] Tests cover a remote that lacks the version, which is listed with its served action, and one that has it, which is not.
- [ ] Tests cover what is left out: a component with a pending release, a template with no `publish.repo`, a clone behind its remote, a remote that cannot be reached, and one that does not answer in time. The preview answers in each case.
- [ ] A test shows that the list is empty at the first preview after `publish.component` published the version, with the answer from before still fresh.
- [ ] A project with no template component gets the answer it got before, and no remote is asked for it.
- [ ] `flai-cli.md` describes the list, and `flai test` on the changed paths passes.

## Notes
