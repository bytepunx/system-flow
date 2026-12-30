---
id: T-4475
type: task
nature: improvement
title: Host agent notices, the deployments page, host cleanup, and the settings panel link the story they name
status: done
parent: S-1054
owner: alex
created: 2026-12-23T05:56:30Z
updated: 2026-12-30T09:17:08Z
transitions:
  - to: ready
    at: 2026-12-30T09:00:39Z
    by: agent-S-1054
  - to: in-progress
    at: 2026-12-30T09:00:42Z
    by: agent-S-1054
  - to: done
    at: 2026-12-30T09:17:08Z
    by: agent-S-1054
stream: S-1054
tags: [dashboard]
touches: [flaiover/src/lib/components/HostAgentNotice.svelte, flaiover/src/lib/components/HostAgentNotice.svelte.test.ts, flaiover/src/routes/ops/deployments/+page.svelte, flaiover/src/routes/ops/deployments/deployments.svelte.test.ts, flaiover/src/lib/components/HostCleanup.svelte, flaiover/src/lib/components/HostCleanup.svelte.test.ts, design/components/flaiover/src/lib/components/HostCleanup.examples.json, flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts]
usage:
  source: log
  seconds: 986
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 429
      output: 19467
      cache_read: 6252026
      cache_write: 155279
      cost: 2.7631
    - model: claude-sonnet-5-6
      input: 56
      output: 17952
      cache_read: 1827868
      cache_write: 336436
      cost: 1.2035
---
# T-4475 Host agent notices, the deployments page, host cleanup, and the settings panel link the story they name

## Work

Criteria 1, 2, 3 (cleanup and settings), and 7. It waits for nothing in this story; the story waits for S-1048's `IdLink`.

- `HostAgentNotice.svelte`: the story an agent was started, failed, or ended for. S-1049 changes its reasons; this task changes these three lines.
- `routes/ops/deployments/+page.svelte`: the story whose deploy the limit refused, the story whose kluster job holds the lock, and each story in the limit line's holding and kept-from-review lists. So does the story of each kluster job the page names with `jobLine`: the last one, and those that wait or run. S-1050 changes its checks and deploy notices; this task changes these lines.
- `HostCleanup.svelte`: the story of a cache folder up for removal, and in the report of what was and was not removed. `SettingsPanel.svelte`: the story whose shared-path claim was checked.
- `HostCleanup.svelte` finds the key of a folder's project by its root under `host.projects.served` in `GET /api/settings`, and draws an `<a>` with `projectHref(idHref(story), key)`, since `IdLink` takes no project. flai gives a folder's `project` as the project's root folder. `HostCleanup.examples.json` gives a name there: it changes to a folder, and gains an answer for `/api/settings`.

## Done when

- Each test finds a link for the story it names.
- Tests also cover a folder of another project, a story that is gone, and a settings read that fails, which leaves the list as it is with the story as text.
- Tests also cover a kluster job of main and an empty holding list, which show no link.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044. Changed by planner-S-1054 on 2026-12-30, as approved on TH-1736.
