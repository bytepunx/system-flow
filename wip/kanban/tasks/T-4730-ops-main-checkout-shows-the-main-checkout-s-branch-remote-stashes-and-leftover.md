---
id: T-4730
type: task
nature: improvement
title: "Ops › Main checkout shows the main checkout's branch, remote, stashes, and leftover branches on origin, each with its button"
status: done
parent: S-1096
owner: alex
created: 2026-12-30T13:04:49Z
updated: 2026-12-31T14:36:41Z
transitions:
  - to: ready
    at: 2026-12-31T14:32:46Z
    by: system-flow
  - to: in-progress
    at: 2026-12-31T14:32:46Z
    by: system-flow
  - to: done
    at: 2026-12-31T14:36:41Z
    by: system-flow
stream: S-1096
tags: [dashboard]
touches: [flaiover/src/lib/components/MainCheckout.svelte, flaiover/src/lib/components/MainCheckout.svelte.test.ts, flaiover/src/routes/ops/checkout/+page.svelte, flaiover/src/routes/api/checkout/+server.ts, flaiover/src/routes/api/checkout/checkout.test.ts, flaiover/src/lib/sitemenu.ts, flaiover/src/lib/sitemenu.test.ts, design/components/flaiover/src/lib/components/MainCheckout.examples.json, flai/internal/hostapi/additions_test.go, flai/internal/hostapi/forge_branch.go, flai/internal/hostapi/forge_branch_test.go, flaiover/src/lib/checkout.ts, flaiover/src/routes/ops/checkout/checkout.svelte.test.ts]
after: [T-4728]
usage:
  source: log
  seconds: 235
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 1243
      output: 11737
      cache_read: 1288363
      cache_write: 66044
      cost: 1.0257
---
# T-4730 Ops › Main checkout shows the main checkout's branch, remote, stashes, and leftover branches on origin, each with its button

## Work

After T-4728, since the page draws every method the tasks before it add.

- `/api/checkout` answers `main.status`, and the page `/ops/checkout`, **Main checkout**, joins the Ops group of the rail.
- `MainCheckout.svelte` shows, each in its own section:
  - the branch checked out and main. Off main, the commits main lacks and both ways back, **Take them to main** and **Leave them on the branch**, the first only when main can be fast-forwarded and the branch is no story's;
  - the remote. With none, a field for the URL and **Add the remote**;
  - each stash flai made, with its story, time, and files, and **Restore the changes**;
  - each finished story's branch left on origin, with **Delete the branch on origin**.
- Every button goes through `Actions.svelte`, which follows the run and shows a refusal with its own actions. The URL form runs `main.remote` through the same path. The page reads the state again when a run ends.
- A host action that is off shows `HostActionNotice` in the button's place. A flai too old for `main.status` shows the upgrade notice.

If the operator splits the story, the remote's form and the branches' buttons leave with T-4728.

## Done when

- Component tests cover each section with something to show and with nothing, a story's branch checked out, each button's call, the state read again after a run, a refusal with its actions, and a host action that is off.
- Route tests cover the answer, flai not connected, and a flai that lacks the method.
- Every ID on the page is a link, and no command to type is shown.
- The examples file has a set of props for on main, off main, and no remote.
- `flai test` passes on the files.

## Notes
