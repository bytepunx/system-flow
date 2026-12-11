---
id: T-4028
type: task
nature: feature
title: Ship the assistant's baseline role file, load it as a built-in role behind the assistant host action, and give it an agent block
status: backlog
parent: S-0953
owner: alex
created: 2026-12-11T19:15:43Z
updated: 2026-12-11T19:15:43Z
transitions: []
stream: S-0953
tags: [cli]
touches: [flai/internal/roles/baseline/assistant.md, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/manifest/manifest_roles.go, flai/internal/hostapi/writes_actions.go, template/root/design/workflows/roles/assistant.md, design/workflows/roles/assistant.md]
after: [T-4027]
---
# T-4028 Ship the assistant's baseline role file, load it as a built-in role behind the assistant host action, and give it an agent block

## Work

Write the assistant's baseline definition, `flai/internal/roles/baseline/assistant.md`: how it works through the project's MCP tools, what it may and may not do, and that it asks before any write the operator did not ask for. Load it in `flai/internal/roles/roles.go` as a built-in role with the action `assistant`, add that host action beside the others in `flai/internal/hostapi/writes_actions.go`, give it the agent block `assistant.agent` with `enabled` in `flai/internal/manifest/manifest_roles.go`, and add its role file, marker and empty project section, to the template and to this repository. Waits for T-4027, whose decision it implements; runs beside T-4029, with no file in common.

## Done when

`roles_test.go` covers the baseline loaded, the project text below the marker added to its prompt, and the action; `flai check` passes on the new role files; and `flai test` passes on the changed packages and the template tier.

## Notes
