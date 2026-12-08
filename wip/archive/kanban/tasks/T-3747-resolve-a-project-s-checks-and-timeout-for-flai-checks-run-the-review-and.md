---
id: T-3747
type: task
nature: improvement
title: Resolve a project's checks and timeout for flai checks run, the review and kluster passes, and flai import
status: done
parent: S-0885
owner: alex
created: 2026-12-08T03:16:09Z
updated: 2026-12-08T06:35:01Z
transitions:
  - to: ready
    at: 2026-12-08T06:01:40Z
    by: agent-S-0885
  - to: in-progress
    at: 2026-12-08T06:01:42Z
    by: agent-S-0885
  - to: done
    at: 2026-12-08T06:35:00Z
    by: agent-S-0885
stream: S-0885
tags: [flai]
touches: [flai/internal/serve/checks_config.go, flai/internal/serve/checks_test.go, flai/cmd/serve_agent.go, flai/cmd/checks_test.go, flai/cmd/import_commit.go, flai/cmd/import_commit_test.go, flai/internal/serve/checks.go]
after: [T-3746]
usage:
  source: log
  seconds: 1998
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 74
      output: 23950
      cache_read: 4717534
      cache_write: 203947
      cost: 2.5896
---
# T-3747 Resolve a project's checks and timeout for flai checks run, the review and kluster passes, and flai import

## Work

T-3746 added `config.ChecksConfig.Projects`, `manifest.Manifest.ChecksTimeoutMinutes`, and the one-project resolver in `flai/internal/serve/checks_config.go`, which answers a project's commands and timeout with their source. This task moves every caller onto it.

- `flai/cmd/serve_agent.go`: `checksConfig(repo)` gives the commands and timeout the resolver answers for `repo`'s main checkout, so `serve.Options.Checks`, the review pass, and the kluster pass's `checksConfigOf` read the project's own.
- `flai/cmd/checks.go`: `runChecksRun` reads the checks and timeout of the project it acts for through the same resolver.
- `flai/cmd/import_commit.go`: `flai import --commit` and `flai import test` run the imported project's own checks and timeout, resolved for its root, before what the repository itself has.
- `flai/internal/serve/checks_config.go`: remove `ResolveChecks` once nothing calls it, and replace `TestResolveChecksPrefersTheHostOverTheManifestNeverBoth` in `checks_test.go` with what the resolver's tests do not cover yet.
- Criterion 1's test: two projects on one host, each with its own override (or manifest) commands and timeout, each run their own commands within their own timeout through `flai checks run`, and through `checksConfig`, which the review pass and the kluster pass read (in `flai/cmd/checks_test.go` or beside the existing tests of `runChecksRun`). Bring `import_commit_test.go` onto the project's own checks.

Waits for T-3746: it reads the config, the manifest key, and the resolver T-3746 adds.

## Done when

- `flai checks run`, the review pass, the kluster pass, and `flai import` each run the checks and timeout of the project they act for, and the two-project test proves it.
- `flai test` passes on the changed paths.

## Notes
