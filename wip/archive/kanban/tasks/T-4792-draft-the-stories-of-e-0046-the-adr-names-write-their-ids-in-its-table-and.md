---
id: T-4792
type: task
nature: research
title: Draft the stories of E-0046 the ADR names, write their IDs in its table, and accept the ADR
status: done
parent: S-1113
owner: alex
created: 2026-12-31T01:39:44Z
updated: 2027-01-01T01:46:03Z
transitions:
  - to: ready
    at: 2027-01-01T01:45:08Z
    by: agent-S-1113
  - to: in-progress
    at: 2027-01-01T01:45:09Z
    by: agent-S-1113
  - to: done
    at: 2027-01-01T01:46:03Z
    by: agent-S-1113
stream: S-1113
tags: [cli, dashboard, template]
touches: [design/adrs/README.md, design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md]
after: [T-4791]
usage:
  source: log
  seconds: 54
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 88
      output: 3933
      cache_read: 375341
      cache_write: 32871
      cost: 0.4171
---
# T-4792 Draft the stories of E-0046 the ADR names, write their IDs in its table, and accept the ADR

## Work

Criteria 1 and 4. Waits for T-4791, since the operator's answers decide which parts are built.

An accepted ADR cannot be edited, so its table must name the stories before it is accepted. Do it in this order:

1. Read E-0046's stories with `item_get`. Another planner may have drafted some since: use those, and draft only what is missing.
2. Create each missing story with `item_new`, `draft` true, parent E-0046, with its goal, criteria, nature, tags, topics, and the files it changes. Together they cover outcomes 2 to 9 of E-0046. Give one `after` on S-1113 only when it reads this ADR, and name S-1113 with the reason in its Notes.
3. Size each as one increment, as `work-management.md` says. Give each that changes the design a section of its own to write, as `documentation.md` asks. Leave tasks, forecasts, and values to the planner.
4. Write each ID in the ADR's table `The stories that build it`, and accept the ADR with `flai adr accept`.

Expect stories for these parts, as the ADR settles them:

- the role file, its agent, its host action, and what starts it;
- the classes, on by default, and their switches on the role's settings page;
- the guard, `flai thread confirm`, waivers, and the permission prompt taking its decision;
- the credentials mark, and what becomes of `confirm_after`;
- the preferences record, with the initial entries;
- the ledger in flai, and the overrule;
- the ledger's page in the dashboard;
- the summary rules as a convention, and their check;
- the overrule rate, with its metrics ADR.

## Done when

- Every row of the ADR's table names a story of E-0046 that exists and was created as a draft, and every outcome from 2 to 9 has a row.
- The ADR is accepted, and `design/adrs/README.md` lists it as accepted.
- `flai check --strict` and the markdown lint pass.

## Notes
