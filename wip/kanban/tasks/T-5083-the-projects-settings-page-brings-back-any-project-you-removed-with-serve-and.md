---
id: T-5083
type: task
nature: improvement
title: The Projects settings page brings back any project you removed with Serve, and keeps the last one it can reach flai through
status: backlog
parent: S-1177
owner: alex
created: 2027-01-02T12:49:01Z
updated: 2027-01-02T12:49:19Z
transitions: []
stream: S-1177
tags: [dashboard]
touches: [flaiover/src/lib/settings.ts, flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-5081]
---
# T-5083 The Projects settings page brings back any project you removed with Serve, and keeps the last one it can reach flai through

## Work

It waits for T-5081, whose `listed_on_remove` and `listed` it reads, and whose not-served list it draws.

`SettingsPanel.svelte` names `flai serve project add` twice: where Remove asks first, and in what it says once the project is removed.

- **The question and the answer.** Where flai says that the project will be listed, with `listed_on_remove` or with the `below` an older flai gives, both say that it is listed below as removed, and that Serve there brings it back. They name the folder it is below only when there is one. Otherwise, as for a project whose folder is gone, or one below no folder with an older flai, they say that the project leaves the page, and that adding the folder it is in under Import folders serves it again. Neither names a command.
- **The list.** Its heading says that these projects are not served, and no longer that all of them are below a folder.
- **Once removed.** `flai serve` writes what it serves once a second, so the first read may lack the removed project. Read the settings again until it is listed, at most as often as `serveProject` does.
- **The project on the page.** Removing the project the dashboard is showing leaves the page without a project to ask. Pick another connected project once it is gone, so that the page shows the list with the removed one and its Serve.
- **The last one.** The dashboard reaches flai only through a connected project ([ADR-0029](../../../design/adrs/0029-the-dashboard-reaches-a-project-only-through-flai-on-the-host.md)). With none left, no page could serve one again. Remove is off on the only connected project, and says why. A project that is not connected can still be removed.

Describe it in the item on the Projects page in `design/system/flaiover-dashboard.md`, and under Projects in `docs/users/flaiover.md`.

## Done when

- [ ] A component test reproduces I-0552: a registered project below no folder is removed, is listed as removed, and is served again with Serve, and no text of the component names `flai serve project add`.
- [ ] Component tests cover a project whose folder is gone, an older flai with a project below a folder and one below none, a status that lists the project only at a later read, and one that never does.
- [ ] Component tests cover removing the project on the page with two others connected, and with one.
- [ ] A component test shows Remove off, with the reason, on the only connected project, and on for a project that is not connected beside it.
- [ ] A component test shows flai's refusal of Serve, with the project still listed.
- [ ] The design and the user guide describe the page, and `flai test` on the changed paths passes, the tiers `no-host-commands` and `svelte-check` among them.

## Notes
