---
id: T-4048
type: task
nature: feature
title: Make agent.auto_restarts a project manifest key that flai serve reads over the host's, and report it with its source in the host API
status: done
parent: S-0950
owner: alex
created: 2026-12-12T00:19:22Z
updated: 2026-12-12T00:54:51Z
transitions:
  - to: ready
    at: 2026-12-12T00:20:49Z
    by: agent-S-0950
  - to: in-progress
    at: 2026-12-12T00:20:50Z
    by: agent-S-0950
  - to: done
    at: 2026-12-12T00:54:51Z
    by: agent-S-0950
stream: S-0950
tags: []
touches: [flai/internal/manifest/manifest.go, flai/internal/manifest/settings.go, flai/internal/manifest/settings_test.go, flai/cmd/serve_agent.go, flai/internal/serve/agents_restart.go, flai/internal/hostapi/hostapi.go, design/system/project-manifest.md, docs/operators/settings.md, docs/users/flai.md, docs/users/flai-reference.md, flai/cmd/serve_actions.go, flai/internal/check/image_test.go, flai/internal/hostapi/hostapi_test.go, flai/internal/hostapi/settings_test.go, flai/internal/hostapi/writes_actions.go, flai/internal/itemedit/itemedit.go, flai/internal/manifest/agent.go, flai/internal/manifest/agent_test.go, flai/internal/manifest/manifest_accept.go, flai/internal/manifest/manifest_test.go, flai/internal/serve/agents.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_test.go, flai/internal/workitem/agent_test.go, flai/internal/workitem/front-matter-fields.txt, flai/internal/workitem/item.go, flai/internal/workitem/store_test.go]
usage:
  source: log
  seconds: 2041
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 990
      output: 75197
      cache_read: 16267344
      cache_write: 550975
      cost: 8.2072
---
# T-4048 Make agent.auto_restarts a project manifest key that flai serve reads over the host's, and report it with its source in the host API

## Work

Carry out ADR-0368 §1–3 in flai:

- `system-flow.yaml` gains `agent.auto_restarts`, a whole number of 0 or more. `flai manifest set` and `flai manifest unset` write it through the settings catalog, and `flai check` validates it through the manifest's own validation. A story's `agent` block takes none.
- `flai serve` takes the project's limit from the manifest, then the host's `agent.auto_restarts`, then 2. The restart thread says which one set it.
- The host API gives the dashboard the limit in effect and its source, `project`, `host`, or `default`. Use `settings.get` or `project.info`, whichever the dashboard already reads for the project.
- Describe the key in `design/system/project-manifest.md`, `docs/operators/settings.md` (both rows), and `docs/users/flai.md`.

It is the first layer: T-B's Settings tab reads and writes what this adds.

## Done when

Tests cover the key's validation, set and unset, the order of the three sources in serve, and the host API's answer. `flai test` passes on the changed paths.

## Notes
