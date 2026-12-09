---
id: I-0418
title: The release build's goreleaser hooks run go mod tidy and the whole test suite with the cosign key and its password in the environment
class: impression
status: closed
count: 1
cost: 5m
first_reported: 2026-11-27T22:47:08Z
last_reported: 2026-11-27T22:47:08Z
updated: 2026-12-09T20:59:14Z
usage:
  strategic:
    - kind: analyzer
      seconds: 85
      estimated: true
      models:
        - model: claude-fable-5-1
          input: 55
          output: 5532
          cache_read: 391176
          cache_write: 29513
          cost: 0.9652
        - model: claude-opus-5-5
          input: 29
          output: 4664
          cache_read: 1264948
          cache_write: 28114
          cost: 0.487
---

# I-0418 The release build's goreleaser hooks run go mod tidy and the whole test suite with the cosign key and its password in the environment

## Description
The release build's goreleaser hooks run go mod tidy and the whole test suite with the cosign key and its password in the environment

## Instances

### 2026-11-27T22:47:08Z
Report: design/analysis/2026-11-27-all.md.
Read in the workflow and the goreleaser file today; no occurrence observed. A compromised dependency or test could read the signing key during a tag build, and tidy at release time means the signed binary is not necessarily built from the tagged tree.

## Impact
flai/.goreleaser.yaml:16-19 before.hooks: go mod tidy, go test ./...; .github/workflows/release-flai.yml:81-91 runs goreleaser/goreleaser-action with COSIGN_PRIVATE_KEY and COSIGN_PASSWORD in the step's env, so the hooks, every dependency's init, and every test run with the release key readable, on a tagged tree whose tests the close-out and the merge queue's batch already ran; go mod tidy may rewrite go.mod and go.sum after the tag. ADR-0070 confines the key to the release environment; the hooks run inside it. Every uses: is pinned by SHA and every workflow has permissions: contents: read. No instance observed.

## Remediation

Found by the analysis in [2026-11-27-all.md](../analysis/2026-11-27-all.md).

Story S-0909 remediates this issue, created from it at 2026-12-09T00:06:18Z.
Closed 2026-12-09T20:59:14Z: S-0909: flai/.goreleaser.yaml has no before hooks, so the release job, which holds the cosign key, runs no go mod tidy and no test; release-flai.yml's verify job, with no environment and no secret, runs go mod tidy -diff and the Go tests on the tagged tree before the goreleaser job, which needs it; and scripts/ci-pins.sh fails a GoReleaser before hook or an environment job that runs the tree's tests or tooling, which scripts/ci-pins-release-key-test.sh checks against I-0418's shape.
