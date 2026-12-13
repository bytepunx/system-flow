---
id: T-4028
type: task
nature: feature
title: Ship the assistant's baseline role file, load it as a built-in role behind the assistant host action, and give it an agent block
status: done
parent: S-0953
owner: alex
created: 2026-12-11T19:15:43Z
updated: 2026-12-12T23:52:10Z
transitions:
  - to: ready
    at: 2026-12-12T22:58:36Z
    by: agent-S-0953
  - to: in-progress
    at: 2026-12-12T22:58:36Z
    by: agent-S-0953
  - to: done
    at: 2026-12-12T23:52:10Z
    by: agent-S-0953
stream: S-0953
tags: [cli]
touches: [flai/internal/roles/baseline/assistant.md, flai/internal/roles/baseline.go, flai/internal/roles/roles.go, flai/internal/roles/baseline_test.go, flai/internal/manifest/manifest.go, flai/internal/manifest/manifest_roles.go, flai/internal/manifest/settings.go, flai/internal/manifest/settings_test.go, flai/internal/hostapi/writes_actions.go, flai/internal/agentimage/agentimage.go, flai/internal/check/roles_test.go, flai/cmd/role_test.go, flai/cmd/check_stats_test.go, flai/cmd/serve_actions_test.go, template/root/design/workflows/roles/assistant.md, design/workflows/roles/assistant.md, docs/operators/settings.md, docs/users/flai-reference.md]
after: [T-4027]
usage:
  source: log
  seconds: 3214
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 802
      output: 86878
      cache_read: 15417747
      cache_write: 701602
      cost: 8.7134
---
# T-4028 Ship the assistant's baseline role file, load it as a built-in role behind the assistant host action, and give it an agent block

## Work

Implement ADR-0373 § 1 and § 2. Write the assistant's baseline role file, `flai/internal/roles/baseline/assistant.md`: `name: assistant`, `role: assist`, `action: assistant`, `trigger: [asked]`, `item: none`, `works_story: false`, `charge: none`, no `start`, a definition whose tools are the read tools and the writes the operator may ask for, `files: []`, and a body that says how it answers through the project's MCP tools, names its sources, and asks before any write the operator did not ask for, then the marker and an empty project section. Add `assistant` to the built-in roles (`baselineNames`, `BuiltinActions`), the host action `assistant` beside `curate` in `flai/internal/hostapi/writes_actions.go`, and the agent block `assistant.agent` with `enabled` in the manifest (`Assistant` block, `builtinAgents`, the settings catalogue), so that it is listed with the project's agents and counted in `used_by`. Copy the role file to the template and to this repository. Update every list of the four built-in roles that a fifth breaks (tests in `check`, `cmd`, and `agentimage`), and add the settings-index rows for `assistant.agent`, its `enabled`, and the `assistant` host action, regenerating the reference where a flag or key changes it (D-0711, D-0460). Waits for T-4027, whose decision it implements; runs beside T-4029, with no file in common.

## Done when

`roles_test.go` and `baseline_test.go` cover the baseline loaded, the project text below the marker added to its definition's prompt, and the action; the manifest's tests cover `assistant.agent` and its `enabled`; `flai check` passes on the new role files; and `flai test` passes on the changed packages, the settings index, and the template tier.

## Notes
