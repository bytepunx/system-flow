---
id: E-0046
type: epic
nature: feature
title: A delegate role decides for the operator on every thread but credentials, and reports each decision as one line the operator can open or overrule
status: in-progress
owner: alex
created: 2026-12-31T01:36:06Z
updated: 2027-01-01T00:30:46Z
transitions:
  - to: ready
    at: 2026-12-31T08:16:12Z
    by: alex
  - to: in-progress
    at: 2027-01-01T00:30:46Z
    by: agent-S-1113
tags: [cli, dashboard, template]
topics: [orchestration, threads, roles, permissions]
usage:
  source: sum
  seconds: 380
  priced_by: harness
  turns:
    - day: 2027-01-01
      test_runs: 1
      work: 15
  models:
    - model: claude-opus-5-6
      input: 1771
      output: 37364
      cache_read: 2362020
      cache_write: 446106
      cost: 4.7956
  strategic:
    - kind: planner
      seconds: 967
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 84
          output: 40415
          cache_read: 6959745
          cache_write: 386833
          cost: 5.2952
    - kind: orchestrator
      seconds: 392
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 75
          output: 453
          cache_read: 2921401
          cache_write: 587867
          cost: 4.4875
        - model: claude-sonnet-5-6
          input: 4
          output: 22
          cache_read: 144369
          cache_write: 48524
          cost: 0.1014
cost_of_delay:
  inputs:
    time_lost_per_cycle: 8h
    by: orchestrator
    at: 2027-01-01T00:28:26Z
---
# E-0046 A delegate role decides for the operator on every thread but credentials, and reports each decision as one line the operator can open or overrule

## Outcome

The operator no longer has to answer each question for the board to move. A new role, working name **delegate**, sits where the operator sits: the orchestrator still recommends, and the delegate decides. It answers the threads that await the operator, makes the decisions they ask for, and keeps the board moving. The operator reads what it decided as short lines, opens one for more detail when they want it, and overrules one when they disagree.

When this epic is done:

1. **An ADR settles the role** (the first story): its name, what starts it, what it may decide, what stays the operator's, how it differs from the orchestrator and the assistant, and which earlier decisions it supersedes.
2. **The role exists as a role file** under `design/workflows/roles/`, with its own agent settings, so the operator can give it a different model and different access from every other role.
3. **It decides on threads that await the operator**, including confirming or overruling a recommendation, waiving a criterion, and answering a permission prompt for a protected path. Each decision cites what it rests on.
4. **Its permissions are settings of its own, one per class of decision, on by default.** The operator turns a class off on the role's settings page. No decision waits in a hold by default.
5. **Credentials stay the operator's.** The role is given none, and a question that needs one goes to the operator.
6. **A standing-preferences record** holds what the operator has decided before, in a form the role must read and cite. Where a design choice is covered by no preference, the ADR says whether the role decides or asks.
7. **A decision ledger replaces reading threads.** Three lists: needs you, decided for you, and done. Each decision is one line in fixed fields, opens to a card with the options considered, and links to its source thread. An overrule reopens the decision and records the operator's answer as a preference.
8. **A convention states the summary rules** and `flai check` enforces what it can: the verdict first, a word limit, no bare IDs, and no narrative.
9. **The overrule rate per class is measured** and shown, so the operator can judge which classes to leave on.

## Stories
- S-1113 An ADR settles the delegate role: what starts it, what it decides for the operator, its settings, its standing preferences, and its decision ledger

## Notes

### Why

The operator asked for this in the assistant's conversation on 2026-12-30, after an analysis of their answers over the 60 days before it.

- Of about 120 answered decisions on accepted stories, the operator departed from the recommendation 14 times, about 12%.
- 6 of the 14 took an alternative that had been offered. 8 were answers nobody had proposed.
- Routine decisions (host steps, acceptances, syncs, permission prompts) had no departures. The departures were on design choices in an ADR or plan (8), scope at review (3), spend or host setup (2), and one figure.
- `flai serve` confirmed 10 recommendations by the 48h timeout (ADR-0206), unread.

So a delegate that only picks the recommendation would be wrong about one time in eight, mostly on design direction. It needs the operator's preferences written down, and the operator needs a cheap way to see and reverse what it decided.

### The operator's answers so far

Given in the same conversation on 2026-12-30:

1. **A separate role**, not the assistant widened, so that its access is configured apart and it can run on the most capable model available.
2. **Credentials are the only thing it cannot decide on**, because it is given none for now. Spend and host changes are not excluded.
3. **Waivers and the `allow` on protected `.claude/` paths move to it.** Both are the operator's alone today (ADR-0408, ADR-0097).
4. **Permissions on and no holds by default.** The operator turns a class off in the role's settings. This is the assistant's reading of the answer "start with permissions and no holds in place by default with the operator needing to turn those off in this new agent's settings"; the first story confirms it.

### What it reverses

- ADR-0380's Alternatives rejected giving an agent the operator's whole authority, since one misread message could then accept or publish.
- ADR-0090 refuses a recommendation's author its own confirmation. The delegate keeps two parties on a decision: the orchestrator recommends and the delegate decides.
- ADR-0345 marks spend, host changes, and acts outside the repository for the operator alone. Under answer 2, only credentials stay so.
- ADR-0206's timeout confirms a recommendation unread. A reasoned decision by the delegate would replace it where the delegate is on.
- Permissions in this project are off by default (ADR-0380 §2). Answer 4 makes this role's on by default.
- 2026-12-31T08:16:12Z: moved to ready: follows S-1113, which moved to ready
- 2027-01-01T00:30:46Z: moved to in-progress: follows S-1113, which moved to in-progress
