---
id: I-0451
title: A story's checks run against its namespace uses main's checks list and checks_timeout_minutes, not its branch's, though the operator wants the branch to control how its namespace is tested
class: impression
status: open
count: 1
cost: 10m
first_reported: 2026-12-08T09:16:08Z
last_reported: 2026-12-08T09:16:08Z
updated: 2026-12-09T00:06:11Z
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
