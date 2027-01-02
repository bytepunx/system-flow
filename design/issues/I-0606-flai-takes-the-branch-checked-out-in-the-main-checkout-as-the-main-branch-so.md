---
id: I-0606
title: flai takes the branch checked out in the main checkout as the main branch, so sync, the review lane, resolve, send-back, accept, and the merge queue rebase stories onto any branch left there
class: defect
status: open
count: 1
cost: 15m
first_reported: 2026-12-30T14:08:38Z
last_reported: 2026-12-30T14:08:38Z
updated: 2027-01-02T08:59:08Z
---

# I-0606 flai takes the branch checked out in the main checkout as the main branch, so sync, the review lane, resolve, send-back, accept, and the merge queue rebase stories onto any branch left there

## Description
flai takes the branch checked out in the main checkout as the main branch, so sync, the review lane, resolve, send-back, accept, and the merge queue rebase stories onto any branch left there

## Instances

### 2026-12-30T14:08:38Z
Project: authstar.
Transferred from authstar's I-0123 by its story S-0153. In authstar, flai serve's review job rebased story/S-0137 onto template-upgrade, the branch then checked out in the main checkout, not main; its replace-all commit reset project files to template stubs, the rebase stopped on scripts/README.md, scripts/test.sh, and docs/contributors/index.md, and S-0137 was sent back (authstar TH-0286, TH-0287). Cause, traced at flai 1.136.29 (983ab5e0f) and system-flow beda880e6: MainBranch in flai/internal/storygit/storygit.go returns git rev-parse --abbrev-ref HEAD of the main checkout and refuses only a detached HEAD; Heads.Main returns Heads.Checked, the branch checked out. No manifest setting names the main branch. Inside storygit, sync.go takes it as the rebase base, open.go cuts story branches from it, and trial.go, diff.go, committed.go, cochange.go, and folder.go compare against it; 23 other non-test files call MainBranch or Heads.Main, among them cmd/accept.go, internal/serve/resolvejob.go, internal/serve/lane_land.go, internal/serve/autoresolve.go, internal/sendback/sendback.go, internal/mergequeue/land.go, internal/taskdone/taskdone.go, internal/verify/behindmain.go, and internal/verify/story.go. Nothing refuses or warns while the main checkout is off main (I-0490 notes the gap for publish and landing; I-0510 the same fault in the upgrade session's start). ADR-0398 keeps the upgrade branch out of the main checkout, which removes only this trigger: any other branch checked out there sends stories back the same way. Proposed fix: (1) resolve the main branch apart from the checkout's HEAD, from a manifest setting defaulting to main (or origin/HEAD's branch where set), in MainBranch and Heads.Main; (2) where an operation rebases onto main, cuts a branch from it, merges into it, or lands on it (sync, stream open, the review lane, resolve, send-back, accept, the merge queue), refuse while the main checkout has another branch checked out, naming it and the command that puts it back; (3) have flai check warn while the main checkout is off the main branch. Reproducing test: a real-git repository whose main checkout has template-upgrade, one commit ahead of main, checked out, and a story branch cut from main; flai stream sync, the review lane's rebase, the resolve job, and flai accept each rebase onto main or refuse naming template-upgrade, and none rebases the story onto template-upgrade. It fails today, since MainBranch returns template-upgrade.

## Remediation

Story S-1150 remediates this issue, created from it at 2027-01-02T08:59:08Z.
