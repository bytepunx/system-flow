---
id: S-1141
type: story
nature: feature
title: The dashboard has a page for the decision ledger, where the operator opens a line for detail and overrules it
status: in-progress
parent: E-0046
owner: alex
created: 2027-01-01T01:44:59Z
updated: 2027-01-02T07:00:59Z
transitions:
  - to: ready
    at: 2027-01-01T03:00:33Z
    by: alex
  - to: in-progress
    at: 2027-01-02T06:33:00Z
    by: agent-S-1141
tags: [dashboard]
topics: [threads]
touches: [flaiover/src/routes/ledger/+page.svelte, flaiover/src/lib/ledger.ts, flaiover/src/lib/ledger.test.ts, flaiover/src/lib/components/LedgerCard.svelte, flaiover/src/lib/components/LedgerCard.svelte.test.ts, flaiover/src/lib/sitemenu.ts, design/system/flaiover-dashboard.md, design/system/strategic-agents.md, docs/users/flaiover.md, design/components/flaiover/src/lib/components/LedgerCard.examples.json, flaiover/src/routes/ledger/ledger.svelte.test.ts, flaiover/src/routes/api/ledger/+server.ts, flaiover/src/routes/api/ledger/ledger.test.ts, "flaiover/src/routes/api/threads/[id]/overrule/+server.ts", "flaiover/src/routes/api/preferences/[id]/strike/+server.ts", flaiover/src/lib/server/repo.ts, flaiover/src/lib/server/repo-forget.test.ts, flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/agent.test.ts, flaiover/src/lib/components/LedgerPreference.svelte, flaiover/src/lib/components/LedgerPreference.svelte.test.ts, design/components/flaiover/src/lib/components/LedgerPreference.examples.json, flaiover/src/lib/ledger.svelte.ts, flaiover/src/lib/ledger.svelte.test.ts, flaiover/src/lib/components/LedgerBadge.svelte, flaiover/src/lib/components/NavRail.svelte, flaiover/src/lib/components/NavRail.svelte.test.ts, flaiover/src/lib/sitemenu.test.ts, flaiover/src/routes/+layout.svelte, flaiover/src/routes/layout.svelte.test.ts, flaiover/e2e/ledger.e2e.ts, docs/operators/index.md, design/issues/I-0639-an-overrule-s-effects-and-errors-tell-the-operator-to-type-a-flai-command-which.md, design/issues/summary.md]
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
  source: log
  seconds: 2275
  estimated: true
  priced_by: estimate
  turns:
    - day: 2027-01-02
      hand_edits: 2
      work: 26
  subagents:
    - type: general-purpose
      runs: 4
      calls: 58
      cost: 7.1094
      last: 2027-01-02T07:01:27Z
  models:
    - model: claude-opus-5-6
      input: 180
      output: 887
      cache_read: 12279693
      cache_write: 1292639
      cost: 11.2407
  strategic:
    - kind: planner
      seconds: 327
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 54
          output: 37306
          cache_read: 5252412
          cache_write: 278989
          cost: 4.0287
    - kind: orchestrator
      seconds: 170
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 43
          output: 335
          cache_read: 1704528
          cache_write: 364124
          cost: 2.645
        - model: claude-sonnet-5-6
          input: 1
          output: 16
          cache_read: 12848
          cache_write: 12818
          cost: 0.0136
cost_of_delay:
  value: 83.72
  by: planner-S-1141
  at: 2027-01-01T02:45:09Z
forecast:
  duration: 1h21m
  delivery: 2027-01-02T08:12:00Z
  basis: "Its own forecast of 1h21m; 1st in the pull order with an in-progress limit of 2, with nothing ahead of it."
  by: flai
  at: 2027-01-02T06:32:38Z
finalized:
  by: orchestrator
  at: 2027-01-01T02:46:54Z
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
- T-4932 The dashboard serves the ledger, its count, the overrule, and the striking of a preference, and the page's model reads what flai answers
- T-4933 The card of a ledger line shows the decision with its options and source, says what an overrule would do, and takes one without losing what was typed
- T-4934 A line for a preference the delegate inferred opens to its rule and the thread it came from, and the operator strikes it there
- T-4935 The Ledger page shows the three lists as lines that open in place, follows changes, and says when the delegate is off
- T-4936 The nav rail lists the Ledger above the Inbox with how many lines need the operator, kept true as things change
- T-4937 A browser test walks the built Ledger page from the count in the rail to an overrule, a refused one, and a struck preference
- T-4938 The design and the guides say how the operator reads the Ledger page, overrules from a card, and strikes a preference

## Notes

ADR-0433, section 10, settles how this works. Write what was built into the delegate's own subsection of `design/system/strategic-agents.md`, in place of the decision that stands there.

### Planning

Planned on 2027-01-01 by planner-S-1141.

- **After.** ADR-0433 is on main. This story waits for S-1140 alone, which writes the three host API methods the page reads and writes through: `ledger.get`, `thread.overrule`, and `preference.strike`. It also gives each card's words on what an overrule would do. The other stories of the epic that this one needs come before S-1140, and need no entry here.
- **Touches, all files and no folder.**
  - Declared: the 10, kept. One of them, `design/components/LedgerCard.examples.json`, will not be written. A component's examples go in a folder per sub-project, so the file is `design/components/flaiover/src/lib/components/LedgerCard.examples.json`. Drop the declared one when the story starts.
  - Design, from ADR-0433 section 10: the routes for the ledger, the overrule, and the strike, with their test, and a component for an inferred preference with its test and examples.
  - Layout, for a page that follows changes: `repo.ts` with `repo-forget.test.ts`, where each kept answer says which changes end it, and `agent.ts` with its test. The dashboard drops an agent event whose role it does not know, and the delegate's may be one. S-1134 does not claim the file.
  - Layout, for the count in the rail, found by following the inbox's: the state in `ledger.svelte.ts`, `LedgerBadge.svelte`, `NavRail.svelte`, and `+layout.svelte`, with their tests and `sitemenu.test.ts`.
  - Layout, for the tests of the page: `ledger.svelte.test.ts` beside it, and `flaiover/e2e/ledger.e2e.ts`, as the Assistant page has one.
  - Co-change, from `flai touches suggest` on the 10 declared: `docs/operators/index.md` (24%) and `flaiover/src/lib/sitemenu.test.ts` (4%).
  - Left out of it: `flai-cli.md`, `docs/users/flai.md`, `flai-reference.md`, and `workflow.md`, which S-1140 writes for the commands and methods; `template/CHANGELOG.md` and the conventions, since nothing in the template changes; `settings.md` and `project-manifest.md`, since no setting is added; and `design/adrs/README.md`, since ADR-0433 is written.
- **Forecast, 1h21m.** As `flai forecast` gives it for 8 criteria and 33 touches. It was 36m for the 10 touches declared. It stands: four stories that built like parts, S-0955, S-1032, S-0984, and S-0969, took 47m, 52m, 1h20m, and 1h32m.
- **Delivery, 2027-01-03T12:48Z.** As `flai forecast` gives it, 36th in the pull order, behind S-1140. flai plays it out again after each acceptance.
- **Cost of delay, 83.72 USD a week.** As `flai cod` works it out: this story's 1h21m of the 19h21m its epic's ten open stories are forecast at, times the epic's 1,200. The input, 8h lost each week, is the operator's, on E-0046. It was 38.71 before the touches were planned, and moves again as the other stories are.
- **What can go wrong.** The page's types follow S-1140 as it is planned, so T-4932 checks them against what was built first. Every open tab asks for the count on each change, so it has a route that sends no cards.
