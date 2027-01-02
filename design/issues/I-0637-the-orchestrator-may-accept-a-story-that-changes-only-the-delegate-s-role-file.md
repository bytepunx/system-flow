---
id: I-0637
title: The orchestrator may accept a story that changes only the delegate's role file, with nobody asked
class: impression
status: open
count: 1
first_reported: 2027-01-01T18:00:30Z
last_reported: 2027-01-01T18:00:30Z
updated: 2027-01-02T09:00:58Z
---

# I-0637 The orchestrator may accept a story that changes only the delegate's role file, with nobody asked

## Description
The orchestrator may accept a story that changes only the delegate's role file, with nobody asked

## Instances

### 2027-01-01T18:00:30Z
Story: S-1137.
ADR-0433 §7 keeps the delegate's own powers with the operator, and S-1137 has the preview hold a story that changes the delegate's settings under `roles.delegate`. The role file, `design/workflows/roles/delegate.md`, is no protected path, so a story that changes it alone brings no blocker, and the orchestrator accepts it under `accept_reviews` as it did before. Beside a protected path it is the operator's. TH-1835 settled the settings and did not ask about the role file. A rule of its own beside `delegate_settings` in `flai/internal/preview/operator_only.go` would close it: `protected.DefinesRole` already names the files.

## Remediation

Story S-1234 remediates this issue, created from it at 2027-01-02T09:00:58Z.
