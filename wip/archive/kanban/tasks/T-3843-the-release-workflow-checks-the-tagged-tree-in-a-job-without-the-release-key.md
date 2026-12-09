---
id: T-3843
type: task
nature: remediation
title: The release workflow checks the tagged tree in a job without the release key, and GoReleaser runs no before hooks
status: done
parent: S-0909
owner: alex
created: 2026-12-09T05:06:18Z
updated: 2026-12-09T20:57:34Z
transitions:
  - to: ready
    at: 2026-12-09T20:56:44Z
    by: agent-S-0909
  - to: in-progress
    at: 2026-12-09T20:56:45Z
    by: agent-S-0909
  - to: done
    at: 2026-12-09T20:57:34Z
    by: agent-S-0909
stream: S-0909
tags: [flai, ci, release]
touches: [flai/.goreleaser.yaml, ".github/workflows/release-flai.yml", ".github/workflows/flai.yml", scripts/flai-snapshot.sh, design/tech/ci.md]
usage:
  source: log
  seconds: 49
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 20
      output: 5090
      cache_read: 2241704
      cache_write: 59241
      cost: 1.0242
---
# T-3843 The release workflow checks the tagged tree in a job without the release key, and GoReleaser runs no before hooks

## Work

First layer: it waits for no task. T-3845 and T-3848 check and describe what it builds, and T-3859 closes I-0418.

Write the proposal in the narrative's `## Decisions` before building it, as the story's goal asks: the release key's job runs no code of the tree's tests or of `go mod tidy`, and a job without the key checks the tagged tree first.

- In `flai/.goreleaser.yaml`, remove the `before:` block, its `go mod tidy` and `go test ./...` hooks. Say in the file's header comment why: the release job holds the release key, and the tree is checked in the workflow's `verify` job.
- In `.github/workflows/release-flai.yml`, add a job `verify` with no `environment:` and no secret: checkout and setup-go at the same pinned SHAs the `goreleaser` job uses, then, in `flai/`, `go mod tidy -diff`, which fails and writes nothing when `go.mod` or `go.sum` is not tidy at the tag, and `go test -count=1 -timeout 30m ./...`. Give the `goreleaser` job `needs: verify`, so nothing is built or signed for a tree that fails.
- In `.github/workflows/flai.yml`, add a `go mod tidy -diff` step to the `lint` job, so an untidy `go.mod` fails before a tag is made.
- In `scripts/flai-snapshot.sh`, drop `before` from `--skip` and the words "no before hooks", since the configuration has none.
- In `design/tech/ci.md`, update the `release-flai.yml` row (its jobs, with `verify` first) and the `flai.yml` row (the tidy check).

## Done when

- `flai/.goreleaser.yaml` has no `before:` key.
- `release-flai.yml`'s `goreleaser` job needs `verify`, and `verify` names no `environment:` and reads no secret.
- `scripts/ci-pins.sh` passes on the repository.
- `scripts/flai-snapshot.sh --local 9.9.9 --dist <a temporary folder>` still builds.
- `flai test` passes on the changed paths.

## Notes
