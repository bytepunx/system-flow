---
id: T-5081
type: task
nature: improvement
title: flai keeps every project the operator removed on its removed list, and lists it as not served wherever its folder is
status: backlog
parent: S-1177
owner: alex
created: 2027-01-02T12:48:42Z
updated: 2027-01-02T12:48:42Z
transitions: []
stream: S-1177
tags: [cli]
touches: [flai/internal/serve/removed.go, flai/internal/serve/below.go, flai/internal/serve/below_test.go, flai/internal/serve/candidates.go, flai/internal/serve/serve.go, flai/cmd/serve.go, flai/cmd/serve_status_below.go, flai/cmd/serve_status_below_test.go, flai/cmd/serve_project.go, flai/cmd/serve_project_test.go, flai/cmd/serve_view.go, design/system/flai-cli.md, docs/users/flai.md, docs/users/flai-reference.md]
---
# T-5081 flai keeps every project the operator removed on its removed list, and lists it as not served wherever its folder is

## Work

It waits for no task.

`flai serve project remove` puts a project on the list of removed projects, `removed.json`, only when it is below a folder `flai serve` serves from. Any other project is taken off the registry and recorded nowhere, so the settings page has nothing to draw a **Serve** button on.

- **The list.** `serveProjectRemove` in `flai/cmd/serve_project.go` puts on the list every project whose folder still holds a `system-flow.yaml`, below a served folder or not. One whose folder or manifest is gone is listed only when `servedBelow` finds it, as today, so that a project cloned to the same path later is not kept off.
- **What is not served.** A root on the list that is not registered and that `FindBelow` did not find is added to the not-served projects, with `removed: true`, its key and name from its manifest, and the reason `Place` gives a removed one. A root whose folder or manifest is gone is left out. Write it once in `flai/internal/serve`, and use it in both places that call `Place`: `offers.folderProjects` in `candidates.go` and `belowImportRoots` in `flai/cmd/serve_status_below.go`, which answers while `flai serve` does not run.
- **No folder to look below.** `folderProjects` returns early when there is no import folder and no start folder. The removed projects are listed then too.
- **Each second.** `folderProjects` runs at every tick, so read only the manifests of the roots on the list, and walk no folder.
- **What the settings page is given.** In `servedView`, each served project gets `listed_on_remove`, true when removing it will list it. The `--json` of `remove` gets `listed`, true when it did. `listed_below` stays as it is.
- **The words.** What `remove`, `list`, and `status` print, the command's help, and the comments on `Unserved` say that a removed project is listed wherever its folder is. Write `docs/users/flai-reference.md` again from the help.

Describe it in the row of `flai serve project add` in `design/system/flai-cli.md`, and in the paragraph on `add` and `remove` in `docs/users/flai.md`.

## Done when

- [ ] A test reproduces I-0552: a registered project below no import folder is removed, and `flai serve project list --json` and the settings view list it as not served with `removed: true`, its key, and its name.
- [ ] A test of `serve.Run` with no import folder shows the same in the status flai serve writes, and the project served again once it is registered and off the list.
- [ ] Tests cover a removed project whose folder is gone, one whose manifest does not load, one registered again while still on the list, and a list that does not read.
- [ ] A test shows that removing a project whose folder is gone does not keep off one cloned there later, below an import folder.
- [ ] The tests of S-0120, S-0121, and S-0123 pass with no change of behaviour for a project below a folder.
- [ ] The design, the guide, and the command reference say what the list holds, and `flai test` on the changed paths passes.

## Notes
