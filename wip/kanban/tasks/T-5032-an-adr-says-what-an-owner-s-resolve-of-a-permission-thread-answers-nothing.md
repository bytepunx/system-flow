---
id: T-5032
type: task
nature: remediation
title: "An ADR says what an owner's resolve of a permission thread answers: nothing without a reason, and what the reason says with one"
status: backlog
parent: S-1164
owner: alex
created: 2027-01-02T11:49:48Z
updated: 2027-01-02T11:53:27Z
transitions: []
stream: S-1164
tags: [cli]
touches: [design/adrs/README.md]
---
# T-5032 An ADR says what an owner's resolve of a permission thread answers: nothing without a reason, and what the reason says with one

## Work

It waits for no task: the code and the guides are written to what this ADR decides.

Write the ADR with `flai adr new`, refining ADR-0097, on who may answer, ADR-0420, on what a confirmation answers, and ADR-0124, on the thread an unanswered write leaves. ADR-0420 § Consequences left this cause to a decision of its own. The delegate confirmed the plan for the operator on TH-1897 at 2027-01-02T11:53:13Z, so the ADR is accepted from the start and names that decision in its Context. An overrule by the operator there replaces the points below.

It decides:

1. An owner's resolve with no reason, the entry `Resolved.` that the dashboard's Resolve button writes, is no answer. flai wrote the words, not the owner. The owner's first entry after it that does answer is the answer, so `allow` after it lets the write through.
2. An owner's resolve with a reason is read by the reason, as a reply of the same words is. `Resolved: allow` lets the write through, and `Resolved: wrong file` refuses it with `wrong file` as the reason.
3. When an owner's resolve with no reason is the newest entry while the write is held, the asking agent adds one entry that says so and asks for a plain `allow`. That opens the thread again, as ADR-0420 § 8 does after a confirmation that is no answer. It does so once per hold.
4. A write that ends unanswered with its thread resolved, whoever resolved it, is refused with words that say so: the thread is resolved without an answer, and the same write made again asks on a new thread. flai looks for an earlier ask among the open threads alone, as today, so an allow is never taken twice.
5. What stays: who may answer, the first entry that answers wins, a decision of the delegate's, and an overrule (ADR-0433).

Name as rejected: taking the owner's newest entry, the issue's other remedy, which would change which answer wins between an owner and the delegate (ADR-0433 § 5); reading a resolve with no reason as a refusal, as today; and reading it as an allow, which would let a write through without a word of the owner's.

## Done when

- [ ] The ADR is `accepted`, refines the three ADRs, decides each point above, names TH-1897, and gives the three rejected alternatives with their reasons.
- [ ] `design/adrs/README.md` lists it.
- [ ] `flai check --strict` and the markdown lint pass on it.

## Notes
