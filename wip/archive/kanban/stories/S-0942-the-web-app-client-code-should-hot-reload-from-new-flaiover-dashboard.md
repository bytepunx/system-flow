---
id: S-0942
type: story
nature: feature
title: The web-app client code should hot reload from new flaiover dashboard deployments
status: done
owner: alex
created: 2026-12-11T17:59:50Z
updated: 2026-12-11T18:26:54Z
transitions:
  - to: ready
    at: 2026-12-11T18:08:23Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-11T18:08:27Z
    by: agent-S-0942
  - to: review
    at: 2026-12-11T18:24:55Z
    by: agent-S-0942
  - to: done
    at: 2026-12-11T18:26:54Z
    by: orchestrator
tags: [dashboard]
touches: [flaiover/src, flaiover/vite.config.ts, flaiover/src/hooks.server.ts, flaiover/src/lib/server/cache-control.ts, flaiover/src/lib/server/cache-control.test.ts, flaiover/src/lib/events.ts, flaiover/src/lib/events.test.ts, flaiover/src/lib/reload.svelte.ts, flaiover/src/lib/reload.svelte.test.ts, flaiover/src/lib/reloadhold.ts, flaiover/src/lib/reloadhold.svelte.test.ts, flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts, flaiover/src/lib/components/EditorDialog.svelte, flaiover/src/routes/design/+page.svelte, "flaiover/src/routes/edit/[...path]/+page.svelte", flaiover/src/routes/+layout.svelte, flaiover/src/routes/layout.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/tech/sveltekit.md, flaiover/e2e/new-build.e2e.ts]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 993
  priced_by: harness
  turns:
    - day: 2026-12-11
      ceremony: 1
      work: 26
  models:
    - model: claude-opus-5-5
      input: 62
      output: 47307
      cache_read: 7632204
      cache_write: 360351
      cost: 5.3556
  strategic:
    - kind: planner
      seconds: 362
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 70
          output: 30790
          cache_read: 2775283
          cache_write: 128183
          cost: 0.1585
        - model: claude-opus-5-5
          input: 62
          output: 19538
          cache_read: 4929664
          cache_write: 221126
          cost: 3.1459
    - kind: orchestrator
      seconds: 250
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 50
          output: 304
          cache_read: 1880700
          cache_write: 311713
          cost: 0.7618
        - model: claude-sonnet-5-5
          input: 6
          output: 48
          cache_read: 47259
          cache_write: 42229
          cost: 0.0755
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1h
    by: alex
    at: 2026-12-11T17:59:50Z
  value: 150
  by: planner-S-0942
  at: 2026-12-11T18:05:44Z
forecast:
  duration: 29m
  delivery: 2026-12-11T18:53:00Z
  basis: "flai forecast: median 116 s per unit of size over 163 done feature stories on claude-opus-5-5 in the large band, times size 15 (1 criterion, 14 touches), kept as given."
  by: planner-S-0942
  at: 2026-12-11T18:05:44Z
---
# S-0942 The web-app client code should hot reload from new flaiover dashboard deployments

## Goal

Right now, after the dashboard container is updated, the web app's client code remains the same. This can cause a number of staleness issues to occur. Even worse, a simple refresh is often not enough to fetch the latest from the new container.

The client resources (typescript/javascript, html, css, image resources, etc.) should automatically reload from the flaiover dashboard container when a new version is deployed.

## Acceptance criteria
- [x] Stale resources on the client are detected and reloaded from the server without the user needing to hard-refresh the browser on their own.

## Tasks
- T-3980 Serve the dashboard's HTML shell with Cache-Control no-cache so a refresh always asks the container for the current build
- T-3981 Let a subscriber of the live-events socket learn when the socket has reconnected after a drop
- T-3982 Detect a new dashboard build in an open tab and reload it from the container
- T-3983 Describe how an open dashboard tab picks up a new deployment in the design and the user guide

## Notes

### Planning

Touches, and where each came from:

- `flaiover/src`: declared by the operator, kept. It is a folder touch, kept because the operator wrote it; the tasks name every file under it that the plan changes, so the story's claim narrows it to those files (ADR-0096).
- `flaiover/vite.config.ts`: layout. flaiover has no `svelte.config.js`; Kit's options go to `sveltekit({...})` there, where `version.pollInterval` is set (T-3982).
- `flaiover/src/hooks.server.ts`, `flaiover/src/lib/server/cache-control.ts`, `flaiover/src/lib/server/cache-control.test.ts`: layout. The HTML shell Kit renders carries no `Cache-Control` today; the hook sets one through a small helper with its own test (T-3980).
- `flaiover/src/lib/events.ts`, `flaiover/src/lib/events.test.ts`: layout. The `/api/events` socket drops when the container is replaced and reconnects with a `ready`; that reconnection is the first moment a tab can learn of a new deployment (T-3981).
- `flaiover/src/lib/reload.svelte.ts`, `flaiover/src/lib/reload.svelte.test.ts`, `flaiover/src/routes/+layout.svelte`, `flaiover/src/routes/layout.svelte.test.ts`: layout. Nothing in flaiover reads `updated` from `$app/state` today; the root layout is where a signed-in tab starts its follow-ups (T-3982).
- `design/system/flaiover-dashboard.md` (§ Runtime), `docs/users/flaiover.md` (**Live updates.**), `design/tech/sveltekit.md`: design and co-change. `flai touches suggest` ranks `design/system/flaiover-dashboard.md` and `docs/users/flaiover.md` first among `flaiover/src`'s co-changes; its `flai/` host-side paths are left out, since the fix needs nothing of flai (T-3983).

The story names no `after`: it reads nothing another open story writes.

Figures:

- Forecast 29m, delivery 2026-12-11T18:53:00Z: `flai forecast` as given, the median 116 s per unit of size over 163 done feature stories on claude-opus-5-5 in the large band, times size 15. Kept: the size counts the declared folder beside the files under it, one unit too many, and the serial layers and the close-out's flaiover tier (vitest and svelte-check) weigh the other way; no measurement says by how much.
- Cost of delay 150 USD a week: `flai cod` from the operator's input, 1h of time lost per 168h cycle at 150 USD an hour, one cycle a week. Kept as computed.

### Accepted by the orchestrator

- Verified: 6a06161607aa40609e4fba2cd17af384166baf09
- At: 2026-12-11T18:26:54Z

Verdict: the diff meets the story's one criterion at 6a06161607aa; flai verify passed there.

- 1: flaiover/src/hooks.server.ts, flaiover/src/lib/server/cache-control.ts, flaiover/src/lib/events.ts, flaiover/src/lib/reload.svelte.ts, flaiover/src/lib/reloadhold.ts, flaiover/src/routes/+layout.svelte, flaiover/vite.config.ts, flaiover/src/lib/reload.svelte.test.ts, flaiover/e2e/new-build.e2e.ts
