---
id: S-0943
type: story
nature: feature
title: A project keeps named harnesses of its own, each with a type, an enabled flag, and its settings, seeded with Claude Code (Default)
status: done
parent: E-0038
owner: alex
created: 2026-12-11T19:07:44Z
updated: 2026-12-11T21:42:43Z
transitions:
  - to: ready
    at: 2026-12-11T19:26:18Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-11T20:18:52Z
    by: agent-S-0943
  - to: review
    at: 2026-12-11T21:40:38Z
    by: agent-S-0943
  - to: done
    at: 2026-12-11T21:42:43Z
    by: orchestrator
tags: [cli]
topics: [agents, harness, settings]
touches: [design/adrs/README.md, flai/internal/config/config.go, flai/internal/config/config_test.go, flai/internal/harness/harness_test.go, flai/cmd/serve_harness.go, flai/cmd/serve_agent.go, flai/cmd/serve_actions_test.go, flai/internal/hostapi/settings.go, flai/internal/hostapi/settings_test.go, docs/operators/settings.md, docs/users/flai.md, docs/users/flai-reference.md, design/system/flai-cli.md, design/adrs/0367-a-harness-is-a-named-entry-a-project-keeps-on-the-host-with-a-type-an-enabled.md, flai/cmd/serve_settings.go, flai/cmd/serve_view.go, flai/cmd/serve_view_test.go]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4917
  priced_by: harness
  turns:
    - day: 2026-12-11
      ceremony: 1
      work: 40
  models:
    - model: claude-opus-5-5
      input: 396
      output: 176494
      cache_read: 24230226
      cache_write: 1123959
      cost: 14.986
  strategic:
    - kind: orchestrator
      seconds: 195
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 32
          output: 247
          cache_read: 1429891
          cache_write: 99741
          cost: 0.5336
        - model: claude-sonnet-5-5
          input: 2
          output: 715
          cache_read: 34124
          cache_write: 875
          cost: 0.0301
cost_of_delay:
  value: 31.2
  by: planner-E-0038
  at: 2026-12-11T19:19:59Z
forecast:
  duration: 39m
  delivery: 2026-12-11T21:10:00Z
  basis: "Its own forecast of 39m; 1st in the pull order with an in-progress limit of 2, behind S-0947 and S-0951."
  by: flai
  at: 2026-12-11T19:58:17Z
finalized:
  by: orchestrator
  at: 2026-12-11T19:25:44Z
---
# S-0943 A project keeps named harnesses of its own, each with a type, an enabled flag, and its settings, seeded with Claude Code (Default)

## Goal

A harness today is an adapter type (`claude-code`, `command`, `container`, `opencode`) with one block of host settings per type, so a project cannot hold two differently configured Claude Code harnesses, name one, turn one off, or copy one. Make a harness a named entry the project owns on the host: a name the operator gives, the adapter type it runs, an enabled flag, and the settings its type takes (program, arguments, guard, `deny_protected`, images, network, login, outside folders). Every project lists the machine-level default as a harness named `Claude Code (Default)`, which reads the host-wide settings until the project changes it. A harness can be added, cloned under a new name, enabled or disabled, and removed, through `flai serve agent harness` and the host API, so that the dashboard's Harnesses page and the agents that name a harness can build on it.

## Acceptance criteria

- [x] An ADR records the named harness: a name the operator gives, its type, its enabled flag, where the host keeps it per project, and how `Claude Code (Default)` reads the machine-level default until the project overrides it.
- [x] The host configuration keeps, per project, a map of harnesses by name, each with its type, `enabled`, and its type's settings; a configuration written by an older flai, keyed by type, still loads and reads as harnesses of the same names.
- [x] Every served project lists `Claude Code (Default)`, of type `claude-code`, enabled, without any command run, and the host-wide harness settings are its values until the project sets its own.
- [x] `flai serve agent harness` adds a harness by name and type, clones one under a new name with every setting copied, enables and disables one, and removes one, each for this project, and refuses a duplicate name, an unknown type, and the removal of `Claude Code (Default)`.
- [x] `settings.get` lists the project's harnesses with name, type, enabled, and settings, and the host API writes the same changes the command makes, under the `settings` host action.
- [x] `docs/operators/settings.md` indexes every new key, `docs/users/flai.md` describes the commands, and `design/system/flai-cli.md` has a section on named harnesses.

