---
id: T-5047
type: task
nature: improvement
title: publish.component publishes one template component to its own remote under the push host action, and an action carries it
status: backlog
parent: S-1168
owner: alex
created: 2027-01-02T12:04:00Z
updated: 2027-01-02T12:04:00Z
transitions: []
stream: S-1168
tags: [cli, dashboard]
touches: [flai/internal/hostapi/publish_component.go, flai/internal/hostapi/publish_component_test.go, flai/internal/hostapi/writes_actions.go, flai/internal/hostapi/writes_test.go, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/actions/action.go, flai/internal/actions/action_test.go, flaiover/src/lib/server/agent.ts, design/system/flai-cli.md]
after: [T-5046]
---
# T-5047 publish.component publishes one template component to its own remote under the push host action, and an action carries it

## Work

It waits for T-5046: a button pressed twice relies on the second push answering that there is nothing to push, and both change `design/system/flai-cli.md`.

**The method.** Add the host API write `publish.component`, in a file of its own, `flai/internal/hostapi/publish_component.go`, that registers its table with `registerWrites`. It takes `{component}`, the name of a sub-project of kind `template` in the project's manifest, and runs `flai template push <its path> --tag --json` in the project. It needs the `push` host action, as `publish.run` does, since it sends a release out with the operator's credentials. It takes no remote, no branch, and no force, so that the dashboard sends a template only to the home its own `template.yaml` names. The journal says the remote, the tag, and the commit, or that there was nothing to push.

It refuses, pushing nothing, with words for the operator:

- a name that is no sub-project, or one of another kind;
- a component with uncommitted changes in its folder, since the tag would carry what no commit has;
- a component a pending release covers, carrying **Publish** (`actions.Publish`), since its folder then holds changes of the next version.

**The action.** Add the constructor `PublishComponent` to `flai/internal/actions/action.go`, with its `example` beside it: method `publish.component`, a label that names the component and its version, such as "Publish template 1.2.0", followed through `run.status`, with a question first, since it pushes to a remote.

List the method in the tests that hold every write (`contract_test.go`, `guardreads_test.go`, `writes_test.go`), in the comment on `ActionPush`, in the dashboard's table of methods (`flaiover/src/lib/server/agent.ts`), with the flai release that first has it, and as an item of its own in the host API's list in `design/system/flai-cli.md`.

## Done when

- [ ] Tests run the method on a project whose template has a bare repository as its remote: the version and its tag arrive, and a second call answers that there is nothing to push.
- [ ] Tests cover each refusal, and that it pushed nothing: `push` off, which carries its Turn on; an unknown name; a sub-project of another kind; uncommitted changes in the folder; a pending release that covers it; a remote that cannot be reached; and a tag already there with other contents.
- [ ] The same `request_id` sent twice pushes once, and `run.status` gives the outcome.
- [ ] The action decodes as the method takes it, in the test that checks every constructor.
- [ ] `flai-cli.md` describes the method, and `flai test` on the changed paths passes.

## Notes
