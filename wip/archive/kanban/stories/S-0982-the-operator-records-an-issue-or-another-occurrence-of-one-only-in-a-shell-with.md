---
id: S-0982
type: story
nature: improvement
title: The operator records an issue, or another occurrence of one, only in a shell, with flai issue
status: done
owner: alex
created: 2026-12-17T08:26:24Z
updated: 2026-12-17T14:59:58Z
transitions:
  - to: ready
    at: 2026-12-17T14:34:42Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-17T14:34:54Z
    by: agent-S-0982
  - to: review
    at: 2026-12-17T14:58:25Z
    by: agent-S-0982
  - to: done
    at: 2026-12-17T14:59:58Z
    by: orchestrator
tags: [dashboard]
topics: [issues, dashboard]
touches: [flaiover/src/lib/issues.ts, flaiover/src/lib/issues.test.ts, flaiover/src/routes/api/issues/+server.ts, flaiover/src/routes/api/issues/issues.test.ts, "flaiover/src/routes/api/issues/[id]/bump/+server.ts", "flaiover/src/routes/api/issues/[id]/close/+server.ts", flaiover/src/lib/components/IssueReport.svelte, flaiover/src/lib/components/IssueReport.svelte.test.ts, flaiover/src/lib/components/IssueActions.svelte, flaiover/src/lib/components/IssueActions.svelte.test.ts, design/components/flaiover/src/lib/components/IssueReport.examples.json, design/components/flaiover/src/lib/components/IssueActions.examples.json, "flaiover/src/routes/docs/[...path]/+page.svelte", flaiover/src/routes/docs/docs.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md, docs/users/index.md, docs/operators/index.md, design/issues/I-0496-the-operator-records-an-issue-or-another-occurrence-of-one-only-in-a-shell-with.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 1418
  priced_by: harness
  turns:
    - day: 2026-12-17
      ceremony: 3
      work: 51
  subagents:
    - type: general-purpose
      runs: 4
      calls: 77
      cost: 2.3474
      last: 2026-12-17T14:53:14Z
  models:
    - model: claude-opus-5-5
      input: 282
      output: 78307
      cache_read: 18993354
      cache_write: 585370
      cost: 9.21
  strategic:
    - kind: planner
      seconds: 54
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 118
          output: 18851
          cache_read: 11686397
          cache_write: 174244
          cost: 4.0438
    - kind: orchestrator
      seconds: 123
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 30
          output: 251
          cache_read: 1357145
          cache_write: 136116
          cost: 0.539
        - model: claude-sonnet-5-5
          input: 6
          output: 49
          cache_read: 23172
          cache_write: 38279
          cost: 0.0517
cost_of_delay:
  inputs:
    penalty_per_week: 50
    by: orchestrator
    at: 2026-12-17T08:37:06Z
  value: 50
  by: planner-S-0982
  at: 2026-12-17T08:37:23Z
forecast:
  duration: 2h
  delivery: 2026-12-17T17:04:00Z
  basis: "Its own forecast of 2h; 2nd in the pull order with an in-progress limit of 2, behind S-0985, S-0994 and S-0241."
  by: flai
  at: 2026-12-17T14:00:07Z
finalized:
  by: alex
  at: 2026-12-17T08:26:43Z
---
# S-0982 The operator records an issue, or another occurrence of one, only in a shell, with flai issue

## Goal

This story remediates [I-0496](../../../design/issues/I-0496-the-operator-records-an-issue-or-another-occurrence-of-one-only-in-a-shell-with.md), "The operator records an issue, or another occurrence of one, only in a shell, with flai issue". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0496 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0496 is closed with `flai issue close I-0496 --reason` saying what fixed it

## Tasks
- T-4155 Add the dashboard routes that file, bump, and close an issue through flai's host methods
- T-4156 Add a Report an issue form to the Issues page
- T-4158 Record another occurrence of an issue, or close it, from the issue's own page
- T-4166 Document filing, bumping, and closing an issue from the dashboard, and take the step off the shell list
- T-4171 Close I-0496 with the reason that the dashboard now files, bumps, and closes issues

## Notes

### Planning

Proposed solution, from I-0496's one instance: flai on the host already offers `issue.new`, `issue.bump`, and `issue.close` (S-0275), and `flaiover/src/lib/server/agent.ts` lists them. Only the dashboard's side is missing. The Issues page, `design/issues/summary.md`, gains a Report an issue form. An issue's own document gains actions that record another occurrence and close it. Both call three new routes, `POST /api/issues`, `/api/issues/:id/bump`, and `/api/issues/:id/close`. flai changes nothing. Close is included because the instance names all three methods, and closing an issue is the same trip to the shell.

Touches, by source:

- Layout: `flaiover/src/routes/api/issues/+server.ts`, `issues.test.ts`, and the new `[id]/bump/+server.ts` and `[id]/close/+server.ts`, beside the existing `[id]/story/+server.ts`. Also `flaiover/src/lib/issues.ts` and its test, and the new components `IssueReport.svelte` and `IssueActions.svelte` with their tests and their examples under `design/components/flaiover/src/lib/components/`. Also `flaiover/src/routes/docs/[...path]/+page.svelte` and `docs.svelte.test.ts`, which draw the Issues page and each issue's document. S-0879 and S-0900 changed the same files to build the Issues page.
- Design: `design/system/flaiover-dashboard.md`, for the `/docs/<path>` row and the API table. `docs/users/flaiover.md`, for the Issues page. `docs/users/index.md` and `docs/operators/index.md`, which tell the operator to report with `flai issue new` and list I-0496 as a gap. ADR-0385 makes that list the one to keep.
- Declared: none. The story declared no touches.
- Co-change: `flai touches suggest` lists only hub files, `design/system/flai-cli.md`, `docs/users/flai.md`, and `docs/operators/settings.md`, that change with any flai change. This story changes no command or setting, so none was taken.
- `design/issues/I-0496-...md` and `design/issues/summary.md`, for the close the second criterion asks for. They are in flai's built-in shared set (ADR-0334).

No folder touch is kept. Every file is named.

Forecast: 2h. `flai forecast` gave 43m, from size 22, with 2 criteria and 20 touches, at 115 s a unit. That undercounts two new components, each with a jsdom test and examples, plus three routes, the page wiring, and four documents. S-0879 built one such component, with its wiring and two documents, in about 2h of agent time (7213 s).

Cost of delay: 50 USD a week. `flai cod` works it out from the input the orchestrator set on TH-1507, `penalty_per_week: 50`, the figure recommended there. It stands unchanged: I-0496 is operator friction with no story blocked, as S-0978's was at the same figure.

No `after`: S-0982 reads nothing another open story writes. S-0983, S-0984, and S-0985 each remove their own row from the same table in `docs/operators/index.md`. A trial merge judges that overlap.

### Accepted by the orchestrator

- Verified: 4ac686af2403430ff55b10f3c00651da702d5f8a
- At: 2026-12-17T14:59:58Z

Verdict: pass
- 1: flaiover/src/lib/issues.ts, flaiover/src/routes/api/issues/+server.ts, flaiover/src/routes/api/issues/[id]/bump/+server.ts, flaiover/src/routes/api/issues/[id]/close/+server.ts, flaiover/src/lib/components/IssueReport.svelte, flaiover/src/lib/components/IssueActions.svelte, flaiover/src/routes/docs/[...path]/+page.svelte, flaiover/src/lib/issues.test.ts, flaiover/src/routes/api/issues/issues.test.ts, flaiover/src/lib/components/IssueReport.svelte.test.ts, flaiover/src/lib/components/IssueActions.svelte.test.ts, flaiover/src/routes/docs/docs.svelte.test.ts
- 2: design/issues/I-0496-the-operator-records-an-issue-or-another-occurrence-of-one-only-in-a-shell-with.md, design/issues/summary.md
