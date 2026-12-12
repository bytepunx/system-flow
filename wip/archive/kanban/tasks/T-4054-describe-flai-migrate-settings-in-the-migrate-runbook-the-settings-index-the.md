---
id: T-4054
type: task
nature: feature
title: Describe flai migrate settings in the migrate runbook, the settings index, the user guide, and the CLI design
status: done
parent: S-0957
owner: alex
created: 2026-12-12T00:24:15Z
updated: 2026-12-12T08:58:15Z
transitions:
  - to: ready
    at: 2026-12-12T08:55:28Z
    by: agent-S-0957
  - to: in-progress
    at: 2026-12-12T08:55:28Z
    by: agent-S-0957
  - to: done
    at: 2026-12-12T08:58:15Z
    by: agent-S-0957
stream: S-0957
tags: [cli]
touches: [docs/operators/runbooks/migrate.md, docs/operators/settings.md, docs/users/flai.md, design/system/flai-cli.md, design/adrs/0371-flai-migrate-settings-copies-a-host-setting-that-a-project-now-holds-into-each.md]
after: [T-4051, T-4052, T-4053]
usage:
  source: log
  seconds: 167
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 38
      output: 13201
      cache_read: 1880359
      cache_write: 88919
      cost: 1.195
---
# T-4054 Describe flai migrate settings in the migrate runbook, the settings index, the user guide, and the CLI design

## Work

Describe the command as T-4053 built it, linking T-4051's ADR, each in a section, row, or paragraph of its own:

- `docs/operators/runbooks/migrate.md`: a section of its own on carrying the host settings a project now holds into each served project's manifest: list with `flai migrate settings`, look with `--dry-run`, run for a key, review and publish each project's commit, and what the host value does after.
- `docs/operators/settings.md`: the `agent.auto_restarts` host row says the project's value wins and the host's is the fallback, and names `flai migrate settings agent.auto_restarts` as the way to carry it into each project. Leave the generated flag table to `make flai-reference`.
- `docs/users/flai.md`: the command, its listing, its run, `--dry-run`, and the guard's refusal to agents `flai serve` started (T-4052), beside `flai migrate ids`; and the `agent.auto_restarts` row names the command.
- `design/system/flai-cli.md`: a row for `flai migrate settings` in the Commands table, beside `flai migrate ids`, with the registry and the ADR.

Name no story in backlog or ready on these lines (`docs.unstarted-story`). It waits for T-4051, T-4052, and T-4053: the documents describe the command, the guard, and the ADR as they are written, and T-4053 regenerates the flag table in `docs/operators/settings.md` first.

## Done when

The four documents describe the command, `flai test` passes on them, the settings-index tests among its tiers, and the markdown lint passes.

## Notes
