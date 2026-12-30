---
id: I-0528
title: flai serve's review state job rebases a story's branch before its cluster steps, and kluster.AtHead counts no deploy whose commit the rebase took out of the head's history, so a main commit that changes only wip/ redeploys the namespace in place
class: efficiency
status: closed
count: 1
cost: 33m
first_reported: 2026-12-24T06:06:25Z
last_reported: 2026-12-24T06:06:25Z
updated: 2026-12-30T17:15:04Z
---

# I-0528 flai serve's review state job rebases a story's branch before its cluster steps, and kluster.AtHead counts no deploy whose commit the rebase took out of the head's history, so a main commit that changes only wip/ redeploys the namespace in place

## Description
flai serve's review state job rebases a story's branch before its cluster steps, and kluster.AtHead counts no deploy whose commit the rebase took out of the head's history, so a main commit that changes only wip/ redeploys the namespace in place

## Instances

### 2026-12-24T06:06:25Z
Project: system-flow.
Transferred from the authstar project, where it was I-0104, worked by authstar's story S-0123 (not this project's S-0123), as authstar's D-0107 asks for a defect in flai. Cause, read on system-flow's main at 3e8c096c3: when a story enters review, flai serve's state job for the review state rebases its branch onto main before its cluster steps (flai/internal/serve/statejob.go, plan and runRebase). kluster.AtHead (flai/internal/kluster/evidence.go) then judges the recorded deploy: it runs git merge-base --is-ancestor <deployed commit> <head> before it diffs anything, and answers not at the head when that fails ('the branch was rebased or reset since'). After a rebase the deployed commit is never an ancestor of the new head, so the tree diff, which would pass a change only under design/, docs/, or wip/ (headFolders), is never reached, and flai serve redeploys the namespace in place and runs the checks again. Reproduction, from authstar's three instances: S-0116 deployed and checked s-0116 fresh at 4b1215a3; main's only commit beyond the branch was 375f65ca, changing wip/agents/index.md alone; the move to review at 2026-12-16T00:19:03Z rebased the branch to 75c94781 at 00:19:10Z, and the review redeployed s-0116 in place. S-0105 passed 35/0 at c9751b7, the move to review rebased it over a wip-only main commit to 5b46023, and s-0105 was redeployed in place. S-0109 passed 26/0 at d515132, was rebased onto 4f8838e, and s-0109 was redeployed in place. Each time the tree diff between the two heads held no path outside wip/, design/, and docs/. While authstar's I-0092 stood, each second golden-path run failed and sent the story back; since authstar fixed I-0092 the redeploy passes, so each occurrence now costs one redeploy and checks run, 15 to 50 minutes of cluster time. Fix to build: judge by the diff between the deployed commit's tree and the head's tree, whatever their ancestry, since what a deploy builds is a tree, not a history: drop the --is-ancestor gate in AtHead (or keep it only to choose the message) and count the deploy at the head when git diff --name-only <deployed> <head> lists no path outside headFolders; a test rebases a branch over a main commit that changes only wip/ and expects AtHead true with Exact false. Workaround in authstar until it ships (its D-0179): sync before a fresh deploy, and move to review only while the branch holds main. Cost: 33m on average per occurrence over authstar's three.

## Remediation

Story S-1101 remediates this issue, created from it at 2026-12-30T12:33:07Z.
Closed 2026-12-30T17:15:04Z: Fixed by S-1101 and ADR-0423: kluster.AtHead judges a namespace's record by the paths that differ between its commit's tree and the head's, whatever a rebase did to the history between them, so a rebase over a commit of main that changed only design/, docs/, or wip/ deploys and checks nothing again. TestAStateJobsRebaseOverOnlyWipDeploysNothingAgain and TestAStoryRebasedOverOnlyWipIsNotDeployedAgain (flai/internal/serve) reproduce the cause, and TestAtHeadAfterARealRebase (flai/internal/kluster) shows it with git itself. The authstar project can drop its workaround, its D-0179, once its host runs a flai release with this fix.
