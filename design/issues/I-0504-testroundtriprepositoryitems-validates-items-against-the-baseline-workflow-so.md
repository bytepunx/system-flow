---
id: I-0504
title: TestRoundTripRepositoryItems validates items against the baseline workflow, so the first story accepted through the validating lane fails every close-out's integration tier
class: defect
status: closed
count: 1
cost: 20m
first_reported: 2026-12-19T22:40:18Z
last_reported: 2026-12-19T22:40:18Z
updated: 2027-01-01T00:10:38Z
---

# I-0504 TestRoundTripRepositoryItems validates items against the baseline workflow, so the first story accepted through the validating lane fails every close-out's integration tier

## Description
TestRoundTripRepositoryItems validates items against the baseline workflow, so the first story accepted through the validating lane fails every close-out's integration tier

## Instances

### 2026-12-19T22:40:18Z
Story: S-1016.
S-1016's close-out stopped at the integration tier after 14m40s on flai/internal/workitem/workitem_test.go:83: wip/archive/kanban/stories/S-1015-*.md transitions[3].to "validating" is not a state that can be entered. roundTripProblems calls Item.Validate, which judges states against the baseline workflow, while this repository's design/workflows/board.md has had the validating state since S-1013; S-1015, accepted at 20:54 today, is the first item with a validating transition. Any story whose close-out runs the integration tier stops on it. S-1016 fixes it with ValidateIn and the repository's Flow.

## Remediation

Story S-1108 remediates this issue, created from it at 2026-12-30T15:05:08Z.
Closed 2027-01-01T00:10:38Z: S-1016's commit d8f9e497e fixed the cause: roundTripProblems in flai/internal/workitem/workitem_test.go judges each item with ValidateIn and the repository's own workflow, in place of the baseline. S-1108 added TestRoundTripJudgesItemsByTheRepositorysOwnWorkflow, which reproduces this issue under -short and fails when the old check is put back; TestRoundTripRepositoryItems passes on this repository.
