---
id: I-0663
title: ADR-0440's table of the guard's floor says every session flai serve starts is refused the kluster commands, but the assistant is not
class: defect
status: open
count: 1
first_reported: 2027-01-02T12:13:50Z
last_reported: 2027-01-02T12:13:50Z
updated: 2027-01-02T12:13:50Z
---

# I-0663 ADR-0440's table of the guard's floor says every session flai serve starts is refused the kluster commands, but the assistant is not

## Description
ADR-0440's table of the guard's floor says every session flai serve starts is refused the kluster commands, but the assistant is not

## Instances

### 2027-01-02T12:13:50Z
Story: S-0997.
The orchestrator's verifier found it while checking S-0997, the story that writes ADR-0440. Section 11 of the ADR lists `flai kluster up`, `down`, `deploy`, `teardown`, and `promote` as refused to every session flai serve starts, whatever a role file or a permission says. `flai/internal/guard/guard.go` leaves the operator's assistant out: its role file judges those calls, under `use_kluster` and `manage_deployments` (S-0970). The row is right for the story's agent and every sub-agent, so it did not hold the story. S-1002, which moves the guard's grants into role files above that floor, must keep the assistant's exception. The living design and the roles README should say so, since an accepted ADR is not edited.

## Remediation
