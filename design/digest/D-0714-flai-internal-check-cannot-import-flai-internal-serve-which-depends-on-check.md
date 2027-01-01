---
id: D-0714
title: "flai/internal/check cannot import flai/internal/serve, which depends on check through verify and closeout: text or logic both need, such as the host-wide checks refusal, lives in flai/internal/config or another package below both"
kind: decision
sources: [S-0886, T-3751, S-1091, S-1117]
topics: [go, code, checks, architecture]
paths: [flai/internal/config/config.go, flai/internal/check/hostchecks.go, flai/internal/serve/checks_config.go, flai/internal/harness/refused_blocks.go, flai/domains.yaml]
date: 2026-12-08
status: active
absorbed_by: ""
asked_again: []
cited: [T-4699]
---

# D-0714 flai/internal/check cannot import flai/internal/serve, which depends on check through verify and closeout: text or logic both need, such as the host-wide checks refusal, lives in flai/internal/config or another package below both

S-0886's T-3751 made `flai check` advise `checks.host-wide` with the same words `flai serve` refuses a checks run with. The refusal text had been `serve.HostWideRefusal`, and a sub-agent had copied it into package `check`.

Package `check` cannot import `serve`: `serve` depends on `check`, so the import would be a cycle. Four of the packages `serve` imports import `check` directly: `verify`, `hostapi`, `itemedit`, and `mergequeue`. `closeout` does not, whatever the title says. The text moved to the method `config.ChecksConfig.HostWideRefusal` in `flai/internal/config/config.go`, beside `HostWideHeld`, which both packages read, and the copy in `check` was removed.

A story that wants `flai check` to say what `flai serve` says, or to reuse a serve rule, puts the shared part in `config` or another package below both, not in `serve`. `go list -deps ./internal/serve` shows `internal/check` among serve's dependencies.

- S-0886, Decisions: "T-3751: the refusal text moved from serve.HostWideRefusal to the method config.ChecksConfig.HostWideRefusal, since package check cannot import serve (serve imports check); the sub-agent's copy in check was removed."

S-1091 did so for the options of an agent its harness refuses, which the writers, `flai check`, and flai serve's thread all name. The judging is in `flai/internal/harness` (`refused.go` and `refused_blocks.go`), which takes how a harness name resolves as an argument and reads no host configuration. The list of open stories with a refused option is `RefusedStories` in `flai/internal/check/hostchecks.go`, which `serve` calls, since `serve` may import `check`. From its Decisions (`wip/archive/agents/S-1091.md`): "one piece, flai/internal/harness/refused_blocks.go, [...] so that the writers, flai check, and the thread cannot name different options."

Sources: the Decisions of wip/archive/agents/S-0886.md and wip/archive/agents/S-1091.md. D-0420 and D-0459 record two other packages that cannot import `serve` or `cmd`.

Since S-1117, `flai/domains.yaml` says which way every such import may go: `check` stands below `hostapi` and `serve`, and a package imports only its own domain and those its domain names ([ADR-0431](../adrs/0431-flai-s-code-is-divided-into-domains-inside-one-go-module-and-one-binary-imports.md), [code-domains.md](../system/code-domains.md)). Test files are judged by the same rule. So the package below both is looked up there.
