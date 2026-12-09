---
id: I-0451
title: A story's checks run against its namespace uses main's checks list and checks_timeout_minutes, not its branch's, though the operator wants the branch to control how its namespace is tested
class: impression
status: closed
count: 1
cost: 10m
first_reported: 2026-12-08T09:16:08Z
last_reported: 2026-12-08T09:16:08Z
updated: 2026-12-09T16:21:52Z
---

# I-0451 A story's checks run against its namespace uses main's checks list and checks_timeout_minutes, not its branch's, though the operator wants the branch to control how its namespace is tested

## Description
A story's checks run against its namespace uses main's checks list and checks_timeout_minutes, not its branch's, though the operator wants the branch to control how its namespace is tested

## Instances

### 2026-12-08T09:16:08Z
Story: S-0890.
On TH-1382 the operator answered that a story's branch should control how its namespace is configured, deployed, tested, torn down, and watched for time out. S-0890 makes a story's deploy and teardown run with its branch's kluster: block whole. The checks a story's checks run gets are the top-level manifest keys checks and checks_timeout_minutes, resolved by flai serve as the host's override, else main's manifest (ADR-0341, flai/internal/serve/checks_config.go ResolveProjectChecks), not the branch's. Taking them from the branch changes that resolution, which S-0894 changes now, so S-0890 left it, as the orchestrator's recommendation on TH-1382 advised. A story that changes its checks cannot run them against its namespace before acceptance.

## Remediation

Story S-0901 remediates this issue, created from it at 2026-12-09T00:06:11Z.
Closed 2026-12-09T16:21:52Z: S-0901 (ADR-0353): a story's checks run, from flai checks run, its --job, kluster_checks, the run after a deploy, and the review's run alone, takes its commands and timeout from the host's override for the project, field by field, else from checks: and checks_timeout_minutes of system-flow.yaml at the commit it checks (the one its namespace was deployed with, else the worktree's head), read with git show, else none and 15 minutes; it never reads main's. Its namespace variables come from the kluster: block of that commit. A manifest or block there that cannot be read refuses the run naming the commit. The run's log names where its commands and timeout came from. Tests: TestAStorysChecksRunTakesTheChecksAndTimeoutOfItsBranch, TestAStorysChecksResolveFromTheOverrideElseItsCommitNeverMain, TestAStorysChecksRunGetsTheClusterOfTheBlockItsNamespaceWasDeployedWith.
