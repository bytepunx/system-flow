---
id: I-0495
title: Old images, agent cache folders, and a held dashboard port are cleared up only in a shell
class: efficiency
status: open
count: 1
first_reported: 2026-12-16T16:27:09Z
last_reported: 2026-12-16T16:27:09Z
updated: 2026-12-17T08:26:25Z
---

# I-0495 Old images, agent cache folders, and a held dashboard port are cleared up only in a shell

## Description
Old images, agent cache folders, and a held dashboard port are cleared up only in a shell

## Instances

### 2026-12-16T16:27:09Z
Story: S-0977.
The runbooks delete.md and agent-container.md have the operator remove old flaiover and agent images with docker image rm and a story's .flai-cache/agents folder with rm, and the operators guide has them find and stop a docker-proxy that holds the dashboard's port. The Images page makes agent images and removes none. Found while listing what the operator still does in a shell (ADR-0385); the cost of one occurrence was not measured.

## Remediation

Story S-0983 remediates this issue, created from it at 2026-12-17T08:26:25Z.
