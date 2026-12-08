---
id: T-3747
type: task
nature: improvement
title: Resolve a project's checks and timeout for flai checks run, the review and kluster passes, and flai import
status: backlog
parent: S-0885
owner: alex
created: 2026-12-08T03:16:09Z
updated: 2026-12-08T03:16:09Z
transitions: []
stream: S-0885
tags: [flai]
touches: [flai/internal/serve/checks_config.go, flai/internal/serve/checks_test.go, flai/cmd/serve_agent.go, flai/cmd/checks.go, flai/cmd/import_commit.go, flai/cmd/import_commit_test.go]
after: [T-3746]
---
# T-3747 Resolve a project's checks and timeout for flai checks run, the review and kluster passes, and flai import

## Work

- In `flai/internal/serve/checks_config.go`, make `ResolveChecks` take the project's own checks, the host-wide list as T-3746 keeps it, and the manifest's `checks:`, with the precedence S-0883's ADR names, and resolve the timeout beside them.
- In `flai/cmd/serve_agent.go`, make `checksConfig(repo)` give the checks and timeout of `repo`'s project, so `serve.Options.Checks`, the review pass, and the kluster pass's `checksConfigOf` read the project's own.
- In `flai/cmd/checks.go`, make `runChecksRun` read the checks and timeout of the project in the working directory.
- In `flai/cmd/import_commit.go`, run the imported project's own checks after an import, not a host-wide list, in `flai import --commit` and `flai import test`.
- Replace `TestResolveChecksPrefersTheHostOverTheManifestNeverBoth` in `flai/internal/serve/checks_test.go` with tests of the new precedence, and add one with two projects whose checks and timeouts differ: each runs its own commands within its own timeout. Bring `import_commit_test.go` onto the project's own checks.

Waits for T-3746: it reads the per-project config T-3746 adds.

## Done when

- `flai checks run`, the review pass, the kluster pass, and `flai import` each run the checks and timeout of the project they act for, and the two-project test proves it.
- `flai test` passes on the changed paths.

## Notes
