---
id: I-0489
title: Host settings with no page are changed only in a shell, with flai config set or the environment
class: efficiency
status: open
count: 1
first_reported: 2026-12-16T16:26:27Z
last_reported: 2026-12-16T16:26:27Z
updated: 2027-01-02T09:00:17Z
---

# I-0489 Host settings with no page are changed only in a shell, with flai config set or the environment

## Description
Host settings with no page are changed only in a shell, with flai config set or the environment

## Instances

### 2026-12-16T16:26:27Z
Story: S-0977.
mcp.bind, forges.<name>.token_env, components.idle and components.max_servers, the host's agent.auto_restarts, template.repo and template.ref, author, cache_dir, and worktrees.relative_paths are set with flai config set or by hand in ~/.flai/config.json, and LOG_LEVEL and FLAI_HOST_ADDR in the environment of flai host. No page shows or changes them. settings.md lists each with how it is changed. Found while listing what the operator still does in a shell (ADR-0385); the cost of one occurrence was not measured.

## Remediation

Story S-1204 remediates this issue, created from it at 2027-01-02T09:00:17Z.
