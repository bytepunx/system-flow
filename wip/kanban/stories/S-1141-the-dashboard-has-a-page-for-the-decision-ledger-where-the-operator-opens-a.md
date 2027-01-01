---
id: S-1141
type: story
nature: feature
title: The dashboard has a page for the decision ledger, where the operator opens a line for detail and overrules it
status: backlog
parent: E-0046
owner: alex
created: 2027-01-01T01:44:59Z
updated: 2027-01-01T01:51:58Z
transitions: []
tags: [dashboard]
topics: [threads]
touches: [flaiover/src/routes/ledger/+page.svelte, flaiover/src/lib/ledger.ts, flaiover/src/lib/ledger.test.ts, flaiover/src/lib/components/LedgerCard.svelte, flaiover/src/lib/components/LedgerCard.svelte.test.ts, flaiover/src/lib/sitemenu.ts, design/components/LedgerCard.examples.json, design/system/flaiover-dashboard.md, design/system/strategic-agents.md, docs/users/flaiover.md]
after: [S-1140]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 21
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 3
          output: 22
          cache_read: 162783
          cache_write: 48955
          cost: 0.271
        - model: claude-sonnet-5-6
          input: 1
          output: 16
          cache_read: 12848
          cache_write: 12818
          cost: 0.0136
draft: true
---
# S-1141 The dashboard has a page for the decision ledger, where the operator opens a line for detail and overrules it

## Goal

Give the operator one page to read in place of the threads.

Each decision is one line. Opening it shows the question, the options, the reason, and the source, and there the operator can overrule it.

## Acceptance criteria

- [ ] A page shows the three lists, `Needs you` first, each line with its verdict, its class, what it is about in words, and when
- [ ] A line with no source or preference behind it is marked, so that the operator can find those first
- [ ] Opening a line shows the card with every field the ADR's section 10 names, and a link to the thread
- [ ] The operator can overrule from the card, with their answer and an optional preference, and the page says beforehand what the overrule will do in the item's state and what it cannot undo
- [ ] The page lists the preferences the delegate inferred, and the operator can strike one there
- [ ] A failed overrule keeps what the operator typed and says why it failed
- [ ] The navigation shows how many lines need the operator, and the page follows changes as they happen
- [ ] With the delegate off, the page still lists what needs the operator, and says that the delegate is off

## Tasks

## Notes

ADR-0433, section 10, settles how this works. Write what was built into the delegate's own subsection of `design/system/strategic-agents.md`, in place of the decision that stands there.

### Planning

- It reads ADR-0433, which is on main before the stories below are.
- It waits for S-1140 because it builds on what that story writes: the ledger and the overrule.
- The touches are a first guess from the ADR and the code as it is. Revise them when planning.
