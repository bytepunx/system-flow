---
id: T-4936
type: task
nature: feature
title: The nav rail lists the Ledger above the Inbox with how many lines need the operator, kept true as things change
status: done
parent: S-1141
owner: alex
created: 2027-01-01T02:43:47Z
updated: 2027-01-02T07:21:16Z
transitions:
  - to: ready
    at: 2027-01-02T07:10:57Z
    by: agent-S-1141
  - to: in-progress
    at: 2027-01-02T07:10:57Z
    by: agent-S-1141
  - to: done
    at: 2027-01-02T07:21:16Z
    by: agent-S-1141
stream: S-1141
tags: [dashboard]
touches: [flaiover/src/lib/ledger.svelte.ts, flaiover/src/lib/ledger.svelte.test.ts, flaiover/src/lib/components/LedgerBadge.svelte, flaiover/src/lib/components/NavRail.svelte, flaiover/src/lib/components/NavRail.svelte.test.ts, flaiover/src/lib/sitemenu.ts, flaiover/src/lib/sitemenu.test.ts, flaiover/src/routes/+layout.svelte, flaiover/src/routes/layout.svelte.test.ts, flaiover/src/lib/components/InboxBadge.svelte, flaiover/src/routes/ledger/+page.svelte, system-flow.yaml]
after: [T-4935]
usage:
  source: log
  seconds: 619
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 203
      output: 17758
      cache_read: 1381585
      cache_write: 106415
      cost: 1.2562
---
# T-4936 The nav rail lists the Ledger above the Inbox with how many lines need the operator, kept true as things change

## Work

Lead the operator to the page. It waits for T-4935, since a link in the rail can only name a route that exists.

- **The entry.** `Ledger` stands in the Flow group between Assistant and Inbox, with an icon of its own, at `/ledger`.
- **The count.** Beside it stands how many lines need the operator, and nothing when none does. The count comes from the route that answers it alone, without the cards.
- **On a collapsed Flow**, the Inbox's count and the Ledger's stand side by side, in the order of the pages. Each says what it counts, in its title and to a screen reader, since the two numbers look alike.
- **Kept true.** One state for the whole tab holds the count, beside the inbox's and run as that one is. It starts once the operator is signed in and starts over when they switch project. It asks again on the changes the page follows, and every five minutes.
- A count that cannot be read leaves the last one of this project, and a project offered for import has none.

The Inbox stays as it is. A thread that awaits the operator is in both counts.

## Done when

- Tests find the entry in its place, its link, its icon, and the page marked current at `/ledger`.
- Tests find the count on the entry, beside the Inbox's on a collapsed Flow, and neither when both are zero.
- Tests send a change to a thread, an item, and a document, a run of the delegate, and the passing of five minutes, and find one request for changes that arrive together.
- Failure cases are covered: a request that fails after one that passed, an answer that arrives after the operator switched project, a flai too old to have the ledger, and the login page, where nothing is asked.
- The other tests of the rail and the layout hold with the new entry.
- `flai test` passes on the paths.

## Notes
