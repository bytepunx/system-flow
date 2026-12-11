---
id: T-3995
type: task
nature: improvement
title: Give a harness its provider fields, retire the providers map and an agent's provider key, and report what still names one
status: backlog
parent: S-0945
owner: alex
created: 2026-12-11T19:12:47Z
updated: 2026-12-11T19:12:47Z
transitions: []
stream: S-0945
tags: [cli]
touches: [flai/internal/config/config.go, flai/internal/config/config_test.go, flai/internal/manifest/provider.go, flai/internal/manifest/provider_test.go, flai/internal/manifest/agent.go, flai/internal/manifest/agent_test.go, flai/internal/check/check_layout.go, flai/internal/check/providers_test.go]
after: [T-3994]
---
# T-3995 Give a harness its provider fields, retire the providers map and an agent's provider key, and report what still names one

## Work

Add `api`, `base_url`, `key_env`, and `models` to a named harness in `flai/internal/config/config.go`, checked as `checkProviders` checks a provider today, for the types that take them; drop `Providers` from the host configuration and the manifest and `Provider` from an agent, keeping only what reads an old file to report it; and make `flai/internal/check/check_layout.go` report a host `providers` map or an agent's `provider`, naming the harness setting that replaces it. Move `ResolveProvider` in `flai/internal/manifest/provider.go` to resolve from a harness. Waits for T-3994, whose decision it implements.

## Done when

Tests cover a harness's provider fields and their checks, an old configuration and manifest reported, and `flai test` passes on the changed packages.

## Notes
