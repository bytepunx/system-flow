---
id: I-0636
title: The delegate may add a preference from a thread where the operator only said that an act is done
class: defect
status: open
count: 1
first_reported: 2027-01-01T16:26:21Z
last_reported: 2027-01-01T16:26:21Z
updated: 2027-01-02T09:00:56Z
---

# I-0636 The delegate may add a preference from a thread where the operator only said that an act is done

## Description
The delegate may add a preference from a thread where the operator only said that an act is done

## Instances

### 2027-01-01T16:26:21Z
Story: S-1139.
`flai preference add` lets the delegate infer a rule from a thread that holds a decision of its own with an entry of the operator's after it (`OperatorAnsweredDecision` in `flai/internal/threads/decide.go`). Since S-1138 a decision can leave the operator an act, and their "done" or their resolve ends its wait. That entry reverses nothing, and still counts, as any reply after a decision did before. The command's help says that the delegate infers only from an answer that reversed a decision, which the role file asks and flai does not enforce. Skipping every decision with an act would be wrong, since the operator may answer one of those otherwise too. What an overrule is has to be recorded for flai to tell, as S-1140's `flai thread overrule` would. Found by the review of S-1139's rebase onto S-1138.

## Remediation

Story S-1233 remediates this issue, created from it at 2027-01-02T09:00:56Z.
