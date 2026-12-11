---
id: T-3948
type: task
nature: remediation
title: The roles, conventions, design, and docs say where a question about a finished story goes
status: done
parent: S-0929
owner: alex
created: 2026-12-11T01:06:37Z
updated: 2026-12-11T01:44:06Z
transitions:
  - to: ready
    at: 2026-12-11T01:43:58Z
    by: agent-S-0929
  - to: in-progress
    at: 2026-12-11T01:43:58Z
    by: agent-S-0929
  - to: done
    at: 2026-12-11T01:44:06Z
    by: agent-S-0929
stream: S-0929
tags: [flai]
touches: [design/conventions/work-management.md, design/conventions/strategic-agents.md, template/root/design/conventions/work-management.md, template/root/design/conventions/strategic-agents.md, template/CHANGELOG.md, design/workflows/roles/curator.md, design/workflows/roles/orchestrator.md, template/root/design/workflows/roles/curator.md, template/root/design/workflows/roles/orchestrator.md, flai/internal/roles/baseline/curator.md, flai/internal/roles/baseline/orchestrator.md, design/system/flai-cli.md, design/system/kluster.md, design/system/strategic-agents.md, design/system/pushing-from-the-board.md, docs/users/flai.md, docs/users/flaiover.md]
after: [T-3946, T-3947]
usage:
  source: log
  seconds: 8
  estimated: true
  priced_by: harness
  models: []
---
# T-3948 The roles, conventions, design, and docs say where a question about a finished story goes

## Work

The role files, the conventions, the design, and the docs say what the code does, and an ADR records it.

## Done when

No role, convention, or document tells an agent to open a thread on a finished story, here or in `template/`.

## Notes

Waits for the two tasks whose behaviour it describes.
