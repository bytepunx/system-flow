---
id: T-4937
type: task
nature: feature
title: A browser test walks the built Ledger page from the count in the rail to an overrule, a refused one, and a struck preference
status: done
parent: S-1141
owner: alex
created: 2027-01-01T02:43:55Z
updated: 2027-01-02T07:34:51Z
transitions:
  - to: ready
    at: 2027-01-02T07:22:08Z
    by: agent-S-1141
  - to: in-progress
    at: 2027-01-02T07:22:08Z
    by: agent-S-1141
  - to: done
    at: 2027-01-02T07:34:51Z
    by: agent-S-1141
stream: S-1141
tags: [dashboard]
touches: [flaiover/e2e/ledger.e2e.ts]
after: [T-4936]
usage:
  source: log
  seconds: 763
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 374
      output: 32752
      cache_read: 2548056
      cache_write: 196260
      cost: 2.3168
---
# T-4937 A browser test walks the built Ledger page from the count in the rail to an overrule, a refused one, and a struck preference

## Work

Show that the parts work together in a real browser, on the built dashboard. It waits for T-4936, the last part the walk uses.

Write one end-to-end test against a fake host that keeps what the page wrote and sends the project's live events, as `assistant.e2e.ts` does. The walk is the operator's:

1. Read the count in the rail, and open the page.
2. Show only the lines with no source or preference, and open one.
3. Read what an overrule would do, and overrule with an answer and a preference.
4. Overrule another, which flai refuses. The words typed are still there.
5. Strike an inferred preference.
6. Watch a line arrive under `Needs you`, and the count follow it, with no reload.

Run the page with the delegate off as well, and at phone width.

Fix what the walk finds in the file it is in, and widen this task's touches to it.

## Done when

- The walk passes in Chromium through `scripts/flaiover-e2e.sh`, and the fake host holds the answer, the preference, and the strike as the page sent them.
- The page and the rail do not scroll sideways at phone width, with a card and its form open.
- With the delegate off, the test finds the notice and the lines that await the operator.
- Failure cases are covered: the refused overrule of the walk, and a socket that drops while a line arrives, after which the page shows the line.
- No step waits for a fixed time.
- `flai test` passes on the path.

## Notes
