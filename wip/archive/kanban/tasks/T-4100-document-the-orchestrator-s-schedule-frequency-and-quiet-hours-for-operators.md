---
id: T-4100
type: task
nature: improvement
title: Document the orchestrator's schedule frequency and quiet hours for operators, users, and builders
status: done
parent: S-0968
owner: alex
created: 2026-12-15T19:17:13Z
updated: 2026-12-15T20:01:36Z
transitions:
  - to: ready
    at: 2026-12-15T20:00:19Z
    by: agent-S-0968
  - to: in-progress
    at: 2026-12-15T20:00:20Z
    by: agent-S-0968
  - to: done
    at: 2026-12-15T20:01:36Z
    by: agent-S-0968
stream: S-0968
tags: [cli, dashboard]
touches: [docs/operators/settings.md, docs/operators/index.md, docs/users/flai.md, docs/users/flai-reference.md, docs/users/flaiover.md, design/system/project-manifest.md, design/system/strategic-agents.md, design/system/flaiover-dashboard.md, design/system/flai-cli.md]
after: [T-4096, T-4097, T-4098, T-4099]
usage:
  source: log
  seconds: 76
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 121
      output: 2542
      cache_read: 212519
      cache_write: 20798
      cost: 0.2598
---
# T-4100 Document the orchestrator's schedule frequency and quiet hours for operators, users, and builders

## Work

Where a document describes `orchestration.schedule` as a five-field cron expression, rewrite it to describe the frequency (`30m`, `2h`, `1d`, `1w`). Say that a cron expression or `daily` already in a manifest is still read. Add `orchestration.quiet_hours` beside it, with its form `HH:MM-HH:MM`, the host's local time, a span past midnight, and the run held until the span ends. Link the ADR from T-4096.

| Document | Where |
| --- | --- |
| `docs/operators/settings.md` | the `orchestration.schedule` row, and a new `orchestration.quiet_hours` row; `TestSettingsIndex` fails without it |
| `docs/operators/index.md` | the `orchestrate` section |
| `docs/users/flai.md` | the orchestrator's reasons, and the schedules list for roles, which says `orchestration.schedule` alone takes a frequency |
| `docs/users/flai-reference.md` | regenerated with `make flai-reference`, never edited by hand |
| `docs/users/flaiover.md` | editing a strategic agent's settings, for the two inputs on the Orchestrator page |
| `design/system/project-manifest.md` | the `orchestration.*` bullet and the settings table |
| `design/system/strategic-agents.md` | "Starting and stopping it", the trigger table, and a line on quiet hours under the orchestrator's run |
| `design/system/flaiover-dashboard.md` | the list of setting kinds and the input each takes |

Waits for T-4096, T-4097, T-4098, and T-4099. It links T-4096's ADR, and regenerates the reference from T-4097's catalog and help text. It describes T-4098's hold and T-4099's inputs as they were built.

## Done when

- Every document in the table describes the frequency and the quiet hours, and none still offers a cron example for `orchestration.schedule`.
- `flai test` passes on these paths, `settings-index` among them, which runs `TestSettingsIndex`, `TestReferenceIsCurrent`, and `TestFlagIndexIsCurrent`.
- `flai check --strict` and the markdown lint pass.

## Notes

Each document gets its own section, row, or paragraph to write. Name no story in backlog or ready (`docs.unstarted-story`).

### Reviewed by agent-S-0968

`design/system/flai-cli.md` joins the table, as TH-1483 asks: it describes how the reasons of the orchestrator and `orchestration.schedule` are queued.
