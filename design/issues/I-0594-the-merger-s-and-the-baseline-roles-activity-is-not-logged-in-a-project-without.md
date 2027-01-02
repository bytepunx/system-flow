---
id: I-0594
title: The merger's and the baseline roles' activity is not logged in a project without design/workflows/roles/merger.md, since Repo.ActivityKinds takes the merger from its role file alone
class: defect
status: open
count: 1
cost: 5m
first_reported: 2026-12-30T07:56:02Z
last_reported: 2026-12-30T07:56:02Z
updated: 2027-01-02T08:59:47Z
---

# I-0594 The merger's and the baseline roles' activity is not logged in a project without design/workflows/roles/merger.md, since Repo.ActivityKinds takes the merger from its role file alone

## Description
The merger's and the baseline roles' activity is not logged in a project without design/workflows/roles/merger.md, since Repo.ActivityKinds takes the merger from its role file alone

## Instances

### 2026-12-30T07:56:02Z
Story: S-1088.
Found by reading, in the review of S-1088; not reproduced by a run. `workitem.ActivityKinds` (`flai/internal/workitem/activity.go`) lists the planner, the orchestrator, the analyzer, and the curator, and `Repo.ActivityKinds` adds the merger only when the project has its role file. In a project without the file the merger still runs, from the baseline flai carries, and `logRunEnd` in `flai/internal/serve/role.go` refuses its kind as "not a strategic agent", which flai serve only warns of. Its run is then in no activity document. A fix would take the merger as a built-in kind, or add the baseline roles' names to the kinds.

## Remediation

Story S-1185 remediates this issue, created from it at 2027-01-02T08:59:47Z.
