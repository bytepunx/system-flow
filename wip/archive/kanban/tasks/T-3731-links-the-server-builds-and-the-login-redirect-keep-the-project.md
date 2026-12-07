---
id: T-3731
type: task
nature: remediation
title: Links the server builds and the login redirect keep the project
status: done
parent: S-0878
owner: alex
created: 2026-12-07T20:05:07Z
updated: 2026-12-07T20:26:07Z
transitions:
  - to: ready
    at: 2026-12-07T20:18:33Z
    by: agent-S-0878
  - to: in-progress
    at: 2026-12-07T20:18:33Z
    by: agent-S-0878
  - to: done
    at: 2026-12-07T20:26:07Z
    by: agent-S-0878
stream: S-0878
tags: [dashboard]
touches: [flaiover/src/lib/server/inbox.ts, flaiover/src/lib/server/inbox.test.ts, flaiover/src/lib/server/auth.ts, flaiover/src/lib/server/auth.test.ts, flaiover/src/hooks.server.ts, flaiover/src/routes/login/+page.svelte, flaiover/src/routes/login/login.svelte.test.ts]
usage:
  source: log
  seconds: 454
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 70
      output: 16220
      cache_read: 2199994
      cache_write: 92973
      cost: 1.3478
  strategic:
    - kind: orchestrator
      seconds: 4
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 6
          cache_read: 14456
          cache_write: 699
          cost: 0.005
---
# T-3731 Links the server builds and the login redirect keep the project

## Work

Waits for no task: it changes server code and the login page, which T-3729's link tagger and address-bar fix do not reach. The tagger rewrites links drawn in a tab. It cannot fix a link that leaves the browser, or a redirect the server makes before any page is drawn.

- `lib/server/inbox.ts` `hrefFor` (lines 62-79) builds each inbox entry's link without the project. The same `href` goes to the notify webhook (`lib/server/notify.ts:76`), so a link from a notification opens in whichever project `localStorage` remembers. Add `?project=<key>` with the key of the project the entry belongs to, merging with any query the link has. Add nothing when the dashboard serves one project with no key (`defaultProjectKey`).
- `lib/server/auth.ts` `decide` (lines 98-120) returns `next` as the path only. `hooks.server.ts:119` then redirects to `/login?next=<path>`, which drops `?project=` and every other query. Keep the path and its query in `next`.
- `routes/login/+page.svelte` goes to `next` after sign-in (line 45), so it lands in the project the link named. Its raw `fetch('/api/agent')` (line 32) asks for `project.info` without a project. Tag it with `projectState.tag`, as `api()` does. `/api/login` (line 19) names no project and stays as it is.

## Done when

- `inbox.test.ts` shows an entry's `href` carries `?project=<key>` for a named project and merges with an existing query.
- `auth.test.ts` shows `next` keeps `?project=` and the rest of the query. The `next: '/board'` case still passes.
- `login.svelte.test.ts` shows the page goes to a `next` with its `?project=` kept, and asks `/api/agent` with the project.
- Each new test fails without the change.
- `flai test` passes on the changed paths.

## Notes
