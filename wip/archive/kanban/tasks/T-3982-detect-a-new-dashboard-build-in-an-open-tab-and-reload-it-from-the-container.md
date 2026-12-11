---
id: T-3982
type: task
nature: feature
title: Detect a new dashboard build in an open tab and reload it from the container
status: done
parent: S-0942
owner: alex
created: 2026-12-11T18:05:06Z
updated: 2026-12-11T18:21:32Z
transitions:
  - to: ready
    at: 2026-12-11T18:13:49Z
    by: agent-S-0942
  - to: in-progress
    at: 2026-12-11T18:13:49Z
    by: agent-S-0942
  - to: done
    at: 2026-12-11T18:21:32Z
    by: agent-S-0942
stream: S-0942
tags: [dashboard]
touches: [flaiover/vite.config.ts, flaiover/src/lib/reload.svelte.ts, flaiover/src/lib/reload.svelte.test.ts, flaiover/src/lib/reloadhold.ts, flaiover/src/lib/reloadhold.svelte.test.ts, flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts, flaiover/src/lib/components/EditorDialog.svelte, flaiover/src/routes/design/+page.svelte, "flaiover/src/routes/edit/[...path]/+page.svelte", flaiover/src/routes/+layout.svelte, flaiover/src/routes/layout.svelte.test.ts, flaiover/e2e/new-build.e2e.ts]
after: [T-3981]
usage:
  source: log
  seconds: 463
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 24
      output: 18025
      cache_read: 2908075
      cache_write: 137303
      cost: 2.0406
---
# T-3982 Detect a new dashboard build in an open tab and reload it from the container

## Work

Kit already gives each build a new name (the default `version.name`, the build's time, so every image build differs) and serves it at `/_app/version.json`; `updated` from `$app/state` turns true once `updated.check()` finds a different name. flaiover never reads it, and polling is off.

- In `flaiover/vite.config.ts`, give `sveltekit({...})` a `version: { pollInterval: 60_000 }`, so a tab left open checks once a minute.
- Add `flaiover/src/lib/reload.svelte.ts`: started once a tab is signed in, it calls `updated.check()` on each reconnection T-3981 reports, when the tab becomes visible again, and on window focus. Once `updated.current` is true it reloads the page from the container: at once while the tab is hidden, else at the end of the next navigation, else after a short notice saying a new version was deployed and the page is reloading. It also reloads on `vite:preloadError`, a lazy chunk of the old build the new container no longer has, when a check finds a new build. A tab never reloads itself twice from one build, so a reload that loads the old build again does not loop.
- No automatic reload while the page holds unsaved input, or while an acceptance it started is still streaming: the reload while hidden, the one after the notice, the one on `vite:preloadError`, and the one at the end of a navigation each wait, and the notice stays, with a Reload button. Most forms keep no draft, and a thread reply or a send-back reason would be lost (TH-1456).
- Add `flaiover/src/lib/reloadhold.ts`, which says what holds a reload: text the user typed into a field still on the page, a choice they changed inside a form, and anything a page says it holds. The document editor's dialog, `/edit`, and the Design page say so while they have unsaved edits, since they answer `beforeunload`, and `readNdjson` in `flaiover/src/lib/review.ts` says so while it reads a stream, which an acceptance and an import are.
- The reload on navigation comes from `afterNavigate`, so a navigation a page's own `beforeNavigate` cancels stays cancelled, and a page the user left no longer holds it.
- Start it from the signed-in effect of `flaiover/src/routes/+layout.svelte`, and render the notice beside the banners there, in the banners' shape rather than as a component.

Waits for T-3981: it subscribes to the reconnections that task exposes.

## Done when

- `flaiover/src/lib/reload.svelte.test.ts` shows: no reload while `updated` is false; a check on reconnection, on visibility, and on focus; a reload while hidden, on the next navigation, and after the notice once `updated` turns true; one reload, not a loop, on repeated `vite:preloadError`; and each of those reloads waiting while the page holds unsaved input or a stream is being read, then made once it does not.
- A cancelled navigation reloads nothing: the reload hangs on `afterNavigate` alone, as `flaiover/src/routes/layout.svelte.test.ts` shows.
- `flaiover/src/lib/reloadhold.svelte.test.ts` shows what counts as unsaved input and what does not, and `flaiover/src/lib/review.test.ts` a stream holding a reload until it ends.
- `flaiover/src/routes/layout.svelte.test.ts` shows the notice rendered once `updated` is true for a signed-in tab, and nothing for a tab that is not signed in.
- `flai test` passes on the changed files, svelte-check included.

## Notes

Changed from the planner's draft as TH-1456 asks, and from a reload in `beforeNavigate` to one in `afterNavigate`: a callback there cannot tell whether a later one cancels the navigation, and reloading before the page is gone would bring up the browser's own prompt on a page that answers `beforeunload`.
