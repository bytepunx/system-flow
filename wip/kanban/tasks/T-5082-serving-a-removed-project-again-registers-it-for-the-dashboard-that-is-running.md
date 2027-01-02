---
id: T-5082
type: task
nature: improvement
title: Serving a removed project again registers it for the dashboard that is running, and a refused one stays on the removed list
status: backlog
parent: S-1177
owner: alex
created: 2027-01-02T12:48:53Z
updated: 2027-01-02T12:48:53Z
transitions: []
stream: S-1177
tags: [cli]
touches: [flai/cmd/serve_project.go, flai/cmd/serve_project_test.go, design/system/flai-cli.md, docs/users/flai.md]
after: [T-5081]
---
# T-5082 Serving a removed project again registers it for the dashboard that is running, and a refused one stays on the removed list

## Work

It waits for T-5081, which puts projects below no folder on the removed list and changes the same files.

The **Serve** button of the settings page runs `flai serve project add -- <root>`, through `settings.serve`. For a project below an import folder that only takes it off the list. For any other it must register it again, and two things in `serveProjectAdd` can then lose it.

- **The order.** `add` takes the folder off the list first and registers it after. When the registration is refused, such as for a key another project has taken meanwhile, the project is on neither list and the page no longer shows it. Take it off the list only once it is registered, or is served from below a folder again. A refusal leaves it on the list.
- **The address.** `add` registers for the address the configuration gives. A dashboard started with `flai dashboard --port` or `--bind` is at another, and the project would never connect to it. For a project that was on the list, use the dashboard `flai serve` dials already, the first by address of `serve.Dir.KnownDashboards`, as `serve.Place` does. With none known, and for a project that was not on the list, keep the configuration's address.

Say both in the row of `flai serve project add` in `design/system/flai-cli.md` and in `docs/users/flai.md`.

## Done when

- [ ] A test removes a registered project below no folder and adds it again: it is registered as it was and off the list.
- [ ] A test with another project served at a port the configuration does not name shows the project registered for that address, and one with no dashboard known shows the configuration's.
- [ ] Tests show a project still on the list after each refusal: a key another project has, a manifest with no key, and a registry that cannot be written.
- [ ] A project below an import folder comes off the list and is served from there, not registered, as today.
- [ ] The design and the guide say both, and `flai test` on the changed paths passes.

## Notes
