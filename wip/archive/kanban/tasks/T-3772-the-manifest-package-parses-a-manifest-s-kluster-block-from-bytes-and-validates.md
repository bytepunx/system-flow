---
id: T-3772
type: task
nature: remediation
title: "The manifest package parses a manifest's kluster: block from bytes and validates its builds"
status: done
parent: S-0890
owner: alex
created: 2026-12-08T08:58:34Z
updated: 2026-12-08T09:12:11Z
transitions:
  - to: ready
    at: 2026-12-08T09:03:05Z
    by: agent-S-0890
  - to: in-progress
    at: 2026-12-08T09:03:05Z
    by: agent-S-0890
  - to: done
    at: 2026-12-08T09:12:11Z
    by: agent-S-0890
stream: S-0890
tags: [flai, manifest, go]
touches: [flai/internal/manifest/manifest_kluster.go, flai/internal/manifest/manifest_test.go]
usage:
  source: log
  seconds: 546
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 53
      output: 904
      cache_read: 265665
      cache_write: 7554
      cost: 0.1202
---
# T-3772 The manifest package parses a manifest's kluster: block from bytes and validates its builds

## Work

A story's deploy reads the manifest at its branch's head as bytes, from `git show`. `manifest.Load` in `flai/internal/manifest/manifest.go` reads only a path. There is no parser of a manifest held in memory.

Add an exported function that takes the manifest's bytes and returns its `kluster:` block, or nil when it has none, with what is wrong with the block's builds. Reuse `Kluster.UnmarshalYAML` and `componentErrors` in `flai/internal/manifest/manifest_kluster.go`. Do not validate the rest of the manifest: the deploy takes only the builds from it. Name it as the package names its readers, such as `ReadKlusterBlock`.

This task waits for T-3770: the operator's answer decides which keys a story's deploy takes from the branch.

Test it in `flai/internal/manifest/manifest_test.go`: a block with `components`, a block with `build`, a manifest with no block, a block with both set, a component with no build, and YAML that does not parse.

## Done when

- The function returns the block's `build` and `components` as `Load` would read them.
- It returns each `componentErrors` sentence for an invalid block, and an error for YAML that does not parse.
- The tests above pass with `flai test flai/internal/manifest`.

## Notes
