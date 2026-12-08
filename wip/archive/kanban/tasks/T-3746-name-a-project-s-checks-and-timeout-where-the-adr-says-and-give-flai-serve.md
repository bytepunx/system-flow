---
id: T-3746
type: task
nature: improvement
title: Name a project's checks and timeout where the ADR says, and give flai serve checks the project it acts on
status: done
parent: S-0885
owner: alex
created: 2026-12-08T03:16:01Z
updated: 2026-12-08T06:01:22Z
transitions:
  - to: ready
    at: 2026-12-08T05:34:19Z
    by: agent-S-0885
  - to: in-progress
    at: 2026-12-08T05:34:21Z
    by: agent-S-0885
  - to: done
    at: 2026-12-08T06:01:22Z
    by: agent-S-0885
stream: S-0885
tags: [flai]
touches: [flai/internal/config/config.go, flai/internal/config/config_test.go, flai/internal/manifest/manifest.go, flai/internal/manifest/manifest_test.go, flai/internal/serve/checks_config.go, flai/internal/serve/checks_test.go, flai/cmd/serve_checks.go, flai/cmd/serve_actions_test.go, docs/operators/settings.md, docs/users/flai-reference.md]
usage:
  source: log
  seconds: 1621
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 92
      output: 29632
      cache_read: 5836595
      cache_write: 252326
      cost: 3.2039
---
# T-3746 Name a project's checks and timeout where the ADR says, and give flai serve checks the project it acts on

## Work

ADR-0341 §1 and §2 decide the shape. S-0886, not this task, builds the move, the refusal, and the warnings of §4.

- `flai/internal/config/config.go`: `ChecksConfig` gains `Projects map[string]ProjectChecks` (`json:"projects,omitempty"`), keyed by the project's main-checkout root as `agent.projects` is, and validated as `checkProjects` validates that map (an absolute path, or refused). `ProjectChecks` is `{Commands []NamedCommand "commands,omitempty"; TimeoutMinutes int "timeout_minutes,omitempty"}`. Add `func (c ChecksConfig) Project(root string) ProjectChecks`. The host-wide `checks.commands` and `checks.timeout_minutes` stay, still parse, and keep today's reach as the legacy fallback below.
- Move the check-name rule to config: `config.CheckName` (the regexp `^[A-Za-z0-9][A-Za-z0-9._-]{0,31}$`, today `checkName` in `flai/internal/hostapi/settings.go`) or `config.ValidCheckName(string) bool`. Do not edit `hostapi/settings.go`; T-3748 points it at config's rule.
- `flai/internal/manifest/manifest.go`: add `ChecksTimeoutMinutes int` with yaml/json `checks_timeout_minutes,omitempty` beside `Checks`; refuse a negative value where the manifest is validated. Parse test in `manifest_test.go`.
- `flai/internal/serve/checks_config.go`: add a resolver for one project, keeping `ResolveChecks` for its callers until T-3747 moves them:
  - `ResolveProjectChecks(cfg config.ChecksConfig, root string, m manifest.Manifest) ProjectChecks` (or a signature of the same reach) answering the commands, the timeout, and where each came from.
  - Commands: the project override's when it names any (source `project`); else the host-wide `checks.commands` when it names any (source `host-wide`, the legacy reach S-0886 replaces with a refusal); else the manifest's `checks:` (source `manifest`); else none (source empty). Never a merge.
  - Timeout, field by field: the override's `timeout_minutes` when set (`project`); else the manifest's `checks_timeout_minutes` (`manifest`); else the host-wide `checks.timeout_minutes` (`host-wide`); else 15 (`default`).
  - Tests in `checks_test.go`: each step of both orders, and two roots with their own entries resolving apart.
- `flai/cmd/serve_checks.go`: `set`, `timeout`, `clear`, and `show` (and the bare `flai serve checks`) take `--project <root>`, defaulting to the project of the working directory and refusing with neither, resolved to its main checkout as `agentScope` does in `serve_agent.go` (reuse it or a sibling; no `--all-projects`). They write and read that project's entry alone; an entry left with no commands and no timeout is removed. `set` refuses a name `config`'s rule refuses, with the same words as the host API. `show` prints, and with `--json` answers, the project's root, its override (commands, timeout), the host-wide list when the host holds one, the manifest's `checks:` and `checks_timeout_minutes`, and which applies (`applies`: source, commands, timeout_minutes, timeout_from), and whether the checks action is on for it. Update the help text to say the commands are the project's own.
- Tests: `TestChecksRoundTrip` in `config_test.go` (two projects' entries round-trip apart; a file holding only the host-wide keys still parses) and `TestServeChecksCommands` in `serve_actions_test.go` (set/timeout/clear on one project leave another's entry as it was; a 33-character name is refused; show names the source).
- Keep the settings index and the reference current, since their tests fail otherwise: add rows for `checks.projects` and the manifest's `checks_timeout_minutes` in `docs/operators/settings.md`, and regenerate `docs/users/flai-reference.md` with `make flai-reference` for the new flag. T-3749 writes the prose.

Waits for nothing in this story: it is the first layer.

## Done when

- The configuration holds each project's checks and timeout apart, the host-wide keys still parse, the resolver answers each project's commands and timeout with their source, and `flai serve checks` acts on the project it names.
- `flai test` passes on the changed paths.

## Notes
