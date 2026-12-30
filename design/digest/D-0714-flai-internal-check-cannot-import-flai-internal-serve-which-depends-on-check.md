---
id: D-0714
title: "flai/internal/check cannot import flai/internal/serve, which depends on check through verify and closeout: text or logic both need, such as the host-wide checks refusal, lives in flai/internal/config or another package below both"
kind: decision
sources: [S-0886, T-3751]
topics: [go, code, checks]
paths: [flai/internal/config/config.go, flai/internal/check/hostchecks.go, flai/internal/serve/checks_config.go]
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

Sources: the Decisions of wip/archive/agents/S-0886.md. D-0420 and D-0459 record two other packages that cannot import `serve` or `cmd`.
