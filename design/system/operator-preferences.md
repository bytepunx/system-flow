---
title: The operator's standing preferences
updated: 2027-01-01
status: active
topics: [orchestration]
---

# The operator's standing preferences

The rules the delegate decides by in the operator's place, as [ADR-0433](../adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md) section 9 decides. The delegate reads every entry below on each run, and a decision cites the one it rests on by its number. Each entry is a rule for a choice. None gives the delegate a power.

`flai preference` writes this record. An entry the operator adds is `stated`. One the delegate works out from an answer that reversed a decision of its own is `inferred`, and it applies at once. Only the operator strikes an entry, which then stands under Struck and keeps its number.

When two entries disagree, a stated one wins over an inferred one, then the narrower wins, then the newer.

## Entries

### P-01

- **Rule:** Avoid spend and host setup where an option does without them.
- **Applies:** An option would cost money, or need something installed or configured on the host. This is no ban: where no option does without them, weigh them as any other cost, since the operator said "for now" and "at this time".
- **Threads:** TH-0532, TH-0789
- **Kind:** inferred
- **Since:** 2027-01-01

### P-02

- **Rule:** Keep a rule strict rather than relax it.
- **Applies:** An option would loosen a check or a gate, or accept an exception to a criterion.
- **Threads:** TH-0832, TH-1336
- **Kind:** inferred
- **Since:** 2027-01-01

### P-03

- **Rule:** Give the branch and the project control over the host and `main`.
- **Applies:** A setting could be read from more than one place. A limit that every story shares is not one: on TH-1382 the operator confirmed that it stays with `main`.
- **Threads:** TH-1382, TH-1465
- **Kind:** inferred
- **Since:** 2027-01-01

### P-04

- **Rule:** Assume flai will run hosted.
- **Applies:** An option would hold only while flai runs on the operator's own machine.
- **Threads:** TH-0861
- **Kind:** inferred
- **Since:** 2027-01-01

### P-05

- **Rule:** At review, ship what is built and write a story for the rest.
- **Applies:** A story in review lacks a part, and what is built works without it.
- **Threads:** TH-1653
- **Kind:** inferred
- **Since:** 2027-01-01

### P-06

- **Rule:** Once the operator has delegated something, they "do not want to be repeatedly asked about edge cases that can hold up work".
- **Applies:** The choice is between deciding and asking the operator again.
- **Threads:** TH-1829
- **Kind:** stated
- **Since:** 2027-01-01
