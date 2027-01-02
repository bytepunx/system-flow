---
id: I-0650
title: Take them to main can still take a story's work that only a task's branch holds
class: defect
status: open
count: 1
first_reported: 2027-01-02T09:05:20Z
last_reported: 2027-01-02T09:05:20Z
updated: 2027-01-02T09:05:20Z
---

# I-0650 Take them to main can still take a story's work that only a task's branch holds

## Description
Take them to main can still take a story's work that only a task's branch holds

## Instances

### 2027-01-02T09:05:20Z
Shown by TH-1822, from reading the code and not reproduced. `storyHolding` in `flai/internal/hostapi/main_status.go` reads the branches under `story` and the remote ones. Commits that only a `task/T-nnnn` branch holds are therefore offered for main, past the rule that a story reaches main only when it is accepted. It needs somebody to have left the main checkout on such a commit in a shell. The fix: refuse those commits too, say in the operators' guide that a rewritten or deleted story branch is not caught, and add the missing test that main does not move when git cannot read the story branches.

## Remediation
