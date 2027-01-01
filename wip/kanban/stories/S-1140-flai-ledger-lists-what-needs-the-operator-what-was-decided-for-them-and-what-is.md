---
id: S-1140
type: story
nature: feature
title: flai ledger lists what needs the operator, what was decided for them, and what is done, and flai thread overrule reverses a decision
status: backlog
parent: E-0046
owner: alex
created: 2027-01-01T01:44:58Z
updated: 2027-01-01T01:51:55Z
transitions: []
tags: [cli]
topics: [threads, orchestration]
touches: [flai/internal/roles/baseline/delegate.md, template/root/design/workflows/roles/delegate.md, design/workflows/roles/delegate.md, flai/cmd/ledger.go, flai/cmd/thread_overrule.go, flai/internal/ledger/ledger.go, flai/internal/threads/threads.go, flai/internal/sendback/sendback.go, flai/internal/hostapi/reads.go, flai/internal/hostapi/writes_streams.go, flai/internal/guard/guard_rules.go, design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flai.md]
after: [S-1136, S-1139]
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
      seconds: 21
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 3
          output: 22
          cache_read: 162783
          cache_write: 48955
          cost: 0.271
        - model: claude-sonnet-5-6
          input: 1
          output: 16
          cache_read: 12849
          cache_write: 12819
          cost: 0.0136
draft: true
---
# S-1140 flai ledger lists what needs the operator, what was decided for them, and what is done, and flai thread overrule reverses a decision

## Goal

Let the operator see what the delegate decided without reading threads, and reverse what they disagree with.

The ledger is worked out from the threads, so it cannot disagree with them. An overrule does what the state of the work needs: it starts an agent again, sends a story back, or drafts a new story.

## Acceptance criteria

- [ ] `flai ledger` prints the three lists of the ADR's section 10, and `--json` gives each line's fixed fields and its card
- [ ] A thread the delegate could not decide, or failed to decide, is under `Needs you` with the reason
- [ ] `flai thread overrule` writes the operator's answer, marked as an overrule and naming the decision, and only the operator can run it
- [ ] An overrule on an item that waits or is in progress reopens the thread and starts its agent again; on a story in review or validating it also sends the story back with the reason
- [ ] An overrule on an item that is done is written on its thread, which stays resolved, and makes a draft remediation story that quotes the decision and the overrule
- [ ] An overruled waiver is removed unless the item is done, and an overruled `allow` names the files written under it; an overruled agreement to an acceptance is withdrawn
- [ ] An overrule on a cancelled item is written on its thread and does nothing more, and one on a document's thread reopens it and makes a draft story for the change
- [ ] An overrule can carry a preference in the operator's words, which is written as `stated`; without one, the delegate is started to infer it
- [ ] The ledger lists each preference the delegate inferred in the last 30 days, and the operator can strike it from there
- [ ] The host API serves the ledger, the overrule, and the striking of a preference to the dashboard

## Tasks

## Notes

ADR-0433, section 10, settles how this works. Write what was built into the delegate's own subsection of `design/system/strategic-agents.md`, in place of the decision that stands there.

### Planning

- It reads ADR-0433, which is on main before the stories below are.
- It waits for S-1136 because it builds on what that story writes: `flai thread decide` and the decision entry.
- It waits for S-1139 because it builds on what that story writes: the preferences record.
- The touches are a first guess from the ADR and the code as it is. Revise them when planning.
