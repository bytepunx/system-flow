---
id: T-4614
type: task
nature: remediation
title: The go-test, integration, and race tiers and make test run git with none of the host's identity, through one script
status: done
parent: S-1076
owner: alex
created: 2026-12-29T00:48:20Z
updated: 2026-12-29T02:25:30Z
transitions:
  - to: ready
    at: 2026-12-29T01:34:14Z
    by: agent-S-1076
  - to: in-progress
    at: 2026-12-29T01:34:21Z
    by: agent-S-1076
  - to: done
    at: 2026-12-29T02:25:30Z
    by: agent-S-1076
stream: S-1076
tags: [cli, ci]
touches: [scripts/no-git-identity.sh, scripts/no-git-identity-test.sh, scripts/no-git-identity.gitconfig, scripts/integration.sh, scripts/test.sh, scripts/flai-test.sh, scripts/smoke.sh, scripts/README.md, system-flow.yaml, flai/internal/verify/select_test.go]
after: [T-4612]
usage:
  source: log
  seconds: 3069
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 430
      output: 28021
      cache_read: 7357878
      cache_write: 224176
      cost: 3.5205
---
# T-4614 The go-test, integration, and race tiers and make test run git with none of the host's identity, through one script

## Work

Add `scripts/no-git-identity.sh`, which runs the command it is given with no global or system git configuration and no identity from the environment, as `with-env.sh` runs one with the tree's environment:

- Point `GIT_CONFIG_GLOBAL` and `GIT_CONFIG_SYSTEM` away from the host's files.
- Unset `GIT_AUTHOR_NAME`, `GIT_AUTHOR_EMAIL`, `GIT_COMMITTER_NAME`, `GIT_COMMITTER_EMAIL`, and `EMAIL`.
- Make git refuse to work an identity out from the user's account and the host's name, as it does on macOS and on some Linux hosts: `user.useConfigOnly`, as `NoIdentity` in `flai/internal/gittest` sets it. A temporary global file would need cleaning up after an `exec`; a small file under `scripts/` that the script names by its absolute path needs none.
- Leave `GIT_CONFIG_COUNT` and its keys and values alone. The container harness gives git `safe.directory` for the main checkout through them, and the tests' Go builds stop with exit status 128 without it (I-0255).

Run the Go tests through it in each place the host runs them:

- `scripts/integration.sh`, both of its `go test` runs. That covers the `integration` tier, the `race` tier, and `scripts/flai-test.sh`, whose heading comment then says so.
- `scripts/test.sh`, its `go test -short` run, which `make test` runs.
- The `go-test` tier in `system-flow.yaml`, which calls `go test` itself and no script. Keep its flags, `GOMAXPROCS=1` and `-timeout` among them. Add the new script to the `paths` of the `integration` tier, so that a change to it alone runs that tier (I-0199).

Leave as they are the `settings-index` tier, whose tests run no git, `scripts/gateway-smoke.sh`, which is manual and paid, and CI's own `go test` commands, whose Linux runners have no identity already.

Add `scripts/no-git-identity-test.sh` and run it in `scripts/smoke.sh`, as the other scripts' tests are. It makes a scratch `HOME` whose `.gitconfig` names a user, and sets the identity variables. Update `TestRepositoryManifestRunsChangedGoPackagesShortAndIntegrationWhole` in `flai/internal/verify/select_test.go`, which compares the `go-test` tier's whole command. Add the two scripts to `scripts/README.md`, and correct the rows of the scripts changed.

It waits for T-4612: until its tests carry their own identity, these tiers fail on them. It shares no path with T-4613 and can run beside it.

## Done when

- The script's test shows that, with an identity in both the scratch `HOME` and the environment, a commit in a repository that sets none fails under the script. It also shows that one in a repository with its own identity succeeds, that a `GIT_CONFIG_COUNT` setting still reaches git, and that the command's exit status and arguments pass through.
- A Go test, not gated under `-short`, fails when the `go-test` tier, `integration.sh`, or `test.sh` stops running `go test` through the script.
- With the fix of `designGitProject` taken out by hand, `flai test` on `flai/cmd/design_test.go` or `scripts/integration.sh` fails on `TestDesignInitAutocommit` on this host. The narrative says so, and the fix is put back.
- `scripts/integration.sh` passes, and `flai test` passes on the changed paths, ShellCheck among them.

## Notes

Drafted by planner-S-1076. `TestDesignInitAutocommit` runs under `-short`; the two landing tests skip there, so only the integration tier runs them.
