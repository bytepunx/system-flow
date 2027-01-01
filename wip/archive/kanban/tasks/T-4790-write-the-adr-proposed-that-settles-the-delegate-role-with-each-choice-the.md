---
id: T-4790
type: task
nature: research
title: Write the ADR, proposed, that settles the delegate role, with each choice the operator must make and its recommendation
status: done
parent: S-1113
owner: alex
created: 2026-12-31T01:39:26Z
updated: 2027-01-01T00:36:37Z
transitions:
  - to: ready
    at: 2027-01-01T00:31:43Z
    by: system-flow
  - to: in-progress
    at: 2027-01-01T00:31:43Z
    by: system-flow
  - to: done
    at: 2027-01-01T00:36:37Z
    by: agent-S-1113
stream: S-1113
tags: [cli, dashboard, template]
touches: [design/adrs/README.md, design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md]
usage:
  source: log
  seconds: 294
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 280
      output: 12437
      cache_read: 1186766
      cache_write: 103934
      cost: 1.3187
---
# T-4790 Write the ADR, proposed, that settles the delegate role, with each choice the operator must make and its recommendation

## Work

Criterion 1. Waits for no task. Write the ADR with `flai adr new`, status proposed, topics `orchestration`, `threads`, and `permissions`. It takes the next free number. Take the operator's four answers in E-0046's Notes as decided.

Decide every bullet of criterion 1, each under its own heading, with the alternatives. Where the ADR cannot settle one alone, write it under `Choices for the operator` with the recommendation first. Settle these points, which today's code and decisions raise:

- **Name.** `delegate` sits beside the convention `delegation.md`, which is about sub-agents. Say whether the name stays. Give the file's `name` and its `role` verb apart, as ADR-0207 §2 asks.
- **Default on.** Every permission absent from the manifest is off today (ADR-0380 §2). Say how flai reads an absent class as on for this role alone. Recommend that the host action stays off until the operator turns it on, as for every role, and that every class is on from then. That is the reading of answer 4 the thread confirms.
- **What starts it.** `awaits-orchestrator` holds for the same threads (ADR-0350). Say how the orchestrator recommends first and the delegate decides after, and what happens when the orchestrator is off or does not recommend. Say what sweeps a missed thread.
- **How its word counts.** flai takes only an owner's entry as the operator's: `OperatorName` in `flai/internal/threads/threads.go`, and ADR-0097 for a protected path. ADR-0207 §5 grants no role `flai thread confirm`, and `flai guard` refuses every agent `flai criteria waive`. Say what each accepts from the delegate, under whose name, and that no other role gains it. ADR-0420, accepted, says what a confirmation on a permission thread means: its item 5 counts only a person who may answer under ADR-0097. Say whether the delegate's confirmation becomes another that counts, and refine ADR-0420 if so.
- **Credentials.** Say how a thread is marked as needing one, by whom, and what happens to an unmarked one the delegate finds needs one.
- **Decision and act.** The delegate may decide on spend, a host change, or an act outside the repository. Say who then carries it out, since a decision alone changes nothing (ADR-0345, TH-1349).
- **What it reads is data.** ADR-0380 rejected whole authority because one misread message could accept or publish. Say what limits that here: the class switches, the citation, the ledger, and the overrule.
- **The preferences record.** Compare an entry kind in `design/digest/` with a document of its own. A new folder under `design/` needs this ADR to add it. List the five initial preferences from S-1113's Notes, each with its threads.
- **The ledger.** Compare one derived from the threads with one kept as data of its own. Say what an overrule does when the story is in progress, in review, and done.
- **The summary rules.** Start from [agent-prose.md](../../../design/system/agent-prose.md), which ranks write-time budgets. Say which rules a check can hold.
- **The overrule rate.** Define it per class, with its window and what counts as an overrule. The change to `design/system/metrics.md` and its own ADR belong to the story that builds it.

Name each earlier decision it refines or supersedes: ADR-0090, ADR-0097, ADR-0206, ADR-0207, ADR-0345, ADR-0380, ADR-0408, and ADR-0420 at least. ADR-0345's front matter still says `proposed`; say so on the thread rather than edit it. End with the section `The stories that build it`: a table of each part and the story to draft for it, with no IDs yet.

## Done when

- The ADR is in `design/adrs/`, status proposed, and listed in `design/adrs/README.md`.
- Every bullet of criterion 1 has a heading with a decision or a named choice, and the alternatives.
- Each choice for the operator has a recommendation and what each other answer would change.
- `flai check --strict` and the markdown lint pass.

## Notes
