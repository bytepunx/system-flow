---
id: T-4932
type: task
nature: feature
title: The dashboard serves the ledger, its count, the overrule, and the striking of a preference, and the page's model reads what flai answers
status: done
parent: S-1141
owner: alex
created: 2027-01-01T02:43:03Z
updated: 2027-01-02T06:45:27Z
transitions:
  - to: ready
    at: 2027-01-02T06:34:24Z
    by: system-flow
  - to: in-progress
    at: 2027-01-02T06:34:25Z
    by: system-flow
  - to: done
    at: 2027-01-02T06:45:27Z
    by: system-flow
stream: S-1141
tags: [dashboard]
touches: [flaiover/src/lib/ledger.ts, flaiover/src/lib/ledger.test.ts, flaiover/src/routes/api/ledger/+server.ts, flaiover/src/routes/api/ledger/ledger.test.ts, "flaiover/src/routes/api/threads/[id]/overrule/+server.ts", "flaiover/src/routes/api/preferences/[id]/strike/+server.ts", flaiover/src/lib/server/repo.ts, flaiover/src/lib/server/repo-forget.test.ts, flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/agent.test.ts]
usage:
  source: log
  seconds: 662
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 667
      output: 58317
      cache_read: 4536966
      cache_write: 349453
      cost: 4.1251
    - model: claude-sonnet-5-6
      input: 76
      output: 39624
      cache_read: 4121200
      cache_write: 317709
      cost: 1.6028
---
# T-4932 The dashboard serves the ledger, its count, the overrule, and the striking of a preference, and the page's model reads what flai answers

## Work

Bring the ledger from flai to the browser. It waits for no other task. It reads three host methods that S-1140 writes, `ledger.get`, `thread.overrule`, and `preference.strike`, which that story also lists in the dashboard's table of methods. Check their fields against what was built before you write the types.

**The routes:**

| Route | What it does |
|-------|--------------|
| `GET /api/ledger` | The ledger as `ledger.get` answers it, with a link to the thread on each line |
| `GET /api/ledger?count=1` | How many lines need the operator, and whether the delegate is on. Every open tab asks this one, so it carries no card |
| `POST /api/threads/:id/overrule` with the answer, the decision's time, and a preference with when it applies, both optional | `thread.overrule`. It answers what flai says it did |
| `POST /api/preferences/:id/strike` with a reason, which is optional | `preference.strike` |

- The link to a thread is made as the inbox makes it, with `hrefFor` in `$lib/server/inbox.ts`: to the item's page opened on the thread, else to the threads page.
- A missing answer or time is refused before flai is asked. A refusal of flai's keeps its words and its status.

**How long an answer is kept.** One answer serves every tab until something changes, as the inbox's does. What can change the ledger:

- a thread, a work item, or a document, since the preferences record is one. A change of another kind leaves the answer kept;
- a run of the delegate that started or ended, which changes no file. flai sends the event with the role `decide` and no name. See whether `agent.ts` passes it on, and add it beside the curator's if not;
- time alone: a thread the delegate was slow to take moves to `Needs you`, and a line leaves after 30 days. So an answer older than a minute is asked for again.

**The model**, `$lib/ledger.ts`, is pure and has the types. It reads the answer with care, since the page draws what it returns:

- the three lists, a line's fixed fields, a card, and a line that is a preference;
- a key for a line that stays the same when the line moves from one list to another: the thread with the decision's time, or the preference's number;
- whether a line rests on no source or preference, and how many in a list do;
- whether a line can still be overruled, and if not, why: overruled already, or the delegate decided again since.

## Done when

- Tests find each route's request to flai and its answer, and the count equal to the lines under `Needs you`.
- Tests find the answer forgotten on a change to a thread, an item, and a document, and on the delegate's run, kept on a change to an ADR, and asked for again after a minute.
- Tests find the links for a thread on an item, on an archived item, on an item's narrative, and on a document.
- Tests cover the model with a line of every kind, a line that moved between lists, and a decision that was overruled.
- Failure cases are covered: no answer given, no time, a decision flai refuses because a newer one stands, a preference that is struck already, no flai connected, a flai that answers without the optional fields, and a list that is null or a line with a field missing, which hides no other line.
- `flai test` passes on the paths.

## Notes
