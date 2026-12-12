---
id: S-0957
type: story
nature: feature
title: flai migrates host settings that a project now holds into each project's manifest, starting with agent.auto_restarts
status: done
parent: E-0038
owner: alex
created: 2026-12-12T00:17:59Z
updated: 2026-12-12T19:09:05Z
transitions:
  - to: ready
    at: 2026-12-12T07:38:04Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-12T08:27:18Z
    by: agent-S-0957
  - to: review
    at: 2026-12-12T09:11:24Z
    by: agent-S-0957
  - to: done
    at: 2026-12-12T19:09:05Z
    by: alex
tags: [cli]
topics: [settings, agents]
touches: [flai/internal/hostmigrate/hostmigrate.go, flai/internal/hostmigrate/hostmigrate_test.go, flai/cmd/migrate.go, flai/cmd/migrate_settings.go, flai/cmd/migrate_settings_test.go, flai/internal/guard/hostconfig.go, flai/internal/guard/hostconfig_test.go, design/adrs/README.md, design/system/flai-cli.md, docs/operators/runbooks/migrate.md, docs/operators/settings.md, docs/users/flai.md, docs/users/flai-reference.md, design/adrs/0371-flai-migrate-settings-copies-a-host-setting-that-a-project-now-holds-into-each.md]
after: [S-0950]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2657
  priced_by: harness
  turns:
    - day: 2026-12-12
      ceremony: 2
      work: 32
  subagents:
    - type: general-purpose
      runs: 5
      calls: 110
      cost: 4.6611
      last: 2026-12-12T08:55:51Z
  models:
    - model: claude-opus-5-5
      input: 310
      output: 108908
      cache_read: 15513149
      cache_write: 733591
      cost: 9.8592
  strategic:
    - kind: planner
      seconds: 570
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 42
          output: 21526
          cache_read: 1244975
          cache_write: 98614
          cost: 0.0355
        - model: claude-opus-5-5
          input: 103
          output: 45389
          cache_read: 7180080
          cache_write: 338430
          cost: 5.0517
    - kind: orchestrator
      seconds: 226
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 66
          output: 532
          cache_read: 2281959
          cache_write: 423629
          cost: 0.9485
        - model: claude-sonnet-5-5
          input: 6
          output: 790
          cache_read: 106601
          cache_write: 10160
          cost: 0.0992
cost_of_delay:
  value: 42.58
  by: system-flow
  at: 2026-12-12T07:33:31Z
forecast:
  duration: 39m
  delivery: 2026-12-12T08:43:00Z
  basis: "Its own forecast of 39m; 1st in the pull order with an in-progress limit of 2, behind S-0946 and S-0958."
  by: flai
  at: 2026-12-12T07:38:08Z
finalized:
  by: orchestrator
  at: 2026-12-12T07:37:37Z
---
# S-0957 flai migrates host settings that a project now holds into each project's manifest, starting with agent.auto_restarts

## Goal

Some settings move from the host configuration, `~/.flai/config.json`, to each project's `system-flow.yaml`. The project's value is authoritative there, and the host's stays as the fallback default. The first is `agent.auto_restarts`, which S-0950 makes a project setting. Give the operator a migration tool. It copies such a host setting into the manifest of each project the host serves, as a reviewable commit per project. It reports what it moved and what it left. It is built so that the next setting to move is one more entry, not a new tool.

## Acceptance criteria

- [x] A migration command lists each host setting that a project now holds, with the host's value and each served project's own value.
- [x] Run for a setting, it writes the host's value into each served project's manifest that does not set it, through `flai manifest set`, and commits it there. It leaves alone a project that sets its own value, and says so.
- [x] `--dry-run` names every write and changes nothing.
- [x] `agent.auto_restarts` is the first setting it migrates.
- [x] The host setting keeps working as the fallback default after the migration. Whether a later release retires it, with a major version bump, is recorded in an ADR.
- [x] `docs/operators/runbooks/migrate.md`, `docs/operators/settings.md`, and `docs/users/flai.md` describe the command.

## Tasks
- T-4050 Keep a registry of host settings a project now holds and plan their migration per served project
- T-4051 Record in an ADR the migration of host settings into projects and when a release retires the host setting
- T-4052 flai guard refuses flai migrate settings, but its listing and --dry-run, to every sub-agent and every session flai serve started
- T-4053 Add flai migrate settings, which lists the host settings a project now holds and writes one into each served project's manifest, with --dry-run
- T-4054 Describe flai migrate settings in the migrate runbook, the settings index, the user guide, and the CLI design

## Notes

