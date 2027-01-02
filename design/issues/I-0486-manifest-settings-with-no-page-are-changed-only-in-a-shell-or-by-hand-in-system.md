---
id: I-0486
title: Manifest settings with no page are changed only in a shell or by hand in system-flow.yaml
class: efficiency
status: open
count: 1
first_reported: 2026-12-16T16:26:26Z
last_reported: 2026-12-16T16:26:26Z
updated: 2027-01-02T09:00:12Z
---

# I-0486 Manifest settings with no page are changed only in a shell or by hand in system-flow.yaml

## Description
Manifest settings with no page are changed only in a shell or by hand in system-flow.yaml

## Instances

### 2026-12-16T16:26:26Z
Story: S-0977.
No page changes acceptance.*, merge_queue.*, threads.remind_after and threads.remind_every, issues.story_after, prime.budget, the tests tiers, checks_timeout_minutes, the project's dashboard.*, design.*, or flai.minimum. The operator runs flai manifest set where it takes the key, or edits system-flow.yaml and commits it. The dashboard's settings already write other keys of the same file. Found while listing what the operator still does in a shell (ADR-0385); the cost of one occurrence was not measured.

## Remediation

Story S-1201 remediates this issue, created from it at 2027-01-02T09:00:12Z.
