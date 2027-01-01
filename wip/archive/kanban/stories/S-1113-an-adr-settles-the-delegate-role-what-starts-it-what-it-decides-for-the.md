---
id: S-1113
type: story
nature: research
title: "An ADR settles the delegate role: what starts it, what it decides for the operator, its settings, its standing preferences, and its decision ledger"
status: done
parent: E-0046
owner: alex
created: 2026-12-31T01:36:22Z
updated: 2027-01-01T01:58:43Z
transitions:
  - to: ready
    at: 2026-12-31T08:16:12Z
    by: alex
  - to: in-progress
    at: 2027-01-01T00:30:46Z
    by: agent-S-1113
  - to: review
    at: 2027-01-01T01:53:27Z
    by: agent-S-1113
  - to: validate
    at: 2027-01-01T01:57:30Z
    by: flai
  - to: done
    at: 2027-01-01T01:58:43Z
    by: orchestrator
blocked:
  - from: 2027-01-01T00:30:50Z
    until: 2027-01-01T00:32:17Z
    reason: awaiting the operator on TH-1796
  - from: 2027-01-01T00:36:54Z
    until: 2027-01-01T01:41:47Z
    reason: awaiting the operator on TH-1829
tags: [cli, dashboard, template]
topics: [orchestration, threads, roles, permissions, digest]
touches: [design/adrs, design/adrs/README.md, design/system/strategic-agents.md]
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
  seconds: 1077
  priced_by: harness
  turns:
    - day: 2027-01-01
      test_runs: 6
      hand_edits: 3
      work: 35
  subagents:
    - type: verifier
      runs: 3
      calls: 23
      cost: 1.4492
      last: 2027-01-01T01:52:22Z
  models:
    - model: claude-opus-5-6
      input: 1829
      output: 81344
      cache_read: 7762044
      cache_write: 679781
      cost: 8.6249
    - model: claude-sonnet-5-6
      input: 52
      output: 38921
      cache_read: 1978400
      cache_write: 344800
      cost: 1.4492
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
      seconds: 381
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 76
          output: 460
          cache_read: 3065812
          cache_write: 552702
          cost: 4.6261
        - model: claude-sonnet-5-6
          input: 14
          output: 40
          cache_read: 627262
          cache_write: 76541
          cost: 0.3717
cost_of_delay:
  inputs:
    time_lost_per_cycle: 8h
    by: alex
    at: 2027-01-01T00:26:28Z
  value: 1200
  by: planner-S-1113
  at: 2027-01-01T00:30:16Z
forecast:
  duration: 45m
  delivery: 2027-01-01T03:34:00Z
  basis: "Its own forecast of 45m; 1st in the pull order with an in-progress limit of 2, behind S-1130."
  by: flai
  at: 2027-01-01T00:30:42Z
finalized:
  by: alex
  at: 2026-12-31T08:16:09Z
evidence:
  - criterion: "An ADR under `design/adrs/` is accepted that decides each of these, with the alternatives considered:"
    commit: 9c328bf82549c86310341d5069e39823e6e7c4b7
    files: [design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md, design/adrs/README.md]
    test: "flai adr accept set it accepted; the verifier matched each listed point to its section and alternative; close-out passed at 9c328bf"
    by: agent-S-1113
    at: 2027-01-01T01:53:13Z
  - criterion: Each choice the ADR cannot settle alone was asked of the operator on a thread on this story, and the ADR cites the answer. The thread confirms the reading of answer 4 in E-0046's Notes.
    commit: 9c328bf82549c86310341d5069e39823e6e7c4b7
    files: [design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md]
    test: "TH-1829, answered by alex 2027-01-01T01:41Z, question 1 on the fourth answer; cited in the ADR's section What the operator answered"
    by: agent-S-1113
    at: 2027-01-01T01:53:13Z
  - criterion: "The design under `design/system/` has a section that says what the ADR decided and links the ADR's table of which story of E-0046 builds each part."
    commit: 9c328bf82549c86310341d5069e39823e6e7c4b7
    files: [design/system/strategic-agents.md]
    test: "section The delegate (E-0046) links the ADR's stories table; flai check --strict and the markdown tier passed at 9c328bf"
    by: agent-S-1113
    at: 2027-01-01T01:53:13Z
  - criterion: The stories of E-0046 the ADR names exist as drafts.
    commit: 9c328bf82549c86310341d5069e39823e6e7c4b7
    files: [design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md]
    test: "the ADR's table names S-1134 to S-1143; the verifier read each with draft true and parent E-0046"
    by: agent-S-1113
    at: 2027-01-01T01:53:13Z
---
# S-1113 An ADR settles the delegate role: what starts it, what it decides for the operator, its settings, its standing preferences, and its decision ledger

## Goal

The operator and flai agree on what the delegate role is before anything is built. An accepted ADR answers each choice below, with the operator's answers recorded on a thread, and the design under `design/system/` describes the role as decided. The ADR ends with the stories of E-0046 that build each part.

## Acceptance criteria

