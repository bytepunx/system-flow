---
id: S-1142
type: story
nature: feature
title: A convention says how a decision is summed up for the operator, and flai refuses a summary that breaks it
status: ready
parent: E-0046
owner: alex
created: 2027-01-01T01:45:00Z
updated: 2027-01-01T03:20:53Z
transitions:
  - to: ready
    at: 2027-01-01T03:02:07Z
    by: alex
tags: [cli, template]
topics: [communication, conventions, threads, roles, mcp]
touches: [flai/internal/roles/baseline/delegate.md, template/root/design/workflows/roles/delegate.md, design/workflows/roles/delegate.md, design/conventions/communication.md, template/root/design/conventions/communication.md, flai/internal/threads/decide.go, flai/internal/check/check_records.go, design/system/strategic-agents.md, design/system/conventions.md, design/system/flai-cli.md, template/CHANGELOG.md, flai/internal/threads/summary.go, flai/internal/threads/summary_test.go, flai/internal/threads/decide_test.go, flai/cmd/thread_decide.go, flai/cmd/thread_decide_test.go, flai/internal/mcpserver/thread_decide.go, flai/internal/mcpserver/thread_decide_test.go, docs/users/flai-reference.md, flai/internal/check/decision_summary_test.go, flai/internal/check/scope.go, flai/internal/check/scope_test.go, design/conventions/README.md, template/root/design/conventions/README.md, flai/internal/roles/baseline_test.go, docs/users/flai.md]
after: [S-1136]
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
      seconds: 247
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 42
          output: 28641
          cache_read: 2877963
          cache_write: 193667
          cost: 2.6979
    - kind: orchestrator
      seconds: 210
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 37
          output: 195
          cache_read: 1705300
          cache_write: 291315
          cost: 2.5525
cost_of_delay:
  value: 60.45
  by: planner-S-1142
  at: 2027-01-01T02:49:37Z
forecast:
  duration: 1h
  delivery: 2027-01-01T16:07:00Z
  basis: "Its own forecast of 1h; 9th in the pull order with an in-progress limit of 2, behind S-1134, S-1014, S-1135, S-1137, S-1136, S-1138, S-1139, S-1140 and S-1141."
  by: flai
  at: 2027-01-01T03:20:53Z
finalized:
  by: orchestrator
  at: 2027-01-01T02:51:48Z
---
# S-1142 A convention says how a decision is summed up for the operator, and flai refuses a summary that breaks it

## Goal

Make each line of the ledger readable on its own, by an operator who has not seen the thread.

flai can hold a summary to what can be counted: a verdict in a field of its own, its length, and its IDs. The refusal comes when the text is written, while the agent that wrote it can still shorten it.

## Acceptance criteria

- [ ] The communication convention has a section `Decision summaries` with the four rules of the ADR's section 11, each with its reason, in the template and here
- [ ] `flai thread decide` refuses a decision with no verdict, a verdict over 25 words or with an ID in it, or a reason over 120 words, and says which rule and by how much
- [ ] `flai check` reports `threads.decision-summary` on an entry that breaks a rule, an ID with no words beside it included, and passes over entries that are no decision
- [ ] The delegate's role file gives one good and one bad summary, and says to leave out how it got there

## Tasks
- T-4939 The threads package holds the summary rules in one place, and refuses a decision whose verdict or reason breaks one
- T-4940 The communication convention has the section Decision summaries, with the four rules and the reason for each
- T-4941 flai thread decide and thread_decide state the summary rules in their help, and refuse a decision that breaks one before anything is written
- T-4942 flai check reports threads.decision-summary on a decision that breaks a summary rule, and stops no close-out for it
- T-4943 The delegate's role file shows one good summary and one bad one, and says to leave out how it got there
- T-4944 The design, the guide, and the changelog say how a decision is summed up, what flai refuses, and what flai check reports

## Notes

ADR-0433, section 11, settles how this works. Write what was built into the delegate's own subsection of `design/system/strategic-agents.md`, in place of the decision that stands there.

### Planning

Planned on 2027-01-01 by planner-S-1142.

- **After.** S-1136 writes what this one reads: `flai thread decide`, the decision entry with its fields as data, and the delegate's role file with its first words on how to decide. S-1136 waits for S-1134 and S-1135, so they need no entry of their own. ADR-0433 is on main.
- **Beside S-1137, S-1138, S-1139, and S-1140.** None reads what this one writes, nor the reverse, so none waits. S-1137 adds four forms of a decision, S-1138 the entry by which the delegate leaves a thread, and S-1140 the overrule. This story holds the forms on main to the rules and passes over the other two. They change `decide.go`, the command, and the role file as well, so the later to land may have a conflict to settle, or a test's text to shorten.
- **Touches, all files and no folder.**
  - Declared: the 11, kept.
  - Design, from ADR-0433 section 11: `summary.go` in the threads package, one copy of the rules for the refusal and the check, and the tests of it and of `decide.go`.
  - Layout, for the command: `thread_decide.go` and its test in `flai/cmd` and in `flai/internal/mcpserver`, which state the limits. S-1136 writes all four.
  - Layout, for the check: `decision_summary_test.go`, and `scope.go` with its test, which lists the rules a check scoped to a story leaves out.
  - Layout, for the convention and the role file: the two README files of the conventions, whose line names what the file covers, and `baseline_test.go`.
  - Co-change, from `flai touches suggest`: `docs/users/flai.md` (61%), whose guide to `flai check` counts the warnings `--strict` passes over, and `docs/users/flai-reference.md` (18%), which is generated from the command's help.
  - Left out of it: `docs/operators/index.md` and `settings.md`, since the operator does nothing new and no setting is added; `workflow.md`; `flaiover-dashboard.md` and `docs/users/flaiover.md`, since no page changes; `design/adrs/README.md`, since ADR-0433 is written; `work-management.md` and `strategic-agents.md` among the conventions, since the section stands in `communication.md`; and `template/template.yaml`, which a release changes.
- **The check advises.** An entry on a thread is not rewritten, so a finding that failed `--strict` would stop every close-out for good. T-4942 makes it a warning that `--strict` passes over.
- **Topics.** `roles` and `mcp` added, for the role file and the tool.
- **Forecast, 1h.** As `flai forecast` gives it for 4 criteria and 26 touches. It was 30m for the 11 touches declared. It stands: S-1100, S-0856, S-0929, and S-0965, which changed how a thread is judged or added an advisory rule to `flai check`, took 29m, 40m, 1h08m, and 1h17m.
- **Delivery, 2027-01-03T12:05Z.** As `flai forecast` gives it, 37th in the pull order, behind S-1136. flai plays it out again after each acceptance.
- **Cost of delay, 60.45 USD a week.** As `flai cod` works it out: this story's 1h of the 19h51m its epic's ten open stories are forecast at, times the epic's 1,200. The input, 8h lost each week, is the operator's, on E-0046. It was 31.01 before the touches were planned, and moves again when S-1143 is.
- **What can go wrong.** A summary can keep every rule that is counted and still say little. The role file's examples and the operator's overrule are what help there.
