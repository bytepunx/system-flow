---
id: T-4984
type: task
nature: remediation
title: The board and the Main checkout page say that nothing lands until the main checkout is back on main
status: backlog
parent: S-1150
owner: alex
created: 2027-01-02T10:47:18Z
updated: 2027-01-02T10:47:18Z
transitions: []
stream: S-1150
tags: [dashboard]
touches: [flaiover/src/lib/components/MainCheckoutNotice.svelte, flaiover/src/lib/components/MainCheckoutNotice.svelte.test.ts, flaiover/src/lib/components/MainCheckout.svelte, flaiover/src/lib/components/MainCheckout.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4982]
---
# T-4984 The board and the Main checkout page say that nothing lands until the main checkout is back on main

## Work

Both components say "Accepted work lands where it is until it is put back." After this story that is false. Say what happens instead: accepted work waits, and lands once the checkout is back on main. Use the ADR's words.

- `MainCheckoutNotice.svelte`, above the board: the text and the comment at its head, which says the notice holds nothing.
- `MainCheckout.svelte`, the section **Branch** of Ops › Main checkout.
- `design/system/flaiover-dashboard.md`: the row of `/ops/checkout` and the item on the board's notice.
- `docs/users/flaiover.md` § Main checkout, **The branch**, which says accepted work lands on the other branch unseen.

The buttons, what `main.status` answers, and the examples' props stay as they are.

It waits for T-4982, whose ADR gives the words. It shares no file with T-4983, so the two run together.

## Done when

- Component tests cover the notice and the page off main, on another branch and on none, with the new words, and on main, where neither shows them. They cover a status that could not be read, where the board shows no notice.
- No text in `flaiover/src` or in the two documents says that accepted work lands on another branch.
- `flai test` passes on the changed paths.

## Notes
