---
id: T-4934
type: task
nature: feature
title: A line for a preference the delegate inferred opens to its rule and the thread it came from, and the operator strikes it there
status: done
parent: S-1141
owner: alex
created: 2027-01-01T02:43:22Z
updated: 2027-01-02T07:00:35Z
transitions:
  - to: ready
    at: 2027-01-02T06:45:46Z
    by: system-flow
  - to: in-progress
    at: 2027-01-02T06:45:46Z
    by: system-flow
  - to: done
    at: 2027-01-02T07:00:35Z
    by: agent-S-1141
stream: S-1141
tags: [dashboard]
touches: [flaiover/src/lib/components/LedgerPreference.svelte, flaiover/src/lib/components/LedgerPreference.svelte.test.ts, design/components/flaiover/src/lib/components/LedgerPreference.examples.json]
after: [T-4932]
usage:
  source: log
  seconds: 889
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 312
      output: 27284
      cache_read: 2122679
      cache_write: 163496
      cost: 1.93
---
# T-4934 A line for a preference the delegate inferred opens to its rule and the thread it came from, and the operator strikes it there

## Work

An inferred preference is a line of `Decided for you` too, and has less to show than a decision. Give what opens from it a component of its own. It waits for T-4932, whose types it takes and whose route it posts to.

It shows:

- the rule, when it applies, and the day it was written;
- that the delegate inferred it, and a link to each thread it came from;
- a link to the record itself, `operator-preferences.md`, in the document viewer.

**Strike** asks once more in place, with a reason the operator may give. It says what striking does: the rule stops applying at the delegate's next run, its number stays taken, and decisions already made stand.

- When flai has struck it, the component says so and tells the page to read again.
- A refusal keeps the reason that was typed and shows flai's words.
- Where the dashboard cannot write, there is no button.

Show no command to type. Add an example for each state.

## Done when

- Tests find the rule, when it applies, its day, and a link for each of two threads.
- Tests strike with a reason and without, and read the request.
- Failure cases are covered: a preference struck already, a connection lost before the answer, a second click while the first runs, and a preference without the day it was written, which still draws.
- A test cancels the question and finds nothing sent, and one finds no button where the dashboard cannot write.
- The question can be answered with the keyboard, and a refusal is announced.
- `flai check` passes the component's examples.
- `flai test` passes on the paths.

## Notes
