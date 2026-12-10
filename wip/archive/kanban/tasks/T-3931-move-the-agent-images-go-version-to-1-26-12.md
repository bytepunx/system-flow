---
id: T-3931
type: task
nature: remediation
title: Move the agent images' GO_VERSION to 1.26.12
status: done
parent: S-0924
owner: alex
created: 2026-12-10T02:36:39Z
updated: 2026-12-10T04:11:56Z
transitions:
  - to: ready
    at: 2026-12-10T04:06:51Z
    by: agent-S-0924
  - to: in-progress
    at: 2026-12-10T04:06:51Z
    by: agent-S-0924
  - to: done
    at: 2026-12-10T04:11:56Z
    by: agent-S-0924
stream: S-0924
tags: [cli, security]
touches: [flai/images/system-flow/Dockerfile, flai/images/bedrock/Dockerfile]
usage:
  source: log
  seconds: 305
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 13
      output: 3422
      cache_read: 986225
      cache_write: 35199
      cost: 0.5235
---
# T-3931 Move the agent images' GO_VERSION to 1.26.12

## Work

Set `ARG GO_VERSION=1.26.12` in `flai/images/system-flow/Dockerfile` and `flai/images/bedrock/Dockerfile`, so that the agent's tests, lint, and `govulncheck` and the bedrock `tree` target build with the Go the release builds with.

Both Dockerfiles say golang publishes 1.26.0 on Alpine 3.23 at the newest. Find on Docker Hub the newest Alpine release that `golang:1.26.12-alpine` is published on, set `GO_ALPINE_VERSION` to it in each file, and correct those comments. `flai/images/bedrock/Dockerfile` is a release Dockerfile: replace its golang `FROM`'s `@sha256:` with the index digest of the new tag, read from the registry, never guessed.

This task waits for no other: it changes the two Dockerfiles alone, and the version it writes is the one this story fixes, go1.26.12.

## Done when

- Both Dockerfiles default `GO_VERSION` to 1.26.12, on a `GO_ALPINE_VERSION` that golang publishes for it.
- The bedrock golang `FROM` names that tag's index digest.
- `scripts/ci-pins.sh` passes.
- Where Docker is at hand, `scripts/agent-image.sh --layer` builds the layer and `go version` in it says go1.26.12; otherwise the narrative says the build is left to the operator.

## Notes
