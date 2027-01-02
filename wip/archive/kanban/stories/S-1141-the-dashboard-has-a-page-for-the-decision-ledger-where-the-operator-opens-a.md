---
id: S-1141
type: story
nature: feature
title: The dashboard has a page for the decision ledger, where the operator opens a line for detail and overrules it
status: done
parent: E-0046
owner: alex
created: 2027-01-01T01:44:59Z
updated: 2027-01-02T08:08:31Z
transitions:
  - to: ready
    at: 2027-01-01T03:00:33Z
    by: alex
  - to: in-progress
    at: 2027-01-02T06:33:00Z
    by: agent-S-1141
  - to: review
    at: 2027-01-02T07:57:26Z
    by: agent-S-1141
  - to: validate
    at: 2027-01-02T08:00:55Z
    by: flai
  - to: done
    at: 2027-01-02T08:08:31Z
    by: orchestrator
tags: [dashboard]
topics: [threads]
touches: [flaiover/src/routes/ledger/+page.svelte, flaiover/src/lib/ledger.ts, flaiover/src/lib/ledger.test.ts, flaiover/src/lib/components/LedgerCard.svelte, flaiover/src/lib/components/LedgerCard.svelte.test.ts, flaiover/src/lib/sitemenu.ts, design/system/flaiover-dashboard.md, design/system/strategic-agents.md, docs/users/flaiover.md, design/components/flaiover/src/lib/components/LedgerCard.examples.json, flaiover/src/routes/ledger/ledger.svelte.test.ts, flaiover/src/routes/api/ledger/+server.ts, flaiover/src/routes/api/ledger/ledger.test.ts, "flaiover/src/routes/api/threads/[id]/overrule/+server.ts", "flaiover/src/routes/api/preferences/[id]/strike/+server.ts", flaiover/src/lib/server/repo.ts, flaiover/src/lib/server/repo-forget.test.ts, flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/agent.test.ts, flaiover/src/lib/components/LedgerPreference.svelte, flaiover/src/lib/components/LedgerPreference.svelte.test.ts, design/components/flaiover/src/lib/components/LedgerPreference.examples.json, flaiover/src/lib/ledger.svelte.ts, flaiover/src/lib/ledger.svelte.test.ts, flaiover/src/lib/components/LedgerBadge.svelte, flaiover/src/lib/components/NavRail.svelte, flaiover/src/lib/components/NavRail.svelte.test.ts, flaiover/src/lib/sitemenu.test.ts, flaiover/src/routes/+layout.svelte, flaiover/src/routes/layout.svelte.test.ts, flaiover/e2e/ledger.e2e.ts, docs/operators/index.md, design/issues/I-0639-an-overrule-s-effects-and-errors-tell-the-operator-to-type-a-flai-command-which.md, design/issues/summary.md, flaiover/src/lib/components/InboxBadge.svelte, system-flow.yaml, design/system/component-library.md, flai/internal/serve/operator_text_test.go, design/issues/I-0640-in-the-dark-theme-the-text-of-a-red-button-white-on-the-danger-colour-has-too.md, flaiover/src/lib/formdraft.ts, design/issues/I-0641-the-card-of-an-inferred-preference-in-flai-ledger-can-show-a-later-reply-as-its.md]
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
  seconds: 5091
  priced_by: harness
  turns:
    - day: 2027-01-02
      ceremony: 1
      test_runs: 1
      hand_edits: 3
      work: 52
  subagents:
    - type: general-purpose
      runs: 7
      calls: 100
      cost: 14.014
      last: 2027-01-02T07:22:21Z
    - type: verifier
      runs: 3
      calls: 42
      cost: 1.9729
      last: 2027-01-02T07:52:36Z
  models:
    - model: claude-opus-5-6
      input: 3868
      output: 338402
      cache_read: 26327325
      cache_write: 2027824
      cost: 23.9374
    - model: claude-sonnet-5-6
      input: 94
      output: 48773
      cache_read: 5072796
      cache_write: 391069
      cost: 1.9729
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
      seconds: 283
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 53
          output: 398
          cache_read: 2069287
          cache_write: 461967
          cost: 3.2366
        - model: claude-sonnet-5-6
          input: 23
          output: 138
          cache_read: 862804
          cache_write: 129340
          cost: 0.4819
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
evidence:
  - criterion: "A page shows the three lists, `Needs you` first, each line with its verdict, its class, what it is about in words, and when"
    commit: aae179c4c0a59519b7e2034e16f76d2d6845c8d6
    files: [flaiover/src/routes/ledger/+page.svelte, flaiover/e2e/ledger.e2e.ts]
    test: "ledger.svelte.test.ts, lists stand in order and lines have their fields; ledger.e2e.ts, the walk"
    by: agent-S-1141
    at: 2027-01-02T07:52:19Z
  - criterion: A line with no source or preference behind it is marked, so that the operator can find those first
    commit: aae179c4c0a59519b7e2034e16f76d2d6845c8d6
    files: [flaiover/src/routes/ledger/+page.svelte, flaiover/e2e/ledger.e2e.ts]
    test: "ledger.svelte.test.ts, the mark stands in words and the switch leaves just those; ledger.e2e.ts, the walk"
    by: agent-S-1141
    at: 2027-01-02T07:52:21Z
  - criterion: Opening a line shows the card with every field the ADR's section 10 names, and a link to the thread
    commit: aae179c4c0a59519b7e2034e16f76d2d6845c8d6
    files: [flaiover/src/lib/components/LedgerCard.svelte, flaiover/src/routes/ledger/+page.svelte, flaiover/e2e/ledger.e2e.ts]
    test: "LedgerCard.svelte.test.ts, shows each field with its name; ledger.e2e.ts, the walk opens a card with its thread link"
    by: agent-S-1141
    at: 2027-01-02T07:52:22Z
  - criterion: The operator can overrule from the card, with their answer and an optional preference, and the page says beforehand what the overrule will do in the item's state and what it cannot undo
    commit: aae179c4c0a59519b7e2034e16f76d2d6845c8d6
    files: [flaiover/src/lib/components/LedgerCard.svelte, "flaiover/src/routes/api/threads/[id]/overrule/+server.ts", flaiover/e2e/ledger.e2e.ts]
    test: "LedgerCard.svelte.test.ts, sends the answer and a preference, and says what an overrule does and cannot undo; ledger.e2e.ts, the walk"
    by: agent-S-1141
    at: 2027-01-02T07:52:23Z
  - criterion: The page lists the preferences the delegate inferred, and the operator can strike one there
    commit: aae179c4c0a59519b7e2034e16f76d2d6845c8d6
    files: [flaiover/src/lib/components/LedgerPreference.svelte, flaiover/src/routes/ledger/+page.svelte, "flaiover/src/routes/api/preferences/[id]/strike/+server.ts", flaiover/e2e/ledger.e2e.ts]
    test: "LedgerPreference.svelte.test.ts, asks once more and strikes; ledger.e2e.ts, the walk strikes P-03"
    by: agent-S-1141
    at: 2027-01-02T07:52:24Z
  - criterion: A failed overrule keeps what the operator typed and says why it failed
    commit: aae179c4c0a59519b7e2034e16f76d2d6845c8d6
    files: [flaiover/src/lib/components/LedgerCard.svelte, flaiover/e2e/ledger.e2e.ts]
    test: "LedgerCard.svelte.test.ts, a failure keeps what was typed and says why; ledger.e2e.ts, the refused overrule and the reload"
    by: agent-S-1141
    at: 2027-01-02T07:52:25Z
  - criterion: The navigation shows how many lines need the operator, and the page follows changes as they happen
    commit: aae179c4c0a59519b7e2034e16f76d2d6845c8d6
    files: [flaiover/src/lib/ledger.svelte.ts, flaiover/src/lib/components/LedgerBadge.svelte, flaiover/src/routes/ledger/+page.svelte, flaiover/e2e/ledger.e2e.ts]
    test: "NavRail.svelte.test.ts, ledger.svelte.test.ts beside the state; ledger.e2e.ts, a line arrives and the count follows"
    by: agent-S-1141
    at: 2027-01-02T07:52:26Z
  - criterion: With the delegate off, the page still lists what needs the operator, and says that the delegate is off
    commit: aae179c4c0a59519b7e2034e16f76d2d6845c8d6
    files: [flaiover/src/routes/ledger/+page.svelte, flaiover/e2e/ledger.e2e.ts]
    test: "ledger.svelte.test.ts, the delegate off; ledger.e2e.ts, with the delegate off"
    by: agent-S-1141
    at: 2027-01-02T07:52:27Z
