---
id: T-3853
type: task
nature: improvement
title: Parse a manifest's checks and checks_timeout_minutes from bytes read at a commit
status: done
parent: S-0901
owner: alex
created: 2026-12-09T05:06:42Z
updated: 2026-12-09T10:17:22Z
transitions:
  - to: ready
    at: 2026-12-09T10:06:58Z
    by: system-flow
  - to: in-progress
    at: 2026-12-09T10:06:59Z
    by: system-flow
  - to: done
    at: 2026-12-09T10:17:22Z
    by: agent-S-0901
stream: S-0901
tags: [flai, manifest, checks]
touches: [flai/internal/manifest/manifest_checks.go, flai/internal/manifest/manifest_checks_test.go, flai/internal/manifest/manifest.go, design/adrs/0353-a-story-s-checks-run-takes-its-commands-and-timeout-from-the-host-s-override.md]
usage:
  source: log
  seconds: 623
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 19
      output: 101
      cache_read: 832040
      cache_write: 62525
      cost: 0.3521
---
# T-3853 Parse a manifest's checks and checks_timeout_minutes from bytes read at a commit

## Work

Add `manifest.ReadChecks`, a sibling of `manifest.ReadKluster` (`flai/internal/manifest/manifest_kluster.go`), in the new file `flai/internal/manifest/manifest_checks.go`. It takes the bytes of a `system-flow.yaml`, such as `git show <commit>:system-flow.yaml` prints, and returns its `checks` list and its `checks_timeout_minutes`. It unmarshals only those two keys and `name`, so a branch manifest that another key of a newer or older flai would fault still answers its checks.

It applies the checks that `manifest.Load` applies to the two keys (`flai/internal/manifest/manifest.go`, the negative-timeout refusal near line 496), sharing that code rather than copying it. An absent key reads as unset, not as an error: a manifest with no `checks:` answers none, and one with no `checks_timeout_minutes` answers no timeout.

This task waits for no other: it is the parser the serve task reads with.

## Done when

- `manifest.ReadChecks` exists and `manifest.Load` and it refuse a negative `checks_timeout_minutes` through one shared check.
- `flai/internal/manifest/manifest_checks_test.go` covers a manifest with both keys, with neither, with a negative timeout, and one that is not YAML.
- `flai test` on the changed paths passes.

## Notes
