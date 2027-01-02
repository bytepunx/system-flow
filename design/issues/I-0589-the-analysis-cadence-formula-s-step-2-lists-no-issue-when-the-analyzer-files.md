---
id: I-0589
title: The analysis-cadence formula's step 2 lists no issue when the analyzer files under its instance, since it reads the main checkout and flai writes those issues in the instance's worktree
class: defect
status: open
count: 1
first_reported: 2026-12-30T05:57:59Z
last_reported: 2026-12-30T05:57:59Z
updated: 2027-01-02T09:00:38Z
---

# I-0589 The analysis-cadence formula's step 2 lists no issue when the analyzer files under its instance, since it reads the main checkout and flai writes those issues in the instance's worktree

## Description
The analysis-cadence formula's step 2 lists no issue when the analyzer files under its instance, since it reads the main checkout and flai writes those issues in the instance's worktree

## Instances

### 2026-12-30T05:57:59Z
Story: S-1068.
The analyzer's run for S-1068 gave story S-1068 to each of its nine issue_new and issue_bump calls, so flai wrote the issues in S-1068's worktree, as continuous-improvement.md says. The formula's step 2 has `in: main`, and `scripts/flai.sh issue list --report latest --json` run there exited 0 with an empty list. The same command in the worktree, given the report's path, listed all nine. The formula also says the story's branch changes nothing, which is then untrue, and the branch's close stops on issues.no-story for each bumped issue older than issues.story_after. The instance of 2026-12-21, S-1025, had its issues in the main checkout and listed eight.

## Remediation

Story S-1219 remediates this issue, created from it at 2027-01-02T09:00:38Z.
