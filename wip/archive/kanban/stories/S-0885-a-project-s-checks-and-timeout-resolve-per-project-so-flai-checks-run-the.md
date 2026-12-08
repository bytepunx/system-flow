---
id: S-0885
type: story
nature: improvement
title: A project's checks and timeout resolve per project, so flai checks run, the review pass, the kluster pass, and flai serve checks act on that project's own
status: done
parent: E-0037
owner: alex
created: 2026-12-08T03:13:49Z
updated: 2026-12-08T06:52:39Z
transitions:
  - to: ready
    at: 2026-12-08T03:43:13Z
    by: alex
  - to: in-progress
    at: 2026-12-08T05:31:39Z
    by: agent-S-0885
  - to: review
    at: 2026-12-08T06:51:16Z
    by: agent-S-0885
  - to: done
    at: 2026-12-08T06:52:39Z
    by: orchestrator
tags: [flai]
topics: [checks, configuration, kluster]
touches: [flai/internal/config/config.go, flai/internal/config/config_test.go, flai/cmd/serve_checks.go, flai/cmd/serve_actions_test.go, flai/internal/manifest/manifest.go, flai/internal/manifest/manifest_test.go, flai/internal/serve/checks_config.go, flai/internal/serve/checks_test.go, flai/cmd/serve_agent.go, flai/cmd/import_commit.go, flai/cmd/import_commit_test.go, flai/cmd/serve_view.go, flai/cmd/serve_settings.go, flai/cmd/serve_settings_test.go, flai/internal/hostapi/settings.go, flai/internal/hostapi/settings_test.go, flai/internal/hostapi/writes_test.go, docs/operators/settings.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/index.md, docs/operators/runbooks/migrate.md, design/system/flai-cli.md, design/system/project-manifest.md, flai/cmd/checks_test.go, flai/internal/serve/checks.go]
after: [S-0883]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4787
  priced_by: harness
  turns:
    - day: 2026-12-08
      ceremony: 4
      work: 51
  models:
    - model: claude-opus-5-5
      input: 484
      output: 156439
      cache_read: 30814023
      cache_write: 1332143
      cost: 16.9148
  strategic:
    - kind: orchestrator
      seconds: 100
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 32
          output: 271
          cache_read: 982709
          cache_write: 181830
          cost: 0.3854
        - model: claude-sonnet-5-5
          input: 6
          output: 52
          cache_read: 49001
          cache_write: 46295
          cost: 0.0794
forecast:
  duration: 2h
  delivery: 2026-12-08T08:24:00Z
  basis: "Its own forecast of 2h; 1st in the pull order with an in-progress limit of 3, with nothing ahead of it."
  by: flai
  at: 2026-12-08T05:31:34Z
finalized:
  by: alex
  at: 2026-12-08T03:42:57Z
---
# S-0885 A project's checks and timeout resolve per project, so flai checks run, the review pass, the kluster pass, and flai serve checks act on that project's own

## Goal

The commands a story is checked with and the time one run may take are the project's own, named where S-0883's ADR says. `serve.ResolveChecks`, `flai checks run`, the review pass, the kluster pass's `checksConfigOf`, and `flai import --commit`'s tests read the commands and the timeout of the project they act for. `flai serve checks set`, `timeout`, `clear`, and `show` take the project they act on, as `flai serve agent set --project <root>` does. A project with no checks of its own runs its manifest's `checks:`, and a list one project names never reaches another project's stories.

## Acceptance criteria

- [x] Two projects on one host, each with its own checks and timeout, each run their own commands within their own timeout, through `flai checks run`, the review pass, and the kluster pass, with a test that proves it
- [x] Changing one project's checks or timeout, with `flai serve checks set|timeout|clear --project <root>` or the host API's `settings.check` and `settings.checks_timeout`, changes nothing in another project
- [x] A project with no checks of its own runs its manifest's `checks:`; which wins when more than one place names checks is what S-0883's ADR says
- [x] `flai serve checks show` and the host API's `settings.get` give each project's checks, its timeout, and its manifest's, and say which applies
- [x] `flai serve checks set` refuses a name the host API refuses, the same 32-character rule in both
- [x] A host configuration that still holds the host-wide `checks.commands` and `checks.timeout_minutes` still parses, and no project loses or gains checks by this story alone: S-0886 moves that list
- [x] `docs/operators/settings.md`, `docs/users/flai.md`, `docs/users/flai-reference.md`, `docs/operators/index.md`, `docs/operators/runbooks/migrate.md`, `design/system/flai-cli.md`, and `design/system/project-manifest.md` describe the project's checks and timeout

## Tasks
- T-3746 Name a project's checks and timeout where the ADR says, and give flai serve checks the project it acts on
- T-3747 Resolve a project's checks and timeout for flai checks run, the review and kluster passes, and flai import
- T-3748 Show and set each project's checks and timeout through flai serve's views and the host API's settings methods
- T-3749 Say in the design and the docs that a project's checks and timeout are its own

## Notes

Each document this story writes, and the part that is its own:

