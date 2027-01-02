---
id: T-4938
type: task
nature: feature
title: The design and the guides say how the operator reads the Ledger page, overrules from a card, and strikes a preference
status: done
parent: S-1141
owner: alex
created: 2027-01-01T02:44:01Z
updated: 2027-01-02T07:21:40Z
transitions:
  - to: ready
    at: 2027-01-02T07:10:58Z
    by: agent-S-1141
  - to: in-progress
    at: 2027-01-02T07:10:58Z
    by: agent-S-1141
  - to: done
    at: 2027-01-02T07:21:40Z
    by: agent-S-1141
stream: S-1141
tags: [dashboard]
touches: [design/system/flaiover-dashboard.md, design/system/strategic-agents.md, docs/users/flaiover.md, docs/operators/index.md, design/system/component-library.md, flai/internal/serve/operator_text_test.go, design/issues/I-0639-an-overrule-s-effects-and-errors-tell-the-operator-to-type-a-flai-command-which.md]
after: [T-4936]
usage:
  source: log
  seconds: 642
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 738
      output: 64565
      cache_read: 5023086
      cache_write: 386896
      cost: 4.5671
---
# T-4938 The design and the guides say how the operator reads the Ledger page, overrules from a card, and strikes a preference

## Work

Describe what was built, in the present tense. It waits for T-4936, since the page and its place in the rail are whole only then.

- **The dashboard's design.** The page in the table of views; its routes in the table of the API; the rail's second count, where a collapsed group's counts are described; how long the ledger's answer is kept, and what has the page and the count ask again. A section of its own says how a line opens, what the card does not work out itself, and how typed text is kept.
- **The strategic agents' design.** In the delegate's subsection "The ledger and the overrule", which S-1140 wrote, add what the page does, in a few sentences, with a link to the dashboard's design. Change nothing S-1140 says of the lists or the overrule.
- **The dashboard's guide.** A section `Ledger`: what each list holds, what the mark means and why to read those lines first, what a card shows, how to overrule and give a preference, how to strike one, and what the page shows with the delegate off. Add the page to the table of the rail's groups. Say under `Inbox` and `Threads` when the Ledger is the page to read, and that a thread awaiting you is in both counts.
- **The operator's guide.** Where S-1140 says how to read the ledger and overrule, name the page first and link to its section in the dashboard's guide.

Link to ADR-0433 rather than repeat its reasons.

## Done when

- Each document says what the page does, checked against the page itself.
- A reader gets from the guide's table of the rail to the page, from a line to an overrule, and from there to the agent that works from it.
- No document still says that the page is to come.
- `flai check --strict` and the markdown lint pass on the paths.

## Notes