---
# S-1141 The dashboard has a page for the decision ledger, where the operator opens a line for detail and overrules it

## Goal

Give the operator one page to read in place of the threads.

Each decision is one line. Opening it shows the question, the options, the reason, and the source, and there the operator can overrule it.

## Acceptance criteria

- [x] A page shows the three lists, `Needs you` first, each line with its verdict, its class, what it is about in words, and when
- [x] A line with no source or preference behind it is marked, so that the operator can find those first
- [x] Opening a line shows the card with every field the ADR's section 10 names, and a link to the thread
- [x] The operator can overrule from the card, with their answer and an optional preference, and the page says beforehand what the overrule will do in the item's state and what it cannot undo
- [x] The page lists the preferences the delegate inferred, and the operator can strike one there
- [x] A failed overrule keeps what the operator typed and says why it failed
- [x] The navigation shows how many lines need the operator, and the page follows changes as they happen
- [x] With the delegate off, the page still lists what needs the operator, and says that the delegate is off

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
- 2027-01-02T08:00:55Z: moved to validate: approved by orchestrator at 2027-01-02T07:59:54Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: aae179c4c0a59519b7e2034e16f76d2d6845c8d6
- Lane: S-1141-20270102T080056Z
- Enqueued verified: aae179c4c0a59519b7e2034e16f76d2d6845c8d6
- At: 2027-01-02T08:08:31Z

