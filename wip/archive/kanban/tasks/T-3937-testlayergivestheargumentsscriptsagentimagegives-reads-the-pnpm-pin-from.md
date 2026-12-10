---
id: T-3937
type: task
nature: remediation
title: TestLayerGivesTheArgumentsScriptsAgentImageGives reads the pnpm pin from scripts/tools/pnpm/package.json
status: done
parent: S-0902
owner: alex
created: 2026-12-10T03:04:49Z
updated: 2026-12-10T03:25:48Z
transitions:
  - to: ready
    at: 2026-12-10T03:05:06Z
    by: system-flow
  - to: in-progress
    at: 2026-12-10T03:05:06Z
    by: system-flow
  - to: done
    at: 2026-12-10T03:25:48Z
    by: agent-S-0902
stream: S-0902
tags: []
touches: [flai/internal/agentimage/layer_test.go]
usage:
  source: log
  seconds: 1242
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 7
      output: 2158
      cache_read: 441243
      cache_write: 26738
      cost: 0.2841
---
# T-3937 TestLayerGivesTheArgumentsScriptsAgentImageGives reads the pnpm pin from scripts/tools/pnpm/package.json

## Work

S-0905 moved the pnpm pin from `scripts/install-tools.sh`'s `PNPM_VERSION="${PNPM_VERSION:-<version>}"` to `scripts/tools/pnpm/package.json`, which `npm_tool_pin` reads. `TestLayerGivesTheArgumentsScriptsAgentImageGives` in `flai/internal/agentimage/layer_test.go` still reads the old form and fails on main (I-0464). That stops S-0902's close-out, whose go-test selects `flai/internal/agentimage` as an importer of `flai/internal/workitem`. The test now reads the pin where `install-tools.sh` reads it.

Waits for no other task: it changes only that test file.

## Done when

- [ ] The test reads `PNPM_VERSION` from `scripts/tools/pnpm/package.json` and passes under `flai test` for `flai/internal/agentimage`.

## Notes
