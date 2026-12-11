---
id: S-0945
type: story
nature: improvement
title: A harness carries its own provider, and the host's providers map and an agent's provider key are retired
status: backlog
parent: E-0038
owner: alex
created: 2026-12-11T19:08:35Z
updated: 2026-12-11T19:25:45Z
transitions: []
tags: [cli, dashboard]
topics: [agents, harness, settings, providers]
touches: [design/adrs/README.md, design/adrs/0129-a-story-s-agent-names-a-provider-beside-its-harness-and-model-and-the-providers.md, flai/internal/config/config.go, flai/internal/config/config_test.go, flai/internal/manifest/provider.go, flai/internal/manifest/provider_test.go, flai/internal/manifest/agent.go, flai/internal/manifest/agent_test.go, flai/internal/check/check_layout.go, flai/internal/check/providers_test.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_test.go, flai/internal/serve/usage.go, flai/internal/serve/usage_test.go, flai/internal/serve/claudecheck.go, flai/internal/serve/claudecheck_test.go, flai/internal/harness/adapters.go, flai/internal/harness/harness_test.go, flai/cmd/serve_provider.go, flai/cmd/serve_harness.go, flai/cmd/serve_actions_test.go, flai/internal/hostapi/settings.go, flai/internal/hostapi/settings_test.go, flaiover/src/lib/server/agent.ts, flaiover/src/lib/components/SettingsPanel.svelte, flaiover/src/lib/components/SettingsPanel.svelte.test.ts, flaiover/src/lib/settings.ts, flaiover/src/lib/settings.test.ts, flaiover/src/lib/settingspages.ts, flaiover/src/lib/settingspages.test.ts, flaiover/src/lib/components/AgentFields.svelte, template/root/system-flow.yaml.tmpl, design/system/project-manifest.md, docs/operators/settings.md, docs/users/flai.md, docs/users/flai-reference.md, docs/users/flaiover.md]
after: [S-0943]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 21
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 5
          output: 37
          cache_read: 227452
          cache_write: 32264
          cost: 0.0905
cost_of_delay:
  value: 48
  by: planner-E-0038
  at: 2026-12-11T19:20:28Z
forecast:
  duration: 1h
  delivery: 2026-12-11T23:15:00Z
  basis: "flai forecast gave 1h23m (median 118 s per unit over 227 done improvement stories on claude-opus-5-5, large band, size 42); cut to 1h because about a third of its 37 touches remove provider code, rows, and a section, which takes less than new code."
  by: planner-E-0038
  at: 2026-12-11T19:18:20Z
finalized:
  by: orchestrator
  at: 2026-12-11T19:25:45Z
---
# S-0945 A harness carries its own provider, and the host's providers map and an agent's provider key are retired

## Goal

A gateway an agent's model calls go through (ADR-0129) is a host-wide `providers` map today, named by an agent's `provider` beside its harness. No project uses it, and it splits one choice across two settings. Make the provider part of a named harness: a harness may carry the gateway's API, base URL, the name of its key's variable, and its model aliases, so that choosing a harness for an agent is the whole choice of where its calls go. Retire the host's `providers` map, the manifest's `providers` override, an agent's `provider` key, and `flai serve agent provider`.

## Acceptance criteria

- [ ] An ADR superseding ADR-0129 records that a harness carries its provider, and what becomes of a host configuration or a manifest that still names a provider.
- [ ] A harness of type `claude-code` or `opencode` takes `api`, `base_url`, `key_env`, and `models` through `flai serve agent harness` and the host API, and a start on it routes the model's calls to that gateway as a provider did.
- [ ] Usage pricing (ADR-0132) and the Claude Code check read the provider from the harness the run started on.
- [ ] A host configuration with a `providers` map, or a manifest whose agent names `provider`, is reported by `flai check` and by the start it would affect, each naming the harness setting that replaces it; nothing starts silently without the gateway it named.
- [ ] `flai serve agent provider` and the `settings.provider` host method are removed, and `docs/operators/settings.md` and `docs/users/flai.md` drop their rows and describe the harness's provider fields.

