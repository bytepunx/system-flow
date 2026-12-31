---
id: S-1113
type: story
nature: research
title: "An ADR settles the delegate role: what starts it, what it decides for the operator, its settings, its standing preferences, and its decision ledger"
status: backlog
parent: E-0046
owner: alex
created: 2026-12-31T01:36:22Z
updated: 2026-12-31T04:43:09Z
transitions: []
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
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 835
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 56
          output: 24655
          cache_read: 5812359
          cache_write: 279130
          cost: 3.8888
    - kind: orchestrator
      seconds: 83
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 19
          output: 132
          cache_read: 553794
          cache_write: 187693
          cost: 0.9401
draft: true
forecast:
  duration: 45m
  delivery: 2027-01-01T06:06:00Z
  basis: "Its own forecast of 45m; 25th in the pull order with an in-progress limit of 2, behind S-1098, S-1099, S-1106, S-1100, S-1107, S-1104, S-1109, S-1102, S-1105, S-1096, S-0241, S-1014, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1108, S-1110 and S-1111."
  by: flai
  at: 2026-12-31T04:43:09Z
---
# S-1113 An ADR settles the delegate role: what starts it, what it decides for the operator, its settings, its standing preferences, and its decision ledger

## Goal

The operator and flai agree on what the delegate role is before anything is built. An accepted ADR answers each choice below, with the operator's answers recorded on a thread, and the design under `design/system/` describes the role as decided. The ADR ends with the stories of E-0046 that build each part.

## Acceptance criteria

- [ ] An ADR under `design/adrs/` is accepted that decides each of these, with the alternatives considered:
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
- [ ] Each choice the ADR cannot settle alone was asked of the operator on a thread on this story, and the ADR cites the answer. The thread confirms the reading of answer 4 in E-0046's Notes.
- [ ] The design under `design/system/` has a section that says what the ADR decided and links the ADR's table of which story of E-0046 builds each part.
- [ ] The stories of E-0046 the ADR names exist as drafts.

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

Planned on 2026-12-31 by planner-S-1113. The plan is on TH-1796, and the cost of delay question on TH-1795.

- Touches:
  - `design/adrs/README.md`: declared. `flai adr new` and `flai adr accept` write the index again.
  - `design/adrs`: declared, and kept as a folder. The new ADR's file takes its number when the story runs, so no task can name it, and an ADR it supersedes gets `superseded_by`. The folder is among the manifest's shared paths, so it holds no other story.
  - `design/system/strategic-agents.md`: design and layout. It replaces the declared folder `design/system`, since the section of criterion 3 goes beside the other roles and no new file is needed.
  - Left out from `flai touches suggest`: the guides under `docs/` (37% and less), `template/CHANGELOG.md` (8%), and the conventions (4% and less). They change with the stories that build the role. `design/system/metrics.md` changes with the story that builds the overrule rate, under an ADR of its own.
- Tasks, in three layers: T-4790, then T-4791, then T-4792 and T-4793 together. The ADR is accepted in T-4792, not in T-4791, because an accepted ADR cannot be edited and its table must name the stories by ID.
- No `after`: the story reads no output of another open story from main. S-1100's ADR-0420, on what a confirmation on a permission thread means, bears on it and can be read on that story's branch.
- Topic `digest` added: the preferences record is weighed against `design/digest/`.
- Forecast 45m, raised from the 23m `flai forecast` gives for size 7 (196 s per unit over 7 done research stories). S-1030, the nearest ADR story, took 30m of agent time; S-1008 took 15m and S-1015 7m. This one settles twelve points and also drafts about nine stories.
- Delivery 2027-01-01T03:56Z is flai's playout, 27th in the pull order, with 45m in place of 23m. It counts no wait for the operator's answers in T-4791.
- Cost of delay: no value yet. `flai cod` refuses, since neither S-1113 nor E-0046 has inputs. TH-1795 recommends `time_lost_per_cycle: 8h` on E-0046.
