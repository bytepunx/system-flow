---
id: T-3955
type: task
nature: remediation
title: Record and document that flai serve plans the backlog under the orchestrator's permissions
status: done
parent: S-0940
owner: agent-S-0940
created: 2026-12-11T04:53:18Z
updated: 2026-12-11T05:28:25Z
transitions:
  - to: ready
    at: 2026-12-11T05:05:51Z
    by: system-flow
  - to: in-progress
    at: 2026-12-11T05:28:15Z
    by: system-flow
  - to: done
    at: 2026-12-11T05:28:24Z
    by: system-flow
stream: S-0940
tags: []
touches: [design/workflows/roles/orchestrator.md, template/root/design/workflows/roles/orchestrator.md, flai/internal/roles/baseline/orchestrator.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, template/CHANGELOG.md, design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/index.md, docs/operators/settings.md, design/adrs/README.md, design/system/project-manifest.md, docs/users/flaiover.md, flai/cmd/plan.go, flai/internal/harness/harness_test.go, flai/internal/manifest/settings.go, flai/internal/serve/plan.go, flai/internal/serve/replan.go]
after: [T-3954]
usage:
  source: log
  seconds: 9
  estimated: true
  priced_by: harness
  models: []
---
# T-3955 Record and document that flai serve plans the backlog under the orchestrator's permissions

## Work

Write the ADR, the design, the orchestrator's role file and convention in the template and here, and the operator's and user's documents. It waits for the first task, whose behaviour it describes.

## Done when

- [ ] The ADR, role file, convention, design, and docs say what flai serve starts and what the orchestrator still asks for

## Notes
