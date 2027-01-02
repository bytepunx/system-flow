---
id: T-4933
type: task
nature: feature
title: The card of a ledger line shows the decision with its options and source, says what an overrule would do, and takes one without losing what was typed
status: done
parent: S-1141
owner: alex
created: 2027-01-01T02:43:16Z
updated: 2027-01-02T07:00:55Z
transitions:
  - to: ready
    at: 2027-01-02T06:45:45Z
    by: system-flow
  - to: in-progress
    at: 2027-01-02T06:45:46Z
    by: system-flow
  - to: done
    at: 2027-01-02T07:00:55Z
    by: agent-S-1141
stream: S-1141
tags: [dashboard]
touches: [flaiover/src/lib/components/LedgerCard.svelte, flaiover/src/lib/components/LedgerCard.svelte.test.ts, design/components/flaiover/src/lib/components/LedgerCard.examples.json]
after: [T-4932]
usage:
  source: log
  seconds: 909
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 356
      output: 31151
      cache_read: 2423531
      cache_write: 186669
      cost: 2.2035
---
# T-4933 The card of a ledger line shows the decision with its options and source, says what an overrule would do, and takes one without losing what was typed

## Work

Build the card that opens from a line, as a component of its own. It waits for T-4932, whose types it takes and whose route it posts to.

**On a decision**, the card shows the fields of ADR-0433 section 10, each with its name:

- the question, the options with the one chosen marked, the reason, and the source as a link, or that there is none;
- what was built on it since: the tasks done and the commits, or that nothing was;
- the operator's overrule, when there is one;
- a link to the thread.

Draw text from a thread as markdown, as the threads' view does. A field flai could not work out, such as the commits when git could not be read, says so, and leaves the rest of the card.

**On a line that needs the operator**, the card shows the question, the reason it is theirs, and the act where there is one. It links to the thread, where they answer as they do today. There is nothing to overrule.

**The overrule.** A button opens the form. Above the fields stands what flai says the overrule would do in the state the item is in now, and what flai cannot undo. Keep flai's words: the card works out none of it.

| Field | |
|-------|-|
| Your answer | Required |
| Remember this as a preference | Optional, one sentence. Left empty, the form says that the delegate will work a rule out |
| When it applies | Optional, and offered once there is a preference |

- It sends the time of the decision shown, so flai refuses when the delegate decided again since.
- When flai has done it, the card says what was done, with a link to the draft story when it made one, and tells the page to read again.
- **A failed overrule** keeps all three fields and shows flai's reason under them. So does one whose answer never came: the card then says that it may have been carried out, and to look at the thread.
- **What was typed also outlives the page.** Keep it with `formdraft.ts`, by project, thread, and decision, until the overrule went through or the operator discards it.
- A decision that can no longer be overruled says why, in place of the button. Where the dashboard cannot write, the card is read-only.

Show no command to type. Add an example for each state of the card.

## Done when

- Tests find each field of the card on a decision with a source, with none, and with a preference as its source, and on a line for each reason the operator is needed.
- Tests find the words on what the overrule does and cannot undo before anything is sent, for an item in progress, in review, done, and cancelled, for a document, and for an act outside the repository.
- Tests overrule with an answer alone, with a preference, and with when it applies, and read the request.
- Failure cases are covered: an empty answer, a refusal by flai, a connection lost before the answer, a second click while the first runs, and a decision replaced while the operator types. In each, what was typed is still there, also after the component is mounted again.
- A test finds the read-only card without the button, and an overruled decision's card with the operator's answer and no form.
- The card can be worked with the keyboard, its fields have labels, and a refusal is announced.
- `flai check` passes the component's examples.
- `flai test` passes on the paths.

## Notes
