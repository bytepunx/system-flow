---
id: T-3968
type: task
nature: remediation
title: Confirm the layer arguments test reads pnpm's pin from scripts/tools/pnpm/package.json, and make it fail by name if the pin moves again
status: backlog
parent: S-0936
owner: alex
created: 2026-12-11T05:11:32Z
updated: 2026-12-11T05:11:32Z
transitions: []
stream: S-0936
tags: [flai]
touches: [flai/internal/agentimage/layer_test.go]
---
# T-3968 Confirm the layer arguments test reads pnpm's pin from scripts/tools/pnpm/package.json, and make it fail by name if the pin moves again

## Work

S-0902's commit fd8d6e9df made `TestLayerGivesTheArgumentsScriptsAgentImageGives` in `flai/internal/agentimage/layer_test.go` read `PNPM_VERSION` with `npmPin` from `scripts/tools/pnpm/package.json`. The test no longer looks for the old `PNPM_VERSION="${PNPM_VERSION:-…}"` pin in `scripts/install-tools.sh`.

1. Run `flai test flai/internal/agentimage/layer_test.go` on the story's branch to confirm that the test passes. Check out fd8d6e9df's parent and run the test there to confirm that it fails with "scripts/install-tools.sh pins no PNPM_VERSION". That run reproduces I-0464.
2. Make the test fail by name if the pnpm pin moves again. Assert that the `PNPM_VERSION` line of `scripts/install-tools.sh` calls `npm_tool_pin pnpm pnpm`. If it does not, the test fails, saying where `npmPin` reads the pin and that `scripts/install-tools.sh` no longer reads it from there.
3. Rewrite the S-0745 comment above the test. It says that the arguments come "from flai/go.mod and scripts/install-tools.sh's pins". It should name `scripts/tools/pnpm/package.json` as pnpm's source, as `npmPin` is.

This task waits for no other task.

## Done when

- `flai test flai/internal/agentimage/layer_test.go` passes on the story's branch.
- The test fails, naming `scripts/install-tools.sh` and `scripts/tools/pnpm/package.json`, when the `PNPM_VERSION` line of `scripts/install-tools.sh` stops calling `npm_tool_pin pnpm pnpm`. Check this by changing that line locally and then reverting it.
- The comment above the test names the source of each pin.
- The run at fd8d6e9df's parent and its failure message are recorded in this task's notes.

## Notes
