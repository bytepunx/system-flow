---
id: T-3929
type: task
nature: remediation
title: Build flai with go1.26.12 through flai/go.mod's toolchain line
status: done
parent: S-0924
owner: alex
created: 2026-12-10T02:36:32Z
updated: 2026-12-10T04:11:49Z
transitions:
  - to: ready
    at: 2026-12-10T04:06:50Z
    by: agent-S-0924
  - to: in-progress
    at: 2026-12-10T04:06:50Z
    by: agent-S-0924
  - to: done
    at: 2026-12-10T04:11:49Z
    by: agent-S-0924
stream: S-0924
tags: [cli, security]
touches: [flai/go.mod]
usage:
  source: log
  seconds: 299
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 7
      output: 1749
      cache_read: 504108
      cache_write: 17992
      cost: 0.2676
---
# T-3929 Build flai with go1.26.12 through flai/go.mod's toolchain line

## Work

Add `toolchain go1.26.12` to `flai/go.mod` below its `go 1.26.0` line. CI's `actions/setup-go` reads `go-version-file: flai/go.mod` in every workflow, the release build and `vulnerability-scan.yml` among them, so they then build and scan with go1.26.12. The `go` line stays 1.26.0: an agent image with Go 1.26.0 and `GOTOOLCHAIN=local` ignores the toolchain line and still builds the tree until it is rebuilt, and `scripts/flai-build-stamp-test.sh` runs with `GOTOOLCHAIN=local` too.

First check that the pinned `actions/setup-go` (v7.0.0) installs the `toolchain` line's version, not the `go` line's. If it does not, raise the `go` line to `1.26.12` instead, and say why in the narrative's `## Decisions`.

Then run `govulncheck` v1.10.0 over `./...` in `flai/` with go1.26.12, as `vulnerability-scan.yml` does, for example `GOTOOLCHAIN=go1.26.12 go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...`. Write its last lines in the narrative.

This task waits for no other: it changes `flai/go.mod` alone.

## Done when

- `flai/go.mod` names go1.26.12 in the line `actions/setup-go` reads.
- `govulncheck` v1.10.0 run with go1.26.12 over `flai/` reports no vulnerability that flai's code reaches.
- `go build ./...` and `go vet ./...` pass in `flai/` with the agent image's Go.

## Notes
