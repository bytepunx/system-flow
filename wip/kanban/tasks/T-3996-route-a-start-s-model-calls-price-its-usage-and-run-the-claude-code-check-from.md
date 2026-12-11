---
id: T-3996
type: task
nature: improvement
title: Route a start's model calls, price its usage, and run the Claude Code check from the provider of the harness it started on
status: backlog
parent: S-0945
owner: alex
created: 2026-12-11T19:12:53Z
updated: 2026-12-11T19:12:53Z
transitions: []
stream: S-0945
tags: [cli]
touches: [flai/internal/serve/agents_start.go, flai/internal/serve/agents_test.go, flai/internal/serve/usage.go, flai/internal/serve/usage_test.go, flai/internal/serve/claudecheck.go, flai/internal/serve/claudecheck_test.go, flai/internal/harness/adapters.go, flai/internal/harness/harness_test.go]
after: [T-3995]
---
# T-3996 Route a start's model calls, price its usage, and run the Claude Code check from the provider of the harness it started on

## Work

Make `provide` in `flai/internal/serve/agents_start.go` take the provider from the run's harness, `claudeCodeProvider` in `flai/internal/harness/adapters.go` and the opencode adapter set the gateway from it, `usage.go` price a run from its harness's provider (ADR-0132), and `claudecheck.go` read it the same way; refuse a start whose agent still names a `provider`, with the harness setting that replaces it. Waits for T-3995, whose fields it reads.

## Done when

Tests cover a start routed through a harness's provider, its pricing, and the refused old agent, and `flai test` passes on `flai/internal/serve` and `flai/internal/harness`.

## Notes
