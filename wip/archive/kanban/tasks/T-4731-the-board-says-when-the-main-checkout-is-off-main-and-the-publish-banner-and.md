---
id: T-4731
type: task
nature: improvement
title: The board says when the main checkout is off main, and the publish banner and the merge queue panel draw their git step as a button
status: done
parent: S-1096
owner: alex
created: 2026-12-30T13:05:00Z
updated: 2026-12-31T14:39:10Z
transitions:
  - to: ready
    at: 2026-12-31T14:36:59Z
    by: system-flow
  - to: in-progress
    at: 2026-12-31T14:37:00Z
    by: system-flow
  - to: done
    at: 2026-12-31T14:39:10Z
    by: system-flow
stream: S-1096
tags: [dashboard]
touches: [flaiover/src/lib/components/MainCheckoutNotice.svelte, flaiover/src/lib/components/MainCheckoutNotice.svelte.test.ts, flaiover/src/lib/components/PublishBanner.svelte, flaiover/src/lib/components/PublishBanner.svelte.test.ts, flaiover/src/lib/components/MergeQueue.svelte, flaiover/src/lib/components/MergeQueue.svelte.test.ts, flaiover/src/lib/publish.ts, flaiover/src/routes/board/+page.svelte, flaiover/src/routes/board/board.svelte.test.ts, design/components/flaiover/src/lib/components/MainCheckoutNotice.examples.json, design/components/flaiover/src/lib/components/PublishBanner.examples.json, design/components/flaiover/src/lib/components/MainCheckout.examples.json]
after: [T-4730]
usage:
  source: log
  seconds: 130
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 1149
      output: 10841
      cache_read: 1190033
      cache_write: 61004
      cost: 0.9474
---
# T-4731 The board says when the main checkout is off main, and the publish banner and the merge queue panel draw their git step as a button

## Work

After T-4730, since both change `flaiover` (D-0732) and these link to its page. The second instance of I-0490 went unseen for a day because nothing said the checkout was off main.

- **Off main.** `MainCheckoutNotice.svelte`, at the top of the board, says which branch the main checkout is on, which is main, and that accepted work lands on that branch until it is put back. It links to Ops › Main checkout. It shows only while `main.status` says the two differ, or a rebase or a merge waits there, and says nothing when the state cannot be read.
- **The publish banner** (row C43). While the clone is behind its remote, `PublishBanner.svelte` draws **Take the remote's commits** from the preview's actions, in place of `remote.fix`. After the run the board asks for the preview again, so that **Publish** comes back. A flai that sends no action shows the upgrade notice.
- **The merge queue panel** (row C36). Once a held-back story's changes are set aside, the panel links to the page to restore them, in place of the words about a shell.

## Done when

- Component tests cover the notice on main, off main, mid-rebase, and with the state unreadable.
- Tests cover the banner for a remote with new commits, new tags, and both: its button's call, a run that passes, a run refused for a conflict with the paths shown, and the `push` host action off.
- Tests find no `git` command in the banner, the notice, or the panel.
- The examples files match the props.
- `flai test` passes on the files.

## Notes
