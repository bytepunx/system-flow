---
id: S-1142
type: story
nature: feature
title: A convention says how a decision is summed up for the operator, and flai refuses a summary that breaks it
status: backlog
parent: E-0046
owner: alex
created: 2027-01-01T01:45:00Z
updated: 2027-01-01T01:45:56Z
transitions: []
tags: [cli, template]
topics: [communication, conventions, threads]
touches: [flai/internal/roles/baseline/delegate.md, template/root/design/workflows/roles/delegate.md, design/workflows/roles/delegate.md, design/conventions/communication.md, template/root/design/conventions/communication.md, flai/internal/threads/decide.go, flai/internal/check/check_records.go, design/system/strategic-agents.md, design/system/conventions.md, design/system/flai-cli.md, template/CHANGELOG.md]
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
    - kind: orchestrator
      seconds: 5
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 1
          output: 9
          cache_read: 66679
          cache_write: 13201
          cost: 0.1022
draft: true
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

## Notes

ADR-0433, section 11, settles how this works. Write what was built into the delegate's own subsection of `design/system/strategic-agents.md`, in place of the decision that stands there.

### Planning

- It reads ADR-0433, which is on main before the stories below are.
- It waits for S-1136 because it builds on what that story writes: `flai thread decide` and the decision entry.
- The touches are a first guess from the ADR and the code as it is. Revise them when planning.
