---
id: S-0886
type: story
nature: remediation
title: A host-wide checks list is moved to the projects the operator names, and flai check and flai serve say while a host still holds one
status: done
parent: E-0037
owner: alex
created: 2026-12-08T03:14:03Z
updated: 2026-12-08T08:02:52Z
transitions:
  - to: ready
    at: 2026-12-08T03:43:16Z
    by: alex
  - to: in-progress
    at: 2026-12-08T06:52:59Z
    by: agent-S-0886
  - to: review
    at: 2026-12-08T08:01:24Z
    by: agent-S-0886
  - to: done
    at: 2026-12-08T08:02:52Z
    by: orchestrator
tags: [flai]
topics: [checks, configuration]
touches: [flai/internal/config/config.go, flai/internal/config/config_test.go, flai/cmd/serve_checks.go, flai/cmd/serve_actions_test.go, flai/internal/serve/checks_config.go, flai/internal/serve/checks_test.go, flai/internal/check/hostchecks.go, flai/internal/check/hostchecks_test.go, flai/internal/check/story.go, flai/cmd/serve.go, flai/cmd/serve_test.go, docs/operators/index.md, docs/operators/runbooks/update.md, docs/operators/settings.md, docs/users/flai.md, docs/users/flai-reference.md, design/system/flai-cli.md, flai/cmd/import_commit.go, flai/cmd/serve_agent.go, flai/cmd/serve_checks_test.go, flai/cmd/serve_settings.go, flai/cmd/serve_settings_test.go, flai/internal/serve/checks.go, flai/internal/serve/kluster.go, flai/internal/check/check.go, flai/internal/check/hostchecks_external_test.go, flai/internal/check/scope.go, flai/internal/verify/story.go, design/issues/I-0450-flai-serve-warns-of-a-held-host-wide-checks-list-only-at-its-start-with-no.md, design/issues/summary.md, design/system/project-manifest.md, design/system/workflow.md, flai/cmd/check.go, flai/cmd/check_stats_test.go]
after: [S-0883, S-0885]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4132
  priced_by: harness
  turns:
    - day: 2026-12-08
      ceremony: 2
      test_runs: 1
      work: 49
  models:
    - model: claude-opus-5-5
      input: 344
      output: 111424
      cache_read: 22777015
      cache_write: 1081686
      cost: 13.1785
  strategic:
    - kind: orchestrator
      seconds: 74
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 22
          output: 170
          cache_read: 723514
          cache_write: 124393
          cost: 0.2807
        - model: claude-sonnet-5-5
          input: 5
          output: 32
          cache_read: 66242
          cache_write: 24018
          cost: 0.0752
forecast:
  duration: 1h30m
  delivery: 2026-12-08T08:40:00Z
  basis: "Its own forecast of 1h30m; 1st in the pull order with an in-progress limit of 3, with nothing ahead of it."
  by: flai
  at: 2026-12-08T06:52:40Z
finalized:
  by: alex
  at: 2026-12-08T03:42:59Z
---
# S-0886 A host-wide checks list is moved to the projects the operator names, and flai check and flai serve say while a host still holds one

## Goal

A host whose configuration still holds the host-wide `checks.commands` and `checks.timeout_minutes` is told what became of them, and the operator moves them to the projects they name, as S-0883's ADR decides. Until they are moved, no project silently loses or gains checks: the list reaches only what the ADR says it reaches, and `flai check` and `flai serve` say a host-wide list is still held, which command moves it, and to which projects it applies meanwhile. Today that list names authstar's `integration/scripts/scenario-golden-path.sh`, and every project with the `checks` host action on is checked with it.

## Acceptance criteria

- [x] The operator moves a host-wide list and timeout to the projects they name with one command, such as `flai serve checks move --project <root>`, which writes each named project's checks and timeout and removes the host-wide keys once every project that needed them has them, with a test that proves it
- [x] While a host-wide list is held, `flai check` in a served project advises it, naming the list, the projects it reaches, and the command that moves it, and `flai serve` says so once at its start in its log and journal
- [x] Until it is moved, a host-wide list reaches only the projects the ADR names, and a project with checks of its own never runs it, with a test that proves it
- [x] A host with no host-wide list gets no advice and no log line
- [x] `docs/operators/index.md`, `docs/operators/runbooks/update.md`, `docs/operators/settings.md`, `docs/users/flai.md`, `docs/users/flai-reference.md`, and `design/system/flai-cli.md` say what an upgrade does with a host-wide list and how to move it

## Tasks
- T-3750 Move a host-wide checks list and timeout to the projects the operator names, and bound its reach until it is moved
- T-3751 flai check advises a host-wide checks list still held, and flai serve says so once at its start
- T-3754 Say in the design and the docs what an upgrade does with a host-wide checks list and how to move it

