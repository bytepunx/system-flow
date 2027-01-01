---
id: S-1139
type: story
nature: feature
title: The operator's standing preferences are one document that the delegate reads on every run and cites
status: backlog
parent: E-0046
owner: alex
created: 2027-01-01T01:44:57Z
updated: 2027-01-01T01:45:53Z
transitions: []
tags: [cli, template]
topics: [orchestration, digest]
touches: [flai/internal/roles/baseline/delegate.md, template/root/design/workflows/roles/delegate.md, design/workflows/roles/delegate.md, design/system/operator-preferences.md, flai/cmd/preference.go, flai/internal/preferences/preferences.go, flai/internal/context/strategic.go, flai/internal/check/check_records.go, flai/internal/guard/guard_rules.go, design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flai.md]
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
      seconds: 6
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 1
          output: 10
          cache_read: 66680
          cache_write: 13201
          cost: 0.1022
draft: true
---
# S-1139 The operator's standing preferences are one document that the delegate reads on every run and cites

## Goal

Write down what the operator has decided before, so that the delegate decides as they would.

The operator departed from a recommendation in about one decision of eight, mostly on design. A delegate that only follows recommendations would be wrong as often. The preferences are rules drawn from those answers, few enough to read each time.

## Acceptance criteria

- [ ] `design/system/operator-preferences.md` holds numbered entries, each with its rule in one sentence, when it applies, the threads it came from, and whether it was `stated` or `inferred`
- [ ] It starts with the six entries of the ADR's section 9, each checked against the operator's own words on the threads it names
- [ ] `flai preference` lists, adds, and strikes an entry, and only the operator and the delegate can write one; the delegate's are always `inferred`, and it can strike none
- [ ] Every run of the delegate has all entries in its pack, whole, and a decision can cite one by its number, which flai checks
- [ ] The role file says which entry wins when two disagree, and what to do on a design choice none covers, as the ADR's section 9 does
- [ ] The curator neither absorbs nor compacts the record, and a project without one behaves as if it were empty
- [ ] `flai check` reports an entry with no thread, a repeated number, or a field missing

## Tasks

## Notes

ADR-0433, section 9, settles how this works. Write what was built into the delegate's own subsection of `design/system/strategic-agents.md`, in place of the decision that stands there.

### Planning

- It reads ADR-0433, which is on main before the stories below are.
- It waits for S-1136 because it builds on what that story writes: `flai thread decide` and the decision entry.
- The touches are a first guess from the ADR and the code as it is. Revise them when planning.
