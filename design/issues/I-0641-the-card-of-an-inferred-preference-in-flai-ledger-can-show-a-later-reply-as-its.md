---
id: I-0641
title: The card of an inferred preference in flai ledger can show a later reply as its question
class: defect
status: open
count: 1
cost: 5m
first_reported: 2027-01-02T07:52:16Z
last_reported: 2027-01-02T07:52:16Z
updated: 2027-01-02T09:00:04Z
---

# I-0641 The card of an inferred preference in flai ledger can show a later reply as its question

## Description
The card of an inferred preference in flai ledger can show a later reply as its question

## Instances

### 2027-01-02T07:52:16Z
Story: S-1141.
Found by reading: in `flai/internal/ledger/card.go`, `question` looks only before the decision, and a preference's line has none, so it searches the whole thread. A reply the agent writes after the operator's answer is then given as the question. The dashboard's card for a preference leaves the question out, and links the thread.

## Remediation

Story S-1196 remediates this issue, created from it at 2027-01-02T09:00:04Z.
