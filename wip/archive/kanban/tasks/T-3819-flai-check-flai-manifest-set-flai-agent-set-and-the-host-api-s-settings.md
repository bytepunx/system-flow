---
id: T-3819
type: task
nature: remediation
title: flai check, flai manifest set, flai agent set, and the host API's settings.manifest each refuse harness meclod, tested
status: done
parent: S-0918
owner: alex
created: 2026-12-09T00:37:36Z
updated: 2026-12-09T01:52:17Z
transitions:
  - to: ready
    at: 2026-12-09T01:37:05Z
    by: agent-S-0918
  - to: in-progress
    at: 2026-12-09T01:37:05Z
    by: agent-S-0918
  - to: done
    at: 2026-12-09T01:52:17Z
    by: agent-S-0918
stream: S-0918
tags: [flai, tests, harness]
touches: [flai/internal/check/analysis_test.go, flai/cmd/agent_test.go, flai/cmd/manifest_test.go, flai/internal/hostapi/writes_test.go, design/system/project-manifest.md]
after: [T-3818]
usage:
  source: log
  seconds: 912
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 53
      output: 8267
      cache_read: 4278358
      cache_write: 109640
      cost: 1.6692
---
# T-3819 flai check, flai manifest set, flai agent set, and the host API's settings.manifest each refuse harness meclod, tested

## Work

Reproduce I-0440 through each way the name reached the manifest or would have, and show each now refuses it. Waits for T-3818, whose check in `validate` these tests exercise.

- `flai/internal/check/analysis_test.go`: a manifest whose `analysis.agent.harness` is `meclod` is a `flai check` error naming the harnesses flai can start. The existing `"Claude Code"` case keeps its pattern message.
- `flai/cmd/manifest_test.go`: `flai manifest set analysis.agent` with `harness: meclod` is refused and leaves `system-flow.yaml` as it was.
- `flai/cmd/agent_test.go`: `flai agent set --harness meclod` is refused, for the project's default and for `--role analyze` or the analyzer's form the command takes.
- `flai/internal/hostapi/writes_test.go`: `settings.manifest` with `analysis.agent` `harness: meclod`, the dashboard's write, answers `refused` with the field `analysis.agent` and the reason, which `StrategicSettings.svelte` shows beside the field (ADR-0101).

When a path accepts `meclod` after T-3818, fix that path in its own file and say so in this task's Notes.

## Done when

- Each of the four tests fails on main before T-3818 and passes after it.
- `flai test` passes on the four files.

## Notes
