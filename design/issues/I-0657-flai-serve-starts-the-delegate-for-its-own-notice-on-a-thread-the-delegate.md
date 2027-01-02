---
id: I-0657
title: flai serve starts the delegate for its own notice on a thread the delegate decided, and flai then refuses the decision
class: defect
status: open
count: 1
first_reported: 2027-01-02T09:42:35Z
last_reported: 2027-01-02T09:42:35Z
updated: 2027-01-02T09:42:35Z
---

# I-0657 flai serve starts the delegate for its own notice on a thread the delegate decided, and flai then refuses the decision

## Description
flai serve starts the delegate for its own notice on a thread the delegate decided, and flai then refuses the decision

## Instances

### 2027-01-02T09:42:35Z
Shown by TH-1853, on flai releases that are tagged and not published. The delegate decided it at 2027-01-02T09:06:09Z. At 09:11:09Z flai serve added its notice for 1.144.2, and that entry queued the thread and started a run. `thread_decide` then refused, since the earlier decision stands.

Two rules disagree. `awaitsOperator` in `flai/internal/serve/remind.go` and `DelegateDue` in `flai/internal/roles/conditions.go` hold for the thread after any new entry. `decidable` in `flai/internal/threads/decide.go` passes over entries by flai itself, so it finds a decision with nothing written since. The run can decide nothing, and each further notice starts another. The thread also goes on awaiting the operator, though the decision left them no act.

What would stop it: both sides use one rule. Either a notice by flai serve after a standing decision starts no run and leaves the thread answered, or it asks again and the delegate may decide on it. The second matters when a notice brings a new cause, such as a release that fails on another test.

## Remediation