## Tasks
- T-3994 Write the ADR, superseding ADR-0129, for a harness that carries its own provider
- T-3995 Give a harness its provider fields, retire the providers map and an agent's provider key, and report what still names one
- T-3996 Route a start's model calls, price its usage, and run the Claude Code check from the provider of the harness it started on
- T-3997 Set a harness's provider with flai serve agent harness and the host API, and remove flai serve agent provider and settings.provider
- T-3998 Remove the Providers section and settings.provider from the dashboard
- T-3999 Describe a harness's provider in the manifest design, the settings index, and the guides, and drop the providers rows

## Notes

This story writes the provider paragraphs of `design/system/project-manifest.md` and `docs/operators/settings.md`, and the provider fields of a harness in `docs/users/flai.md`; the story that lets agents name a harness writes the agent's `harness` and `enabled` paragraphs there. It also removes the dashboard's Providers section, since the host method it calls goes with the providers (T-3998), which is why it carries the `dashboard` tag.

### Planning

Touches, and where each came from:

- `flai/internal/config/config.go` and its test, `flai/internal/manifest/provider.go` and its test, `flai/internal/manifest/agent.go` and its test, `flai/internal/check/check_layout.go`, `flai/internal/check/providers_test.go`: layout. `AgentStart.Providers`, `WithProvider`, `checkProviders`, `Provider`, `ResolveProvider`, an agent's `Provider`, and `HostProviderProblems` (T-3995).
- `flai/internal/serve/agents_start.go` (`provide`), `usage.go`, `claudecheck.go`, their tests, and `flai/internal/harness/adapters.go` (`claudeCodeProvider`), `harness_test.go`: layout, where the provider is read at a start, in pricing, and in the Claude Code check (T-3996). `flai touches suggest` lists `harness.go` among the co-changes; the adapter's provider code is in `adapters.go`.
- `flai/cmd/serve_provider.go`, `flai/cmd/serve_harness.go`, `flai/cmd/serve_actions_test.go`, `flai/internal/hostapi/settings.go` and its test: layout, the command and method removed and the harness flags added (T-3997).
- `flaiover/src/lib/server/agent.ts`, `SettingsPanel.svelte` and its test, `settings.ts` and its test, `settingspages.ts` and its test, `AgentFields.svelte`: layout and co-change (`flai touches suggest` ranks `design/system/flaiover-dashboard.md` second); the allow-list names `settings.provider`, the Agents page has a `providers` section, and the agent fields a provider (T-3998).
- `design/adrs/README.md` and the ADR-0129 file, for its `superseded_by` (T-3994).
- `template/root/system-flow.yaml.tmpl` (its commented `providers:`), `design/system/project-manifest.md`, `docs/operators/settings.md`, `docs/users/flai.md`, `docs/users/flai-reference.md`, `docs/users/flaiover.md`: design and the criteria (T-3999).
- Left out: hub documents `flai touches suggest` ranks first (`design/system/flai-cli.md`, `docs/operators/index.md`, `design/system/workflow.md`, `template/CHANGELOG.md`), and `flai/internal/hostapi/writes.go`, which the settings methods do not live in.

`after`: S-0943. This story adds provider fields to the named harness S-0943 defines in the host configuration and resolves a start's provider from it.

Figures:

- Forecast 1h, delivery 2026-12-11T23:15:00Z: `flai forecast` gave 1h23m, 118 s per unit of size over 227 done improvement stories on claude-opus-5-5 in the large band, times size 42. Cut to 1h: about a third of its 37 touches remove provider code, rows, and a section, which takes less than writing new code.
- Cost of delay 48.00 USD a week: `flai cod` on the 1h forecast, its share of E-0038's 500 USD a week penalty over 10h25m forecast for its 14 open stories. Kept as computed.
