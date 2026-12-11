---
id: T-3980
type: task
nature: feature
title: Serve the dashboard's HTML shell with Cache-Control no-cache so a refresh always asks the container for the current build
status: done
parent: S-0942
owner: alex
created: 2026-12-11T18:04:52Z
updated: 2026-12-11T18:13:32Z
transitions:
  - to: ready
    at: 2026-12-11T18:11:44Z
    by: agent-S-0942
  - to: in-progress
    at: 2026-12-11T18:11:45Z
    by: agent-S-0942
  - to: done
    at: 2026-12-11T18:13:32Z
    by: agent-S-0942
stream: S-0942
tags: [dashboard]
touches: [flaiover/src/hooks.server.ts, flaiover/src/lib/server/cache-control.ts, flaiover/src/lib/server/cache-control.test.ts]
usage:
  source: log
  seconds: 107
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 4
      output: 2781
      cache_read: 448656
      cache_write: 21183
      cost: 0.3148
---
# T-3980 Serve the dashboard's HTML shell with Cache-Control no-cache so a refresh always asks the container for the current build

## Work

A refresh can show the old build because the HTML shell Kit renders (`ssr = false`, so every page is the same shell naming the build's `/_app/immutable/*` entry files) carries no `Cache-Control`, and a browser may answer it from its cache. adapter-node already marks `/_app/immutable/*` immutable, which is right: their names change with each build.

Add `flaiover/src/lib/server/cache-control.ts`, a helper that, given a response Kit resolved, sets `cache-control: no-cache` on a `text/html` response that has none, and leaves every other response, and any `cache-control` a route set, such as the NDJSON routes' `no-store`, as it is. Call it from `handle` in `flaiover/src/hooks.server.ts` on the response `resolve` returns. Static files sirv serves, `_app/version.json` among them, do not pass the hook and keep their `ETag` and `Last-Modified`.

Waits for nothing: it changes only the server side.

## Done when

- `flaiover/src/lib/server/cache-control.test.ts` shows an HTML response gaining `cache-control: no-cache`, a JSON or NDJSON response left alone, and a route's own `cache-control` kept.
- `flai test` passes on the changed files.

## Notes
