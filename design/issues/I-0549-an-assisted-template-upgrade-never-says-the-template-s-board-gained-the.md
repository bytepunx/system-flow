---
id: I-0549
title: An assisted template upgrade never says the template's board gained the validate lane, yet it sets the lane's limit
class: defect
status: open
count: 1
first_reported: 2026-12-25T05:14:39Z
last_reported: 2026-12-25T05:14:39Z
updated: 2027-01-02T09:00:34Z
---

# I-0549 An assisted template upgrade never says the template's board gained the validate lane, yet it sets the lane's limit

## Description
An assisted template upgrade never says the template's board gained the validate lane, yet it sets the lane's limit

## Instances

### 2026-12-25T05:14:39Z
Project: spotter.
Upgrading spotter from v1.1.49 to v1.1.92 from the dashboard. Upgrade never writes a project's design/workflows/board.md (ADR-0307), and the plan's summary is meant to say that the template's board gained a state to carry over in a story (ADR-0394 choice 10). Only the in-place flai upgrade prints that: Describe is called in flai/cmd/upgrade.go alone, and the session's start in flai/internal/upgrade/session.go skips a Keep change, so neither the session's files nor its status names it. The new lock records the template's new hash, so no later upgrade says it either. The upgrade did bring validate: 1 into wip/kanban/board.md and the lane's wording, so the board named a lane it did not have, and board.wip-state warned that the next write of the board would drop the limit. The operator noticed the lane missing. spotter's board.md had not been changed since the project was made. Proposed fix: list the workflow file in the session with the states it lacks and an action that adds them, offer the template's file whole when the project never changed its own, and hold back the limit while the state is absent.

## Remediation

Story S-1216 remediates this issue, created from it at 2027-01-02T09:00:34Z.
