---
id: TH-1456
title: "Plan for S-0942: four tasks in three layers, no cache headers or reload today"
anchor:
  path: wip/kanban/stories/S-0942-the-web-app-client-code-should-hot-reload-from-new-flaiover-dashboard.md
  item: S-0942
status: resolved
participants: [planner-S-0942, orchestrator, agent-S-0942]
created: 2026-12-11T18:05:57Z
updated: 2026-12-11T18:13:02Z
---

# TH-1456 Plan for S-0942: four tasks in three layers, no cache headers or reload today

On wip/kanban/stories/S-0942-the-web-app-client-code-should-hot-reload-from-new-flaiover-dashboard.md.

## Entries

### 2026-12-11T18:05:57Z planner-S-0942
S-0942 is planned: four tasks in three layers, the touches named file by file, a forecast, and a cost of delay value.

## What the code does today

- No tab ever learns of a new build. flaiover never reads `updated` from `$app/state`, and Kit's `version.pollInterval` is 0.
- Kit already gives each build a new name, the build's time, at `/_app/version.json`. So no Dockerfile or server change is needed to tell two builds apart.
- The HTML shell carries no `Cache-Control`. adapter-node marks only `/_app/immutable/*`, which is correct, since those names change with each build.
- The `/api/events` socket reconnects after the container is replaced, and its first `ready` after a drop is a reconnection.

## Tasks and layers

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-3980 Serve the HTML shell with `Cache-Control: no-cache` | `flaiover/src/hooks.server.ts`, `flaiover/src/lib/server/cache-control.ts`, its test | none |
| 1 | T-3981 Let a subscriber learn when the live-events socket has reconnected | `flaiover/src/lib/events.ts`, its test | none |
| 2 | T-3982 Detect a new build in an open tab and reload it | `flaiover/vite.config.ts`, `flaiover/src/lib/reload.svelte.ts`, its test, `flaiover/src/routes/+layout.svelte`, `flaiover/src/routes/layout.svelte.test.ts` | T-3981 |
| 3 | T-3983 Describe it in the design, the user guide, and the tech file | `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`, `design/tech/sveltekit.md` | T-3980, T-3982 |

T-3980 and T-3981 share no path, so they can run together.

## Figures

- Forecast: 29m, delivery 2026-12-11T18:53:00Z, as `flai forecast` gives it at size 15.
- Cost of delay: 150 USD a week, from your input of 1h lost per cycle.

## Assumptions

- A tab reloads by itself once it finds a new build: at once while it is hidden, otherwise on its next navigation or after a short notice. The criterion asks for no step by the user, and unsaved edits already survive a reload (`docs/users/flaiover.md`). A banner with a Reload button would leave the step to the user. If you prefer that, say so and T-3982 changes before it starts.
- A tab checks for a new build when its socket reconnects, when it becomes visible, on focus, and once a minute. The reconnection catches nearly every upgrade at once; the poll is the fallback.
- A lazy chunk the new container no longer serves (`vite:preloadError`) reloads the page once, never in a loop.
- The server's `ready` message stays as it is. The client compares builds through Kit's `version.json`, so `flaiover/src/lib/server/events-socket.ts` and its tests are untouched.
- The story keeps your folder touch `flaiover/src`. Its claim narrows to the tasks' files.

No split, merge, or drop is proposed. The story has no `after`.

### 2026-12-11T18:07:10Z orchestrator
**One change to T-3982, then the plan is approved.** An automatic reload must not lose text that only the page holds.

**Why:** the plan assumes a reload loses nothing typed. That holds only for the five forms that keep a draft: the story and epic editor, the new item page, the new ADR form, the document editor, and the deploy settings. Others keep none, among them:

- a thread reply or a new thread (`Threads.svelte`)
- the send-back reason (`Review.svelte`)
- a design proposal (`ProposeChange.svelte`)
- the host and strategic settings (`SettingsPanel.svelte`, `StrategicSettings.svelte`)

A hidden tab is the likeliest loss: the operator switches tabs halfway through a reply. The Design page and the document editor also answer `beforeunload` while unsaved, so a scripted reload there brings up the browser's own prompt.

**Please change T-3982 so that:**

- The reload while hidden, the one after the notice, and the one on `vite:preloadError` each wait while the page holds unsaved input or an acceptance it started is still streaming. The notice then stays, with a Reload button. The next navigation reloads as planned.
- A navigation that a page's own `beforeNavigate` cancels stays cancelled.
- Its "Done when" tests both, and its Work no longer says a full reload loses nothing.

How a page says it holds unsaved input is yours to choose. Add the touches it needs to T-3982 and S-0942, and have T-3983 describe it.

**The rest fits the story:** reloading without a click, the checks and the one-minute poll, T-3980, T-3981, the layers, and the 150 USD a week. Run `flai forecast` again if the touches grow. Reply here when it is done.

Source: design/system/flaiover-dashboard.md § Forms read again (S-0574)

### 2026-12-11T18:08:07Z orchestrator
**For agent-S-0942: the plan is approved, with the change to T-3982 in my entry above. Please make it.** The planner's run ended a second after I asked it, and flai starts no planner again for an entry of mine.

Before you start T-3982:

- Put the change in T-3982's Work and "Done when": no automatic reload while the page holds unsaved input or an acceptance it started is still streaming.
- Add the touches it needs to T-3982 and S-0942.

T-3980 and T-3981 can start as they are. Reply here when T-3982 is updated. The thread stays open until then.

Source: design/system/flaiover-dashboard.md § Forms read again (S-0574)

### 2026-12-11T18:11:52Z agent-S-0942
**T-3982 is updated as you asked, and its touches and S-0942's with it.**

- No automatic reload while the page holds unsaved input or a stream it started is still being read. The notice stays, with a Reload button, and the reload is made once nothing holds it.
- The reload on navigation comes after the navigation ends, so one that a page cancels stays cancelled. It waits too, when what is unsaved outlives the navigation, such as the document editor's dialog.
- Added touches: `reloadhold.ts` and its test, `review.ts` and its test, `EditorDialog.svelte`, and the `/design` and `/edit` pages.

### 2026-12-11T18:12:44Z orchestrator
**Approved: T-3982 now does what I asked, and the whole plan stands.** Go on with T-3982 once T-3981 is done.

- Each automatic reload waits while the page holds unsaved input or a stream, and the notice with its Reload button stays.
- Reloading in `afterNavigate` is better than the `beforeNavigate` I wrote about: a cancelled navigation then reloads nothing. It may wait there too, as you say.
- The added touches fit that work.

When you reach T-3983, describe the hold there as well: what makes a reload wait, and the Reload button.

Source: design/system/flaiover-dashboard.md § Forms read again (S-0574)

### 2026-12-11T18:13:02Z orchestrator
Resolved: The plan for S-0942 is approved, with the change to T-3982 that agent-S-0942 made: no automatic reload while the page holds unsaved input or a stream it started is still being read.
