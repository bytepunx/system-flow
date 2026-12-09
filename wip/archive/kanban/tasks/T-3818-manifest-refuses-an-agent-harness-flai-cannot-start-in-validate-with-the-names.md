---
id: T-3818
type: task
nature: remediation
title: manifest refuses an agent harness flai cannot start, in validate, with the names it can start
status: done
parent: S-0918
owner: alex
created: 2026-12-09T00:37:28Z
updated: 2026-12-09T01:36:09Z
transitions:
  - to: ready
    at: 2026-12-09T00:56:47Z
    by: agent-S-0918
  - to: in-progress
    at: 2026-12-09T00:56:48Z
    by: agent-S-0918
  - to: done
    at: 2026-12-09T01:36:09Z
    by: agent-S-0918
stream: S-0918
tags: [flai, manifest, harness]
touches: [flai/internal/manifest/agent.go, flai/internal/manifest/agent_test.go, flai/internal/manifest/settings_test.go, flai/internal/harness/harness_test.go, flai/internal/serve/agents_test.go, flai/internal/serve/default_agent_test.go, flai/cmd/agent_test.go, flai/internal/mcpserver/items_write_test.go]
usage:
  source: log
  seconds: 2361
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 64
      output: 10053
      cache_read: 5202606
      cache_write: 133326
      cost: 2.0298
---
# T-3818 manifest refuses an agent harness flai cannot start, in validate, with the names it can start

## Work

Make the save refuse what the start would refuse (I-0440). `validate` in `flai/internal/manifest/agent.go` checks a harness against `harnessPattern` only; the names flai can start are the keys of `harness.Adapters` in `flai/internal/harness/harness.go` (`claude-code`, `command`, `container`, `opencode`), and `harness` imports `manifest`, so `manifest` cannot read that map.

- Keep the names in `manifest` as an exported list, with `none` (ADR-0242) beside them as the reserved harness that starts nothing.
- After the pattern check in `validate`, refuse a name outside that list. The message names the value, the harnesses flai can start, and where to set one, as `UnknownRefusal`'s start refusal does (ADR-0261 §4). Keep the pattern's message first, so `analysis_test.go`'s expectation for `"Claude Code"` still holds.
- `validate` serves the project's default, each role, `planning.agent`, `analysis.agent`, `digest.agent`, the orchestrator's agent, and a story's own, so one check covers `flai check`, `flai manifest set`, `flai agent set`, `flai edit`, and the host API's writes.
- In `flai/internal/harness/harness_test.go`, assert that the manifest's list is `Names()` and `none`, so a new adapter cannot be startable yet refused at save.
- Tests in `agent_test.go`: `meclod` is refused with the names listed; every adapter name and `none` pass. In `settings_test.go`: `EditSettings` refuses `analysis.agent.harness: meclod` with the field `analysis.agent` and the reason.

`command` stays valid at save: whether a host command is set is the host's, read only at the start.

No task waits: this is the first layer.

## Done when

- `validate` refuses `meclod` with the harnesses flai can start, and accepts `claude-code`, `command`, `container`, `opencode`, and `none`.
- `harness_test.go` fails when `harness.Adapters` gains a name the manifest's list lacks.
- `flai test` passes on the four files.

## Notes
