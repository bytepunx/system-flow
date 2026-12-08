---
id: I-0424
title: flai stream sync rebases a story's branch under its own running close-out job, so the job runs its tiers over a tree that changes beneath it
class: defect
status: open
count: 1
cost: 25m
first_reported: 2026-11-29T00:07:39Z
last_reported: 2026-11-29T00:07:39Z
updated: 2026-12-08T08:46:49Z
---

# I-0424 flai stream sync rebases a story's branch under its own running close-out job, so the job runs its tiers over a tree that changes beneath it

## Description
flai stream sync rebases a story's branch under its own running close-out job, so the job runs its tiers over a tree that changes beneath it

## Instances

### 2026-11-29T00:07:39Z
Story: S-0813.
S-0813's close-out job S-0813-20261128T220727Z, held for flai serve's upgrade, started at 6f64144 at 22:07. At 22:13 the story's agent, answering an overlapped change after S-0814's acceptance, ran flai stream sync S-0813, which rebased the branch to c39b580 in the same worktree without refusing or naming the running job. The job's integration tier then failed after 11m42s on S-0814's symbols in hostapi (undefined workitem.BoardRuns, BoardVerify, BoardVerifyAt, BoardSuites, verifySuitesOf): main's files arrived mid-run. The run was wasted and a new close-out was needed. flai stream sync, like flai task done, could refuse while a close-out or rebase and resolve job of the story runs, as a close-out is refused while a state job runs.

## Remediation

Story S-0889 remediates this issue, created from it at 2026-12-08T08:46:49Z.
