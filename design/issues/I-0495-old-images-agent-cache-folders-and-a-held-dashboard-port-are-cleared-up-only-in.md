---
id: I-0495
title: Old images, agent cache folders, and a held dashboard port are cleared up only in a shell
class: efficiency
status: closed
count: 1
first_reported: 2026-12-16T16:27:09Z
last_reported: 2026-12-16T16:27:09Z
updated: 2026-12-17T17:32:35Z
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
Closed 2026-12-17T17:32:35Z: S-0983 fixed it (ADR-0393): flai host prune, and the Host page's Clean up panel through host.prune_list and host.prune behind the host host action, remove the flaiover images the dashboard does not run, the agent images no served project needs, and finished stories' agent cache folders, so the runbooks no longer send the operator to docker image rm or rm -rf. The Host page shows a dashboard whose port another process holds as port held, naming the holder and what to run; freeing it stays in a shell because it needs root (ADR-0267), the reason the shell list in docs/operators/index.md now gives.
