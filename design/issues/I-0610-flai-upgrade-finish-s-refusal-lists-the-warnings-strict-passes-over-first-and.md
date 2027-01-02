---
id: I-0610
title: flai upgrade finish's refusal lists the warnings --strict passes over first and cuts the list, so the finding that fails is never shown
class: defect
status: open
count: 1
first_reported: 2026-12-30T14:32:46Z
last_reported: 2026-12-30T14:32:46Z
updated: 2027-01-02T09:00:44Z
---

# I-0610 flai upgrade finish's refusal lists the warnings --strict passes over first and cuts the list, so the finding that fails is never shown

## Description
flai upgrade finish's refusal lists the warnings --strict passes over first and cuts the list, so the finding that fails is never shown

## Instances

### 2026-12-30T14:32:46Z
Project: broadkeep.
The operator clicked Finish on a template upgrade (1.1.92 to 1.1.105) twice. Both times the refusal showed ten wip.after-hub and touches.folder warnings, which --strict passes over, then cut the list with an ellipsis and said to run the check in the worktree. The one finding that failed, an issues.no-story warning, was never shown, so the operator could not see what to fix without a shell or the assistant. The refusal should name the findings that fail strict first, or only those.

## Remediation

Story S-1223 remediates this issue, created from it at 2027-01-02T09:00:44Z.
