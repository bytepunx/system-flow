---
id: I-0558
title: Three flai tests commit or rebase with no git identity of their own, so each flai release since 1.136.2 fails in CI and is never published
class: defect
status: closed
count: 1
cost: 15m
first_reported: 2026-12-28T19:07:12Z
last_reported: 2026-12-28T19:07:12Z
updated: 2026-12-29T02:29:15Z
---

# I-0558 Three flai tests commit or rebase with no git identity of their own, so each flai release since 1.136.2 fails in CI and is never published

## Description
Three flai tests commit or rebase with no git identity of their own, so each flai release since 1.136.2 fails in CI and is never published

## Instances

### 2026-12-28T19:07:12Z
release flai failed at its Go tests for flai/v1.136.2 (run 51638655073) and flai/v1.136.3 (run 52363980491), so GoReleaser was skipped and the newest published flai is still 1.136.1. TestDesignInitAutocommit (flai/cmd/design_test.go, new in 1.136.3) fails with git's 'Author identity unknown'. TestALandingSyncsACleanIdleStoryInProgressItOverlapsOncePerHead and TestALandingLeavesADirtyOrBusyStoryInProgressAloneAndSaysWhy (flai/internal/serve/landsync_test.go) failed in both runs with the sync stopped on no conflicts; landSyncLab sets no user.name or user.email in its repository, as goStopLab in resolvejob_test.go does, so the same cause is likely but the log does not show git's words. They pass on a host with a global git identity, so no close-out catches it. Likely fix: set the identity in both labs' repositories, and run the Go test tiers with no global git identity so that a close-out finds the next one.

## Remediation
Closed 2026-12-29T02:29:15Z: fixed by S-1076: the three tests' labs set their own user.name and user.email, the host's Go tiers run go test through scripts/no-git-identity.sh with none of the host's identity, and a landing sync git stops with no path in conflict gives git's reason
