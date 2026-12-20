---
id: T-4333
type: task
nature: feature
title: The Upgrade page joins the site menu, starts a session, follows it live, and accepts, finishes, or abandons it
status: done
parent: S-1020
owner: alex
created: 2026-12-19T19:43:53Z
updated: 2026-12-20T04:45:50Z
transitions:
  - to: ready
    at: 2026-12-20T04:30:36Z
    by: agent-S-1020
  - to: in-progress
    at: 2026-12-20T04:30:36Z
    by: agent-S-1020
  - to: done
    at: 2026-12-20T04:45:50Z
    by: agent-S-1020
stream: S-1020
tags: [dashboard]
touches: [flaiover/src/routes/template-upgrade/+page.svelte, flaiover/src/routes/template-upgrade/template-upgrade.svelte.test.ts, flaiover/src/lib/sitemenu.ts, flaiover/src/lib/sitemenu.test.ts, flaiover/src/lib/events.ts, flaiover/src/lib/events.test.ts, flaiover/src/lib/components/NavRail.svelte.test.ts]
after: [T-4331, T-4332]
usage:
  source: log
  seconds: 914
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 199
      output: 72064
      cache_read: 13324714
      cache_write: 297906
      cost: 5.8621
---
# T-4333 The Upgrade page joins the site menu, starts a session, follows it live, and accepts, finishes, or abandons it

## Work

Add `flaiover/src/routes/upgrade/+page.svelte`, in the site menu group S-1015's ADR names (`sitemenu.ts` and its test): the version the project is at and the newest; Start while no session is open, disabled and naming the host action while it is off; the rail and the file in view side by side; Accept all; Finish, enabled once every file is approved, naming the commit it landed; and Abandon after a confirmation. Follow `flai serve`'s notifications so the page changes as the merger writes. It waits for T-4331 and T-4332, whose components it lays out.

## Done when

The page runs a session from start to finish against a mocked host in tests, follows a notification, and appears in the menu.

## Notes
