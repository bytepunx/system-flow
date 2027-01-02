---
id: I-0503
title: "On ADR-0394's lane outline a story with an epic cannot move into validating: the epic follows it, and the epic's review-to-validating move needs children-closed"
class: defect
status: open
count: 1
cost: 10m
first_reported: 2026-12-18T19:08:29Z
last_reported: 2026-12-18T19:08:29Z
updated: 2027-01-02T08:59:11Z
---

# I-0503 On ADR-0394's lane outline a story with an epic cannot move into validating: the epic follows it, and the epic's review-to-validating move needs children-closed

## Description
On ADR-0394's lane outline a story with an epic cannot move into validating: the epic follows it, and the epic's review-to-validating move needs children-closed

## Instances

### 2026-12-18T19:08:29Z
Story: S-1011.
S-1011's fixture, flai/internal/workflow/testdata/validating-board.md, follows ADR-0394 §1: {from: review, to: validating, types: [epic], rules: [children-closed, criteria-ticked]}. When the last open story of an epic moves review→validating, the epic follows it (ADR-0076: up to the state the acceptance leaves from). children-closed then refuses, since the story in validating is not closed, and repo.Transition fails with "epic E-0001 cannot follow S-0001 to validating … cannot be done while S-0001 is validating", so the story's move fails as well. T-4282's tests worked around it by taking the lab story out of its epic. S-1012, which moves stories into the lane, and S-1013, which writes the lane into the template's and this repository's boards, need the epic's move into the lane without children-closed, as the baseline's epic in-progress→review has none, or the epic follow to stop before the lane.

## Remediation

Story S-1153 remediates this issue, created from it at 2027-01-02T08:59:11Z.
