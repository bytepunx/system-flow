---
id: I-0559
title: The validating lane's state job sends a story back when main moves during its suites on paths the story does not change
class: defect
status: closed
count: 1
cost: 25m
first_reported: 2026-12-28T19:16:30Z
last_reported: 2026-12-28T19:16:30Z
updated: 2026-12-31T08:29:02Z
---

# I-0559 The validating lane's state job sends a story back when main moves during its suites on paths the story does not change

## Description
The validating lane's state job sends a story back when main moves during its suites on paths the story does not change

## Instances

### 2026-12-28T19:16:30Z
Story: S-1057.
S-1057 entered validate at 18:56:03Z. Its state job (S-1057-20261228T185611Z) rebased it onto main and ran its suites for 19 minutes. Meanwhile, main gained 774b7b74e "chore: set the project's default agent" at 18:59:42Z, which changes only system-flow.yaml. S-1057's branch does not change system-flow.yaml. The job's last step, `flai verify S-1057 --all --suite smoke`, stopped at its sync check ("4 commits behind it, which change paths outside flai's folders: system-flow.yaml"). flai sent the story back to in-progress on TH-1656. ADR-0394 says the lane restarts only when main brings in paths that overlap the story's change; it does not send the story back. The agent then had to sync by hand (a clean rebase) and run a whole close-out again, about 20 minutes, to return the story to validate.

## Remediation

Story S-1104 remediates this issue, created from it at 2026-12-30T15:04:44Z.
Closed 2026-12-31T08:29:02Z: S-1104: the validating lane's state job gives each suite's flai verify the commit of main its rebase ran over, with --over (ADR-0426), so the suite's sync step no longer stops on a move of main the job goes on over, and an overlapping move that lands just before a suite restarts the job rather than sending the story back. TestALaneSuiteDoesNotStopOnAMoveOfMainTheJobGoesOnOver in flai/internal/serve/lane_restart_test.go reproduces it.