The operator asked for this story on TH-1465 (S-0950). S-0950 moves `agent.auto_restarts` to the project's manifest, with the host's value as the fallback.

The operator called the move a breaking change, to be released with a major version bump. With the host value kept as the fallback, nothing breaks for an existing host. A major bump is due only when a release retires the host setting, so that decision belongs here.

### Planning

`after`: S-0950. This story reads the manifest key `agent.auto_restarts` that S-0950 adds (its task T-4048, in `flai/internal/manifest` and `flai manifest set`), the precedence project, then host, then 2, that S-0950 makes `flai serve` read, and ADR-0368, which S-0950 writes and which leaves the move of the host value to this story. Without that key there is nothing for the migration to write. S-0950 was accepted on 2026-12-12. On main, the planner checked the anchors the tasks name: `AgentStart.AutoRestarts` and `DefaultAutoRestarts` in `flai/internal/config/config.go`, `manifest.WriteSettings`, `serve.Dir.Projects()`, `flai/internal/serve/candidates.go`, `writesHost` in `flai/internal/guard/hostconfig.go`, `flai/cmd/migrate.go`, `flai/cmd/serve_checks.go`, and ADR-0368.

Tasks, in three layers: T-4050 (registry and plan), T-4051 (ADR), and T-4052 (guard) first, together; then T-4053 (the command), after T-4050; then T-4054 (documents), after the other three.

Touches, and where each came from (none was declared):

- `flai/internal/hostmigrate/hostmigrate.go` and its test: layout, a new package. The registry of host settings a project now holds, one entry per setting, and the plan it computes per served project. Served projects are `serve.Dir.Projects()` (`flai/internal/serve/serve.go`) with the projects under the import folders (`flai/internal/serve/candidates.go`), read, not changed.
- `flai/cmd/migrate.go`, `flai/cmd/migrate_settings.go` and its test: layout. `flai migrate` exists, with `ids`; `settings` joins it. The writes go through `manifest.WriteSettings` (`flai/internal/manifest/settings.go`), which `flai manifest set` runs, read, not changed. `flai serve checks move` (`flai/cmd/serve_checks.go`, ADR-0341) is the precedent read for its shape.
- `flai/internal/guard/hostconfig.go` and its test: layout. `writesHost` there refuses every sub-agent and every session `flai serve` started the commands that write the host configuration (ADR-0220); a command that writes and commits every served project's manifest gets the same refusal.
- `design/adrs/README.md` and the new ADR: criterion 5. The ADR's number is predicted, 0371: S-0945's ADR-0369 is on main and S-0958, in progress, writes 0370; `flai task done` corrects it to the file written.
- `design/system/flai-cli.md`: co-change (16%) and design. Its Commands table has a row for `flai migrate ids`; `flai migrate settings` gets its own row.
- `docs/operators/runbooks/migrate.md`, `docs/operators/settings.md`, `docs/users/flai.md`: named in criterion 6; co-change 55% and 19% for the last two.
- `docs/users/flai-reference.md`: co-change (28%). `make flai-reference` writes it and the flag table in `docs/operators/settings.md` from the commands; `TestReferenceIsCurrent` and `TestFlagIndexIsCurrent` fail without it.
- Left out of what `flai touches suggest` ranked: `flai/internal/manifest/*`, `flai/internal/config/*`, `flai/internal/check/check.go`, `design/system/project-manifest.md`, and `template/root/system-flow.yaml.tmpl`, which S-0950 changed for the manifest key and this story only reads; `docs/operators/index.md` (16%), which already lists the migrate runbook this story adds a section to; `flai/cmd/serve_actions*.go`, `flai/internal/hostapi/writes.go`, and the dashboard's files, since no criterion asks for a dashboard view of the migration.

No folder touch.

Figures:

- Forecast 39m, its delivery kept current by flai serve with the pull order: `flai forecast` as given on 2026-12-12, 116 s per unit of size over 167 done feature stories on claude-opus-5-5 in the large band, times size 20 (6 criteria, 14 touches). Kept: the work is one small package, one subcommand on the pattern of `flai serve checks move`, one guard case, one ADR, and prose in four documents, which fits a size-20 story. Before the touches were written, `flai forecast` gave 12m on size 6, which counted no touches.
- Cost of delay 42.58 USD a week: `flai cod`, the 39m share of E-0038's 500 USD a week penalty over 7h38m forecast for its 10 open stories without inputs, recomputed on 2026-12-12 after S-0952 was cancelled (the operator deferred the testing and close-out agents on TH-1464). Checked again after S-0950's acceptance; unchanged, kept as computed. The story has no inputs of its own and needs none: the epic's carry it.
