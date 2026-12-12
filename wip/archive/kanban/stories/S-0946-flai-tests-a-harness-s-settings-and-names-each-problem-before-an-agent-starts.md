---
id: S-0946
type: story
nature: feature
title: flai tests a harness's settings and names each problem before an agent starts on it
status: done
parent: E-0038
owner: alex
created: 2026-12-11T19:08:45Z
updated: 2026-12-12T08:28:59Z
transitions:
  - to: ready
    at: 2026-12-12T07:28:50Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-12T07:28:57Z
    by: agent-S-0946
  - to: review
    at: 2026-12-12T08:27:12Z
    by: agent-S-0946
  - to: done
    at: 2026-12-12T08:28:59Z
    by: orchestrator
tags: [cli]
topics: [agents, harness, settings]
touches: [flai/internal/harness/probe.go, flai/internal/harness/probe_test.go, flai/cmd/serve_harness.go, flai/internal/hostapi/settings.go, flai/internal/hostapi/settings_test.go, docs/users/flai.md, docs/users/flai-reference.md, design/system/flai-cli.md, docs/operators/settings.md, flai/cmd/serve_harness_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/hostapi/writes_test.go, flaiover/src/lib/server/agent.ts]
after: [S-0945]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 3507
  priced_by: harness
  turns:
    - day: 2026-12-12
      ceremony: 1
      work: 47
  models:
    - model: claude-opus-5-5
      input: 276
      output: 102614
      cache_read: 18395816
      cache_write: 934569
      cost: 11.4437
  strategic:
    - kind: orchestrator
      seconds: 126
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 35
          output: 381
          cache_read: 1441727
          cache_write: 172224
          cost: 0.567
        - model: claude-sonnet-5-5
          input: 6
          output: 65
          cache_read: 45733
          cache_write: 35399
          cost: 0.0685
cost_of_delay:
  value: 21.6
  by: planner-E-0038
  at: 2026-12-11T19:20:37Z
forecast:
  duration: 27m
  delivery: 2026-12-12T09:05:00Z
  basis: "Its own forecast of 27m; 4th in the pull order with an in-progress limit of 2, behind S-0944, S-0241 and S-0935."
  by: flai
  at: 2026-12-12T07:28:33Z
finalized:
  by: orchestrator
  at: 2026-12-11T19:21:54Z
---
# S-0946 flai tests a harness's settings and names each problem before an agent starts on it

## Goal

A typo in a harness's program, arguments, image, or provider is found today only when an agent fails to start on it, often hours later and in the serve journal. Give the operator a test of one harness that checks what can be checked without starting an agent and names each problem with its fix: `flai serve agent harness test <name>` and a host method the dashboard's Harnesses page calls from its Test button.

## Acceptance criteria

- [x] `flai serve agent harness test <name>` checks, for the harness's type: the program is found and answers its version; each argument is one the program accepts, where the program can say; the guard is reachable when it is `flai guard`; the image exists for a `container` harness; and, when it carries a provider, the key's variable is set in `flai serve`'s environment and the base URL parses.
- [x] Each check answers passed, failed with what is wrong and the setting that fixes it, or skipped with why, and the command exits non-zero when any failed; `--json` gives the same.
- [x] The host method `settings.harness_test` answers the same result for a harness of the project, under no host action but `settings` read access, and spends no model call.
- [x] `docs/users/flai.md` describes the test, `docs/users/flai-reference.md` is regenerated, and `design/system/flai-cli.md`'s named harness section lists the checks.

## Tasks
- T-4000 Probe a named harness's settings by its type and answer each check passed, failed with its fix, or skipped
- T-4001 Add flai serve agent harness test, exiting non-zero when a check failed
- T-4002 Answer a harness's probe through the host method settings.harness_test
- T-4003 Describe the harness test in the user guide, the command reference, and the named harness section of the CLI design

## Notes

The test makes no model call, so it costs nothing; whether a login is still valid is left to the start, which the budget state already handles (ADR-0332).

### Planning

Touches, and where each came from:

- `flai/internal/harness/probe.go` and its test: layout, a new file beside the adapters, which know each type's program and settings (T-4000).
- `flai/cmd/serve_harness.go`, `flai/cmd/serve_actions_test.go`: layout, the harness command and its tests (T-4001).
- `flai/internal/hostapi/settings.go`, `settings_test.go`, `contract_test.go`: layout, the settings reads and the host API's contract test (T-4002).
- `docs/users/flai.md`, `docs/users/flai-reference.md`, `design/system/flai-cli.md`: the criteria name them (T-4003).
- Left out: `flai/internal/hostapi/writes_host.go`, declared at first, since the test is a read; and the hub documents `flai touches suggest` ranks first (`docs/operators/index.md`, `design/system/workflow.md`, `template/CHANGELOG.md`).

`after`: S-0945. The test checks a harness's provider fields (`key_env`, `base_url`) that S-0945 adds to the named harness, which S-0943 defines; S-0945 itself waits for S-0943, so this story reads both on main.

Figures:

- Forecast 27m, delivery 2026-12-11T23:48:00Z: `flai forecast` as given, 116 s per unit of size over 164 done feature stories on claude-opus-5-5 in the large band, times size 14. Kept.
- Cost of delay 21.60 USD a week: `flai cod`, the 27m share of E-0038's 500 USD a week penalty over 10h25m forecast for its 14 open stories. Kept as computed.

### Accepted by the orchestrator

- Verified: fcc5d90747d0226262f48f450ec35205b29a9d42
- At: 2026-12-12T08:28:59Z

Verdict: pass at fcc5d90747d0226262f48f450ec35205b29a9d42
- 1: flai/internal/harness/probe.go, flai/internal/harness/probe_test.go, flai/cmd/serve_harness.go, flai/cmd/serve_harness_test.go
- 2: flai/internal/harness/probe.go, flai/cmd/serve_harness.go, flai/cmd/serve_harness_test.go
- 3: flai/internal/hostapi/settings.go, flai/internal/hostapi/settings_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/hostapi/writes_test.go, flaiover/src/lib/server/agent.ts
- 4: docs/users/flai.md, docs/users/flai-reference.md, design/system/flai-cli.md, docs/operators/settings.md