## Tasks
- T-3984 Write the ADR for named harnesses kept per project on the host
- T-3985 Keep harnesses by name per project in the host configuration and list Claude Code (Default) for every project
- T-3986 Add, clone, enable, disable, and remove a project's harness with flai serve agent harness
- T-3987 List and change the project's named harnesses through the host API's settings methods
- T-3988 Describe named harnesses in the settings index, the user guide, the command reference, and the CLI design

## Notes

Harness names may hold spaces and capitals, such as `Claude Code (Default)`; the manifest's `harnessPattern` (`flai/internal/manifest/agent.go`) is left to the story that lets agents name a harness by name. This story only keeps and edits harnesses; what an agent names, and the count of agents using each harness, come after.

### Planning

Touches, and where each came from:

- `flai/internal/config/config.go` and its test: layout. `HarnessHost`, `ProjectAgent`, `ForProject`, and `WithHarness` keep the harness settings per project on the host (ADR-0261) (T-3985).
- `flai/internal/harness/harness.go` and its test: layout. `For` picks the adapter by harness name today (T-3985).
- `flai/cmd/serve_harness.go`, `flai/cmd/serve_agent.go`, `flai/cmd/serve_actions_test.go`: layout and co-change. `newServeAgentHarnessCmd` and the agent view live there, and `serve_actions_test.go` is where the harness command is tested; `flai touches suggest` lists it among the seeds' co-changes (T-3986).
- `flai/internal/hostapi/settings.go` and its test: layout. `settings.get` and `settings.harness` read and write the harnesses for the dashboard (T-3987).
- `design/adrs/README.md`: the ADR index the new ADR joins (T-3984).
- `docs/operators/settings.md`, `docs/users/flai.md`, `design/system/flai-cli.md`: the criteria name them. `docs/users/flai-reference.md`: co-change, first in `flai touches suggest`; `make flai-reference` regenerates it when commands change (T-3988).
- Left out: `docs/operators/index.md`, `design/system/workflow.md`, and `template/CHANGELOG.md`, which `flai touches suggest` ranks high only because they change with nearly every story.

The story names no `after`: it reads nothing another open story writes.

Figures:

- Forecast 39m, delivery 2026-12-11T21:11:00Z: `flai forecast` as given, 116 s per unit of size over 164 done feature stories on claude-opus-5-5 in the large band, times size 20. Kept: no measurement says the config change is easier or harder than the median.
- Cost of delay 31.20 USD a week: `flai cod`, this story's 39m share of E-0038's 500 USD a week penalty over the 10h25m forecast for its 14 open stories. Kept as computed.

### Accepted by the orchestrator

- Verified: ea7a66cb6fa5435b7400a1905cd346e6fe1074aa
- At: 2026-12-11T21:42:43Z

Verdict: All six acceptance criteria are met, every changed file is under the story's touches, and no convention breach was found.
- 1: design/adrs/0367-a-harness-is-a-named-entry-a-project-keeps-on-the-host-with-a-type-an-enabled.md, design/adrs/README.md
- 2: flai/internal/config/config.go, flai/internal/config/config_test.go, flai/internal/harness/harness_test.go
- 3: flai/internal/config/config.go, flai/internal/config/config_test.go, flai/cmd/serve_view.go, flai/cmd/serve_view_test.go
- 4: flai/cmd/serve_harness.go, flai/cmd/serve_agent.go, flai/cmd/serve_actions_test.go, docs/users/flai-reference.md
- 5: flai/internal/hostapi/settings.go, flai/internal/hostapi/settings_test.go, flai/cmd/serve_settings.go, flai/cmd/serve_view.go, flai/cmd/serve_view_test.go
- 6: docs/operators/settings.md, docs/users/flai.md, design/system/flai-cli.md