- [x] An ADR under `design/adrs/` is accepted that decides each of these, with the alternatives considered:
  - the role's name, its role file under `design/workflows/roles/` (ADR-0207), its host action, and what starts it: a thread that awaits the operator, a timer, or both;
  - how it differs from the orchestrator and the assistant, and that the orchestrator recommends while the delegate decides, so two parties stay on each decision (ADR-0090);
  - the classes of decision it makes, each a setting of its own, on by default, which the operator turns off on the role's settings page; and that no decision waits in a hold by default;
  - that it confirms or overrules a recommendation, waives a criterion (ADR-0408), and answers a permission prompt for a protected path (ADR-0097), and how flai records that the delegate did so and not the operator;
  - that credentials are the one thing it cannot decide on, how flai tells a question that needs one, and where that question goes;
  - what becomes of spend, host changes, and acts outside the repository, which ADR-0345 marks for the operator alone, and of threads opened for the operator alone;
  - what becomes of `orchestration.permissions.confirm_after` (ADR-0206) while the delegate is on;
  - the standing-preferences record: where it lives, how an operator's answer or an overrule becomes an entry, how it relates to `design/digest/`, and what the role does on a design choice no preference covers;
  - the decision ledger: its three lists (needs you, decided for you, done), the fixed fields of a line, what the card adds, and how an overrule reopens a decision, including what happens when work was already built on it;
  - the summary rules as a convention, and which of them `flai check` enforces;
  - the overrule rate per class: its definition, and whether it goes in `design/system/metrics.md`, which needs its own ADR;
  - which earlier decisions it supersedes or refines: ADR-0090, ADR-0206, ADR-0345, ADR-0380, ADR-0408, and ADR-0097 among them.
- [x] Each choice the ADR cannot settle alone was asked of the operator on a thread on this story, and the ADR cites the answer. The thread confirms the reading of answer 4 in E-0046's Notes.
- [x] The design under `design/system/` has a section that says what the ADR decided and links the ADR's table of which story of E-0046 builds each part.
- [x] The stories of E-0046 the ADR names exist as drafts.

## Tasks
- T-4790 Write the ADR, proposed, that settles the delegate role, with each choice the operator must make and its recommendation
- T-4791 Settle the ADR's choices with the operator on one thread and write each answer into the ADR
- T-4792 Draft the stories of E-0046 the ADR names, write their IDs in its table, and accept the ADR
- T-4793 The strategic agents design gains a section that says what the ADR decided about the delegate and links its table of stories

## Notes

- The operator's four answers of 2026-12-30 are in E-0046's Notes, with the 60-day figures behind the epic. They are decided; this story does not ask them again, but for the reading of answer 4.
- The initial preferences the analysis found: avoid spend and host setup where an option does without it; keep a rule strict rather than relax it; give the branch and the project control over the host and main; assume flai will run hosted; at review, ship what is built and write a story for the rest.
- The threads behind those are TH-0532, TH-0789, TH-0832, TH-0861, TH-1336, TH-1382, TH-1464, TH-1465, TH-1553, TH-1603, TH-1624, TH-1653, TH-1744, and TH-1097.
- This story changes no role file and no code.

### Planning

Planned on 2026-12-31 by planner-S-1113, and again on 2027-01-01 after the operator answered TH-1795 (cost of delay) and TH-1796 (the plan).

- Touches, unchanged by the second run:
  - `design/adrs/README.md`: declared. `flai adr new` and `flai adr accept` write the index again.
  - `design/adrs`: declared, and kept as a folder. The new ADR's file takes its number when the story runs, so no task can name it, and an ADR it supersedes gets `superseded_by`. The folder is among the manifest's shared paths, so it holds no other story.
  - `design/system/strategic-agents.md`: design and layout. It replaces the declared folder `design/system`, since the section of criterion 3 goes beside the other roles and no new file is needed.
  - Left out from `flai touches suggest`: `design/system/flai-cli.md` and `docs/users/flai.md` (29% and 28%), the other design files and guides (12% and less), `template/CHANGELOG.md` (9%), and the conventions (5% and less). They change with the stories that build the role. `design/system/metrics.md` changes with the story that builds the overrule rate, under an ADR of its own.
- Tasks, in three layers: T-4790, then T-4791, then T-4792 and T-4793 together. The ADR is accepted in T-4792, not in T-4791, because an accepted ADR cannot be edited and its table must name the stories by ID.
- The operator confirmed on TH-1796 that the one thread of T-4791 is marked for the operator alone, as an exception to ADR-0345 item 2. T-4791 now says so.
- No `after`: the story reads no output of another open story. ADR-0420, on what a confirmation on a permission thread means, is accepted and on main since S-1100 was done, and T-4790 now names it.
- Topic `digest` added: the preferences record is weighed against `design/digest/`.
- Forecast 45m, raised from the 23m `flai forecast` gives for size 7 (196 s per unit over 7 done research stories). S-1030, the nearest ADR story, took 30m of agent time; S-1008 took 15m and S-1015 7m. This one settles twelve points and also drafts about nine stories.
- Delivery 2027-01-01T03:30Z is flai's own method, 1st in the pull order, with 45m in place of 23m at its busy factor of 3.9. It counts neither the wait for the operator's answers in T-4791 nor the pull held while `validate` is full.
- Cost of delay 1,200 USD a week, as `flai cod` works it out: 8h lost per weekly cycle at 150 USD an hour. It stands as computed. The operator gave the 8h on this story, and it was set on E-0046 on the answer to TH-1795. An input of its own keeps this story at 1,200 and out of the epic's split, so the stories T-4792 drafts share the epic's 1,200 among themselves.
- 2027-01-01T01:57:30Z: moved to validate: approved by orchestrator at 2027-01-01T01:56:28Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 9c328bf82549c86310341d5069e39823e6e7c4b7
- Lane: S-1113-20270101T015731Z
- Enqueued verified: 9c328bf82549c86310341d5069e39823e6e7c4b7
- At: 2027-01-01T01:58:43Z

Verdict: all four criteria are met at 9c328bf82549c86310341d5069e39823e6e7c4b7; no finding holds the story.

- 1: design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md, design/adrs/README.md
- 2: design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md
- 3: design/system/strategic-agents.md
- 4: design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md