Verdict: all 8 criteria are met at aae179c4c0a59519b7e2034e16f76d2d6845c8d6, where the close-out passed; the card of an inferred preference leaves out the question, which ADR-0433 section 10 is read as naming for a decision's card (I-0641)

- 1: flaiover/src/routes/ledger/+page.svelte, flaiover/src/lib/ledger.ts, flaiover/src/routes/api/ledger/+server.ts, flaiover/src/routes/ledger/ledger.svelte.test.ts
- 2: flaiover/src/routes/ledger/+page.svelte, flaiover/src/lib/ledger.ts, flaiover/src/routes/ledger/ledger.svelte.test.ts
- 3: flaiover/src/lib/components/LedgerCard.svelte, flaiover/src/lib/components/LedgerPreference.svelte, flaiover/src/routes/ledger/+page.svelte, flaiover/src/lib/components/LedgerCard.svelte.test.ts
- 4: flaiover/src/lib/components/LedgerCard.svelte, flaiover/src/routes/api/threads/[id]/overrule/+server.ts, flaiover/src/lib/components/LedgerCard.svelte.test.ts
- 5: flaiover/src/lib/components/LedgerPreference.svelte, flaiover/src/routes/ledger/+page.svelte, flaiover/src/routes/api/preferences/[id]/strike/+server.ts, flaiover/src/lib/components/LedgerPreference.svelte.test.ts
- 6: flaiover/src/lib/components/LedgerCard.svelte, flaiover/src/lib/formdraft.ts, flaiover/src/lib/components/LedgerCard.svelte.test.ts
- 7: flaiover/src/lib/ledger.svelte.ts, flaiover/src/lib/components/LedgerBadge.svelte, flaiover/src/lib/components/NavRail.svelte, flaiover/src/routes/ledger/+page.svelte, flaiover/src/lib/ledger.svelte.test.ts
- 8: flaiover/src/routes/ledger/+page.svelte, flaiover/src/routes/ledger/ledger.svelte.test.ts
