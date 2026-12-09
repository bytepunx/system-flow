---
id: T-3820
type: task
nature: remediation
title: Docs say a save and flai check refuse a harness flai cannot start, naming the ones it can
status: done
parent: S-0918
owner: alex
created: 2026-12-09T00:37:41Z
updated: 2026-12-09T01:53:08Z
transitions:
  - to: ready
    at: 2026-12-09T01:37:06Z
    by: agent-S-0918
  - to: in-progress
    at: 2026-12-09T01:37:06Z
    by: agent-S-0918
  - to: done
    at: 2026-12-09T01:53:08Z
    by: agent-S-0918
stream: S-0918
tags: [docs, harness]
touches: [design/system/agent-adapters.md, docs/operators/settings.md, docs/users/flai.md]
after: [T-3818]
usage:
  source: log
  seconds: 962
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 53
      output: 8302
      cache_read: 4296593
      cache_write: 110107
      cost: 1.6763
---
# T-3820 Docs say a save and flai check refuse a harness flai cannot start, naming the ones it can

## Work

Describe the check T-3818 adds, in the present tense, where each audience reads about an agent's harness. Waits for T-3818, whose message and list it describes.

- `design/system/agent-adapters.md` § Model names and files the harness reads: the row for `flai/internal/manifest/agent.go` says it validates a harness against the names flai can start and `none`, and a model by pattern; the row for the settings writes no longer says they accept any `harness`. § Harness, provider, and model: the save and `flai check` refuse a name `harness.For` does not know, as the start does.
- `docs/operators/settings.md` § Project manifest: the `agent.harness` row, and the `planning.agent`, `analysis.agent`, and `digest.agent` rows, name the harnesses accepted.
- `docs/users/flai.md` § Who works a story: its agent: one sentence that `flai agent set`, `flai edit`, and `flai check` refuse a harness flai cannot start.

Write no line naming this story or its issue as still to come (`documentation.md`).

## Done when

- The three sections say what T-3818 does, and none still says a save accepts any harness.
- `flai test` passes on the three files, the markdown lint and `settings-index` among its tiers.

## Notes
