---
id: T-3968
type: task
nature: remediation
title: Confirm the layer arguments test reads pnpm's pin from scripts/tools/pnpm/package.json, and make it fail by name if the pin moves again
status: done
parent: S-0936
owner: alex
created: 2026-12-11T05:11:32Z
updated: 2026-12-11T07:48:26Z
transitions:
  - to: ready
    at: 2026-12-11T07:37:27Z
    by: agent-S-0936
  - to: in-progress
    at: 2026-12-11T07:37:27Z
    by: agent-S-0936
  - to: done
    at: 2026-12-11T07:48:26Z
    by: agent-S-0936
stream: S-0936
tags: [flai]
touches: [flai/internal/agentimage/layer_test.go]
usage:
  source: log
  seconds: 659
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 22
      output: 94
      cache_read: 2320172
      cache_write: 24103
      cost: 0.9327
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

- At fd8d6e9df's parent, in a scratch copy, the test fails as I-0464 says: `layer_test.go:162: scripts/install-tools.sh pins no PNPM_VERSION`.
- On the story's branch `flai test flai/internal/agentimage/layer_test.go` passes: gofmt, vet, golangci-lint, and go-test.
- With the `PNPM_VERSION` line of `scripts/install-tools.sh` put back to its old form, the test fails: `scripts/install-tools.sh no longer sets PNPM_VERSION with npm_tool_pin pnpm pnpm, so its pin is no longer in scripts/tools/pnpm/package.json, where npmPin reads it`. The line was then reverted.