- `docs/operators/settings.md`: the `checks.*` rows under § flai configuration and the `checks` rows under § Project manifest.
- `docs/users/flai.md`: the `checks.commands` and `checks.timeout_minutes` rows under § Configuration.
- `docs/users/flai-reference.md`: regenerated with `make flai-reference` for the new flags.
- `docs/operators/index.md` § The checks host action (S-0082): the command block and the paragraph on naming checks. S-0884 writes the paragraph on where a run is kept there, S-0886 the one on the upgrade.
- `docs/operators/runbooks/migrate.md`: the `flai serve checks show` step.
- `design/system/flai-cli.md` § Commands: the `flai serve checks` row, and the two paragraphs on `flai import --commit` and `flai import test` that name the host's `checks.commands`.
- `design/system/project-manifest.md`: a `checks:` entry, which it lacks today, with the timeout key if the ADR puts one in the manifest.

### Planning

Tasks, in three layers:

1. T-3746 adds the per-project config, the manifest's timeout key if the ADR names one, and `--project` on `flai serve checks`.
2. T-3747 (the resolution for every caller) and T-3748 (the views and the host API's settings writes) both wait for T-3746, whose config shape and flag they read. They share no path and run together.
3. T-3749 writes the docs; it waits for T-3747 and T-3748, whose behaviour it describes.

Touches, and where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/config/config.go`, `flai/cmd/serve_checks.go`, `flai/internal/serve/checks_config.go` | declared in the epic |
| `flai/internal/config/config_test.go`, `flai/cmd/serve_actions_test.go` | layout: `TestChecksRoundTrip` and `TestServeChecksCommands` |
| `flai/internal/manifest/manifest.go`, `flai/internal/manifest/manifest_test.go` | design: the manifest's `checks:` field, where the ADR may put the timeout |
| `flai/cmd/serve_agent.go` | layout: `checksConfig`, the one caller of `ResolveChecks`, which `serve.Options.Checks` and the kluster pass's `checksConfigOf` read |
| `flai/internal/serve/checks_test.go` | layout: `TestResolveChecksPrefersTheHostOverTheManifestNeverBoth` |
| `flai/cmd/checks.go` | layout: `runChecksRun` reads the host's checks |
| `flai/cmd/import_commit.go`, `flai/cmd/import_commit_test.go` | layout: `flai import --commit` and `flai import test` run the host's `checks.commands` |
| `flai/cmd/serve_view.go`, `flai/cmd/serve_settings.go`, `flai/cmd/serve_settings_test.go` | layout: `settings.get`'s view and `flai serve settings` read the host's checks |
| `flai/internal/hostapi/settings.go`, `flai/internal/hostapi/settings_test.go`, `flai/internal/hostapi/writes_test.go` | co-change: `flai touches suggest`, 13% and 33%; `settings.check` and `settings.checks_timeout` map to `flai serve checks` |
| `docs/operators/settings.md`, `docs/users/flai-reference.md`, `docs/users/flai.md`, `design/system/flai-cli.md`, `docs/operators/index.md` | co-change: `flai touches suggest`, 10 to 27%; and design: each names the host's checks |
| `docs/operators/runbooks/migrate.md`, `design/system/project-manifest.md` | design: the migrate step names `flai serve checks show`; the manifest design lacks `checks:` |

Left out of `flai touches suggest`'s list: `flai/cmd/serve_actions.go` (64%), `flai/internal/hostapi/writes.go` (39%), and `flai/internal/serve/agents.go` (22%), which change with the host configuration in general but hold nothing of checks.

No folder touches. `after` S-0883: this story reads its ADR's decision on where a project's checks and timeout are named and which place wins. Without it the config shape and the precedence would be guessed.

S-0884 changes `flai/cmd/checks.go` and `flai/internal/serve/checks_test.go` too; each changes its own functions there, and a trial merge judges whether they may run together, so neither names the other in `after`.

Figures:

- Forecast 2h, raised from `flai forecast`'s 25m. A config shape read by four callers, a new flag, the host API's settings writes, seven documents and a regenerated reference, and a close-out that runs flai's integration and smoke tiers and flaiover's tests of the built flai. Delivery is set after S-0883's.
- Cost of delay value: waits for the operator's input on E-0037, asked on TH-1367.

### Accepted by the orchestrator

- Verified: 6b4a0cde6bdce32d0290c17ff46f72693cdbba7c
- At: 2026-12-08T06:52:39Z

Verdict: pass at 6b4a0cde6bdce32d0290c17ff46f72693cdbba7c; close-out passed every tier (integration, smoke included); all seven criteria met by the diff.
- 1: flai/cmd/checks_test.go, flai/internal/serve/checks_config.go, flai/internal/serve/checks_test.go, flai/cmd/serve_agent.go, flai/cmd/import_commit.go
- 2: flai/internal/config/config.go, flai/internal/config/config_test.go, flai/cmd/serve_checks.go, flai/cmd/serve_actions_test.go, flai/internal/hostapi/settings.go, flai/internal/hostapi/settings_test.go, flai/internal/hostapi/writes_test.go
- 3: flai/internal/serve/checks_config.go, flai/internal/manifest/manifest.go, flai/internal/manifest/manifest_test.go, flai/internal/serve/checks_test.go
- 4: flai/cmd/serve_view.go, flai/cmd/serve_settings.go, flai/cmd/serve_settings_test.go, flai/internal/hostapi/settings.go, flai/internal/hostapi/settings_test.go
- 5: flai/internal/config/config.go, flai/cmd/serve_checks.go, flai/internal/hostapi/settings.go, flai/internal/config/config_test.go
- 6: flai/internal/config/config.go, flai/internal/config/config_test.go, flai/internal/serve/checks_config.go
- 7: docs/operators/settings.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/index.md, docs/operators/runbooks/migrate.md, design/system/flai-cli.md, design/system/project-manifest.md