## Notes

`config.Parse` refuses unknown keys, so the old keys stay readable for as long as the ADR keeps them. The precedent for a key read but retired is `manifest/manifest_roles.go`'s `retiredPermissions` (S-0868). `flai check` reads the host configuration with `config.Parse`, never `config.Load`, from the file `FLAI_CONFIG` names, else `~/.flai/config.json` (D-0604).

Each document this story writes, and the part that is its own:

- `docs/operators/index.md` § The checks host action (S-0082): one paragraph on the upgrade and the move.
- `docs/operators/runbooks/update.md`: a step that runs the move after an upgrade.
- `docs/operators/settings.md`: the host-wide `checks.commands` and `checks.timeout_minutes` rows, marked as the ADR leaves them.
- `docs/users/flai.md` § Configuration: the move command.
- `docs/users/flai-reference.md`: regenerated with `make flai-reference`.
- `design/system/flai-cli.md` § Commands: the move in the `flai serve checks` row.

### Planning

Tasks, in three layers:

1. T-3750 builds the move and bounds the host-wide list's reach until it is moved.
2. T-3751 adds `flai check`'s advice and `flai serve`'s start-up line; it waits for T-3750, whose move command and reach it names.
3. T-3754 writes the docs; it waits for T-3750 and T-3751, whose behaviour it describes.

Touches, and where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/config/config.go`, `flai/internal/config/config_test.go` | design: the host-wide keys stay readable and the move writes the per-project ones |
| `flai/cmd/serve_checks.go`, `flai/cmd/serve_actions_test.go` | layout: the `flai serve checks` family and its test |
| `flai/internal/serve/checks_config.go`, `flai/internal/serve/checks_test.go` | layout: `ResolveChecks`, where the list's reach is bounded |
| `flai/internal/check/hostchecks.go`, `flai/internal/check/hostchecks_test.go` | layout: a new rule file beside `image.go`, the other rule that reads the host configuration |
| `flai/internal/check/story.go` | layout: where `AgentImage` is run |
| `flai/cmd/serve.go`, `flai/cmd/serve_test.go` | layout: `flai serve`'s start, which logs once; co-change: `flai touches suggest`, 11% for the test |
| `docs/operators/index.md`, `docs/operators/settings.md`, `docs/users/flai.md`, `docs/users/flai-reference.md`, `design/system/flai-cli.md` | co-change: `flai touches suggest`, 11 to 25%; and design: each names the host-wide keys |
| `docs/operators/runbooks/update.md` | design: the upgrade runbook, where the move is a step |

Left out of `flai touches suggest`'s list: `flai/cmd/serve_actions.go` (52%), `flai/internal/hostapi/writes.go` (32%), and `flai/internal/serve/serve.go` (23%), which change with the host configuration in general but hold nothing of checks.

No folder touches. `after` S-0883: this story reads its ADR's decision on what an upgrade does with a host-wide list. `after` S-0885: the move writes the per-project checks and timeout keys and the `--project` flag S-0885 adds, so it reads that config shape and command.

Figures:

- Forecast 1h30m, raised from `flai forecast`'s 28m. A new command, a new check rule, a start-up line, six documents and a regenerated reference, and a close-out that runs flai's integration and smoke tiers. Delivery is set after S-0885's.
- Cost of delay value: waits for the operator's input on E-0037, asked on TH-1367.

### Accepted by the orchestrator

- Verified: 0e12cef092b99210a5af1aff61a3638d2bbd7038
- At: 2026-12-08T08:02:52Z

Verdict: all five criteria met at 0e12cef; criterion 2's advice names no projects because ADR-0341 §4 has the host-wide list reach none, and the rest of §4's warnings are recorded as I-0450.
- 1: flai/cmd/serve_checks.go, flai/cmd/serve_checks_test.go, flai/internal/config/config.go, flai/internal/config/config_test.go
- 2: flai/internal/check/hostchecks.go, flai/internal/check/hostchecks_test.go, flai/internal/check/story.go, flai/internal/check/scope.go, flai/cmd/serve.go, flai/cmd/serve_test.go
- 3: flai/internal/serve/checks_config.go, flai/internal/serve/checks.go, flai/internal/serve/checks_test.go
- 4: flai/cmd/serve.go, flai/cmd/serve_test.go, flai/internal/check/hostchecks.go
- 5: docs/operators/index.md, docs/operators/runbooks/update.md, docs/operators/settings.md, docs/users/flai.md, docs/users/flai-reference.md, design/system/flai-cli.md
