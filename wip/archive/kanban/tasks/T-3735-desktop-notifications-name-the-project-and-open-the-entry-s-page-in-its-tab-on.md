---
id: T-3735
type: task
nature: feature
title: Desktop notifications name the project and open the entry's page in its tab on a click
status: done
parent: S-0880
owner: alex
created: 2026-12-07T23:16:42Z
updated: 2026-12-07T23:20:39Z
transitions:
  - to: ready
    at: 2026-12-07T23:16:44Z
    by: agent-S-0880
  - to: in-progress
    at: 2026-12-07T23:16:45Z
    by: agent-S-0880
  - to: done
    at: 2026-12-07T23:20:39Z
    by: agent-S-0880
stream: S-0880
tags: []
touches: [flaiover/src/lib/inbox.svelte.ts, flaiover/src/lib/inbox.svelte.test.ts, design/system/flaiover-dashboard.md]
usage:
  source: log
  seconds: 234
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 31
      output: 4227
      cache_read: 3284887
      cache_write: 55603
      cost: 1.1865
---
# T-3735 Desktop notifications name the project and open the entry's page in its tab on a click

## Work

`InboxState.refresh` in `flaiover/src/lib/inbox.svelte.ts` raises `new Notification('flaiover: ' + e.title, …)`: the title names no project, and a click does nothing. Make the notification's title the project's full name (`projectState.project?.name`, else its key, else `flaiover`) followed by the entry's title, and give it an `onclick` that focuses the tab that raised it, navigates that tab to the entry's `href` with `?project=` kept (`projectHref`, SvelteKit's `goto`), and closes the notification. Test both in `inbox.svelte.test.ts` with a stubbed `Notification`. Describe the behaviour in `design/system/flaiover-dashboard.md`'s `/inbox` row. Waits for no other task.

## Done when

- A notification's title starts with the project's name, and its body is the entry's detail or kind.
- A click focuses the tab, navigates it to the entry's page in its project, and closes the notification.
- The tests cover both and pass with `flai test` on the changed paths.
- The design doc's `/inbox` row says so.

## Notes
