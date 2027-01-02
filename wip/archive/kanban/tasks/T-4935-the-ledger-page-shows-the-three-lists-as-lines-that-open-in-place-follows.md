---
id: T-4935
type: task
nature: feature
title: The Ledger page shows the three lists as lines that open in place, follows changes, and says when the delegate is off
status: done
parent: S-1141
owner: alex
created: 2027-01-01T02:43:37Z
updated: 2027-01-02T07:10:38Z
transitions:
  - to: ready
    at: 2027-01-02T07:01:09Z
    by: agent-S-1141
  - to: in-progress
    at: 2027-01-02T07:01:09Z
    by: agent-S-1141
  - to: done
    at: 2027-01-02T07:10:38Z
    by: agent-S-1141
stream: S-1141
tags: [dashboard]
touches: [flaiover/src/routes/ledger/+page.svelte, flaiover/src/routes/ledger/ledger.svelte.test.ts]
after: [T-4933, T-4934]
usage:
  source: log
  seconds: 569
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 276
      output: 24164
      cache_read: 1879925
      cache_write: 144798
      cost: 1.7093
---
# T-4935 The Ledger page shows the three lists as lines that open in place, follows changes, and says when the delegate is off

## Work

Build the page at `/ledger` that the operator reads in place of the threads. It waits for T-4933 and T-4934, the two components a line opens to.

**The lists** stand one under the other: `Needs you`, `Decided for you`, `Done`, each with its count. An empty one says so in a sentence. Under `Needs you`, say how many threads the delegate is still to take, when there are any.

**A line** has its fixed fields: the verdict, the class, what it is about in words, and when. What it is about never stands as an ID alone.

- A line that needs the operator has the reason in place of a verdict.
- An overruled decision says so, and an inferred preference says that it is one.
- At phone width the fields wrap, and nothing scrolls sideways.

**The mark.** A line with no source or preference behind it carries a mark in words, not in colour alone. Above the lists a switch shows only those, with their number, so that the operator finds them first.

**Opening a line.** The line is a button that opens its card under it, and several can be open. The lines open are in the address, so that a reload, the back button, or a link sent to oneself opens the same.

**Following changes.** Read the ledger on load, then again on a change to a thread, an item, or a document, when a run of the delegate starts or ends, after an overrule or a strike, and every five minutes. Reading again keeps the page still:

- an open card stays open with what was typed in it, also when its line moves to another list;
- a line that left the ledger while its form holds text stays until the operator is done with it, and says so;
- an answer that arrives after a newer one is dropped;
- a read that fails keeps the lists shown, and says that they may be old.

**With the delegate off**, the page says so above the lists, with the notice and the **Turn on** button that other pages have for a host action that is off. `Needs you` then lists everything that awaits the operator, and earlier decisions stay in the other two. When flai cannot tell whether the delegate is on, the page says that instead.

## Done when

- Tests find the three lists in order, each field of each kind of line, and the sentence of an empty list.
- Tests find the mark on the lines it belongs to, and the switch leaving just those.
- Tests open a line, two lines, and one from the address, and close them with the back button.
- Tests send a change of each kind, a run of the delegate, and the passing of five minutes, and find one read for changes that arrive together.
- Tests find a typed answer still there after the page read again, after its line moved to `Done`, and after its line was gone.
- Tests find the page with the delegate off, with its notice, and after **Turn on**, and one where flai cannot tell.
- Failure cases are covered: no flai connected on load, a later read that fails, a late answer, a flai too old to have the ledger, and a ledger with no lines at all.
- A switch to another project shows none of the first one's lines.
- `flai test` passes on the paths.

## Notes
