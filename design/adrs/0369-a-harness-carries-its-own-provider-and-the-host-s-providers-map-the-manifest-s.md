---
id: ADR-0369
title: "A harness carries its own provider, and the host's providers map, the manifest's providers, and an agent's provider are retired, reported by flai check, and refused at the start they would change"
status: accepted
date: 2026-12-12
supersedes: [ADR-0129]
superseded_by: []
refines: [ADR-0132, ADR-0290, ADR-0367]
---

# ADR-0369 A harness carries its own provider, and the host's providers map, the manifest's providers, and an agent's provider are retired, reported by flai check, and refused at the start they would change

## Context

[ADR-0129](0129-a-story-s-agent-names-a-provider-beside-its-harness-and-model-and-the-providers.md) put where an agent's model calls go in a host-wide `providers` map, each entry a gateway's `api`, `base_url`, `key_env`, `spend_key_env`, and `models`, named by an agent's `provider` beside its `harness`, with a manifest override of the non-secret values. [ADR-0367](0367-a-harness-is-a-named-entry-a-project-keeps-on-the-host-with-a-type-an-enabled.md) then made a harness a named entry a project keeps on the host, with a type and the settings its type takes. One choice, where an agent's calls go and how they are made, is now split across two settings that must agree: the harness says how the agent runs, the provider where its calls go, and nothing ties the two. No project names a provider. The pricing of [ADR-0132](0132-a-story-s-cost-comes-from-its-provider-s-spend-log-when-it-has-a-provider-from.md), the budget identity of [ADR-0290](0290-the-host-s-budget-state-is-kept-per-provider-else-per-harness-program-and-login.md), and the Claude Code check all read the provider by its name.

## Decision

A harness carries its own provider, and the host's providers map, the manifest's providers, and an agent's provider are retired, reported by flai check, and refused at the start they would change.

### 1. A harness's provider

- A named harness, host-wide (`agent.harnesses.<name>`) or a project's (`agent.projects.<root>.harnesses.<name>`), of any type, may carry `api` (`anthropic-messages`, `openai-chat`, or `openai-responses`), `base_url`, `key_env`, the name of the variable that holds the gateway's key, `spend_key_env`, the name of the variable that holds a key that reads its spend where that differs, and `models`, the harness's model aliases on that gateway. They are checked as ADR-0129 checked a provider: `api`, `base_url`, and `key_env` together or none, a URL that parses, variable names that are names, and no key.
- A harness that carries a `base_url` has a provider; its provider's name is the harness's name. One without has none, and its adapter's own default stands.
- Choosing a harness for an agent is the whole choice of where its calls go. To send claude-code agents to a gateway, the operator adds or clones a harness of type `claude-code` with the gateway's values, and the agents name it, or sets them on the project's `Claude Code (Default)`.
- `flai serve agent harness <name>` sets them with `--api`, `--base-url`, `--key-env`, `--spend-key-env`, and `--model alias=name`, repeated, and `settings.harness` with the same keys; `settings.get` lists them on each harness, with whether each variable is set on the host, never its value.

### 2. What a start does with it

- A start reads the provider of the harness it starts on. `flai serve` copies the variable `key_env` names into the child's environment and refuses a start whose variable is unset or empty, as before.
- `claude-code` sets `ANTHROPIC_BASE_URL`, `ANTHROPIC_AUTH_TOKEN`, an empty `ANTHROPIC_API_KEY`, and the `ANTHROPIC_DEFAULT_*_MODEL` aliases, and refuses an `api` other than `anthropic-messages`, as ADR-0129 had it.
- `opencode` gives OpenCode the gateway as a provider of its own configuration, named by the harness, through `OPENCODE_CONFIG_CONTENT` ([ADR-0260](0260-the-opencode-adapter-gives-a-story-s-opencode-its-configuration-through-the.md)): its package by `api`, `@ai-sdk/anthropic` for `anthropic-messages`, `@ai-sdk/openai-compatible` for `openai-chat`, `@ai-sdk/openai` for `openai-responses`, its `baseURL`, its key read from the `key_env` variable, and `models`; the agent's model is then that provider's model.
- `container` passes the key variable by name into the container and the provider on to its inner harness, which sets its own variables as above.
- `command` gets `FLAI_PROVIDER`, the harness's name, `FLAI_PROVIDER_API`, `FLAI_PROVIDER_BASE_URL`, and `FLAI_PROVIDER_KEY_ENV`, and `{provider}` in its command is the harness's name.

### 3. Pricing, the budget, and the Claude Code check

- A run's start record keeps its harness's provider values, all but secrets, which hold none: `api`, `base_url`, `key_env`, and `spend_key_env`. ADR-0132's spend reader prices the run from those, so a harness changed or removed after the start prices the run it started as it was. A run whose record names only a retired provider's name, written before this decision, is priced by the harness or estimated, as one with no provider is.
- The budget state of ADR-0290 is kept per provider, now the name of the harness that carries it, else per harness program and login, as before. State kept under a retired provider's name matches no start; `flai serve budget clear` clears it.
- The Claude Code check is recorded per provider, now the name of a `claude-code` harness that carries one, else `anthropic`, as before, and reads the provider from the harness of the project's default agent.

### 4. What is retired, and how an old file is told

- The host configuration's `agent.providers`, the manifest's `providers`, an agent's `provider` (the manifest's default agent, its `planning`, `orchestration`, and `analysis` agents, each role's, and a story's front matter), `flai serve agent provider`, and the host method `settings.provider` are retired. The `--provider` flag of `flai agent set`, `flai story new`, and `flai edit` takes only an empty value, which removes the key, and refuses any other.
- An old file still loads: the configuration and the manifest parse the retired keys so that flai can report them, and nothing reads them otherwise.
- `flai check` reports a host configuration with a `providers` entry, a manifest with `providers`, and an agent, the manifest's or an open story's, that names a `provider`, each as a warning naming the harness setting that replaces it: `flai serve agent harness <name> --api <api> --base-url <url> --key-env <variable>`, with the entry's own values where the configuration has them.
- A start whose agent names a `provider` is refused with the same advice, so that nothing starts silently without the gateway it named.

## Consequences

- One setting says where an agent's calls go; a project that wants two gateways for one harness type keeps two harnesses.
- The host configuration, the manifest, the work item schema, the start, the usage reader, the budget, the Claude Code check, `flai serve agent harness`, the host API's settings, the dashboard's Agents page and agent fields, `docs/operators/settings.md`, `docs/users/flai.md`, and the living design change together.
- A configuration or a manifest an operator set up under ADR-0129 starts nothing on its provider until the operator moves the values to a harness; flai check and the refused start say how. Nothing is migrated: no project names a provider today.
- A model name's meaning is the gateway's, as before; flai keeps validating it by pattern only.

## Alternatives considered

- Keep the providers map and let a harness name a provider: two maps that must agree, and still a choice split in two.
- Migrate the providers map into harnesses automatically: no project names a provider, and a migration would guess which harness each provider belongs to.
- Drop the retired keys from the parsers: an old configuration would stop loading with a parse error rather than a report naming the fix.
