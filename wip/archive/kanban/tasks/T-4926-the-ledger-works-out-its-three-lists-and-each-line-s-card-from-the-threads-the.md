---
id: T-4926
type: task
nature: feature
title: The ledger works out its three lists, and each line's card, from the threads, the preferences, and the items
status: done
parent: S-1140
owner: alex
created: 2027-01-01T02:37:11Z
updated: 2027-01-02T03:28:54Z
transitions:
  - to: ready
    at: 2027-01-02T03:08:25Z
    by: agent-S-1140
  - to: in-progress
    at: 2027-01-02T03:08:26Z
    by: agent-S-1140
  - to: done
    at: 2027-01-02T03:28:54Z
    by: agent-S-1140
stream: S-1140
tags: [cli]
touches: [flai/internal/ledger/ledger.go, flai/internal/ledger/ledger_test.go, flai/internal/ledger/card.go, flai/internal/ledger/card_test.go]
after: [T-4921, T-4924]
usage:
  source: log
  seconds: 1228
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 554
      output: 59129
      cache_read: 5200870
      cache_write: 661152
      cost: 5.7856
---
# T-4926 The ledger works out its three lists, and each line's card, from the threads, the preferences, and the items

## Work

Build the ledger of ADR-0433 section 10 as one package, `flai/internal/ledger`. It writes nothing and keeps no store. It waits for T-4921, which lists a thread's decisions, and for T-4924, which says what an overrule would do.

**The three lists:**

| List | What is in it |
|------|---------------|
| `needs_you` | Each thread that awaits the operator and that the delegate does not take, with the reason. Each act a decision left to them, until it is done |
| `decided` | The delegate's decisions on items not finished, newest first. Each preference it inferred in the last 30 days that still applies |
| `done` | The decisions whose item was done or cancelled in the last 30 days. The overruled ones of the last 30 days, whatever the state of the item |

A decision on a document's thread is in `decided` until the thread is resolved, and in `done` for 30 days after.

**The reasons in `needs_you`** are data and words, one of: it needs a credential, and which; a class is off, and which; it is about the delegate itself; the delegate did not decide it, and why; the delegate is off; an act is the operator's to carry out. The package asks the threads and the inbox packages whom a thread awaits, and keeps no copy of that rule.

**A thread the delegate is still to take** is in no list, since nothing is asked of the operator there. The ledger counts them. One is the operator's once either of these is so:

- the caller, which reads `flai serve`, says that a run ended without deciding it or could not start;
- it has waited longer than the interval of `roles.delegate.schedule` since the delegate could take it. So a `flai serve` that is down hides nothing.

**A line's fixed fields:** the verdict, the classes, what it is about, when, the thread, the decision's time, the item with its state, and a mark. What it is about is the thread's title and the item's title, in words and not as an ID alone. The mark says that the decision rests on no source, or that no preference covered it, as the delegate writes it in the reason. An overruled decision's line says so, with the operator's answer. A line in `needs_you` has the reason and the question in place of a verdict.

**The card** adds the question, the options with the one chosen, the reason, the source, and the operator's overrule if there is one. It adds what was built on the decision since: the story's tasks done after it, and its commits. Last comes what an overrule would do now and what flai cannot undo.

The caller gives the time, whether the host action is on, and what `flai serve` knows of the runs. The result says whether the delegate is on, and how many lines need the operator.

Read the threads, the items, and the preferences once each, and ask git once for each story listed at most. This project has more than 1,800 threads.

## Done when

- Tests find a line for each reason in `needs_you`, for a decision in each list, for an inferred preference, and for a decision on a document.
- Tests cover the edges of the 30 days on both sides, and a line that moves from `decided` to `done` when its item is done, is cancelled, or the decision is overruled.
- Tests find two decisions of one thread as two lines, and only the newest as one that can be overruled.
- Tests cover the mark for no source, for no preference, and for neither.
- With the delegate off, everything that awaits the operator is in `needs_you`, earlier decisions are still listed, and the result says that it is off.
- Failure cases are covered: a thread whose item no longer exists; an entry by `delegate` without the mark; a decision with a field missing; no preferences record; a preferences record with a broken entry; a manifest or a git that cannot be read, where the lines stand and the card says what is missing; and a project with no threads.
- A test over 2,000 threads holds the number of reads and git calls.
- `flai test` passes on the paths.

## Notes
