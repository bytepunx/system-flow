---
id: T-3865
type: task
nature: improvement
title: Resolve a story's checks and timeout from its branch's manifest at the commit the run checks, from every entry point
status: done
parent: S-0901
owner: alex
created: 2026-12-09T05:07:04Z
updated: 2026-12-09T15:32:45Z
transitions:
  - to: ready
    at: 2026-12-09T10:06:58Z
    by: system-flow
  - to: in-progress
    at: 2026-12-09T10:17:38Z
    by: agent-S-0901
  - to: done
    at: 2026-12-09T15:32:45Z
    by: agent-S-0901
stream: S-0901
tags: [flai, serve, checks, kluster]
touches: [flai/internal/serve/checks_config.go, flai/internal/serve/checks.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_requests.go, flai/internal/serve/checks_test.go, flai/cmd/serve_agent.go, flai/cmd/checks.go, flai/cmd/checks_test.go, flai/cmd/serve_actions_test.go]
after: [T-3853]
usage:
  source: log
  seconds: 1622
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 106
      output: 4366
      cache_read: 6965924
      cache_write: 226528
      cost: 3.2904
---
# T-3865 Resolve a story's checks and timeout from its branch's manifest at the commit the run checks, from every entry point

## Work

Today every story's checks run resolves its commands and timeout from main's manifest: `a.checksConfig` (`flai/cmd/serve_agent.go`, near line 438) passes `repo.Manifest` from the main checkout to `serve.ResolveProjectChecks` (`flai/internal/serve/checks_config.go`, near line 81), and `checksConfigOf` (`flai/internal/serve/kluster.go`, near line 1382) calls it through `Options.Checks`, wired at `flai/cmd/serve.go` near line 188. The CLI's `flai checks run` without `--job` calls `a.checksConfig` too (`flai/cmd/checks.go`, near line 140).

Make the resolution take the story and the commit the run checks:

- Read `system-flow.yaml` at that commit with `git show <commit>:system-flow.yaml` in the story's worktree, as `Cluster.AtCommit` reads it for a deploy (`flai/internal/kluster/deploy.go`, near line 639), and parse it with `manifest.ReadChecks` (T-3853, which this task waits for).
- Resolve as ADR-0341 does, with the branch's keys in place of main's: the host override's commands when it names any, else the branch's `checks:`, else none; the override's timeout, else the branch's `checks_timeout_minutes`, else 15. The held host-wide refusal (`config.HostWideRefusal`) still comes first.
- A manifest that git cannot show or that does not parse refuses the run before it starts, naming the commit and the fault. It never falls back to main's.
- Every caller of `checksConfigOf` reads the same answer: the checks job and the run after a deploy (`flai/internal/serve/kluster.go`, near lines 1184 and 1344), the request refusals (`flai/internal/serve/kluster_requests.go`, near line 173), and the skip reasons (`flai/internal/serve/kluster.go`, near lines 529 and 654). Where a caller has no commit yet, such as a refusal decided before a run, it reads the story worktree's head.
- `flai serve checks show`, the dashboard's settings view (`flai/cmd/serve_view.go`), and `flai import` keep main's manifest: they describe the project, not a story.
- The run's log names where its commands and timeout came from: the host override, or the manifest at the commit, by its short hash.

## Done when

- A test in `flai/internal/serve/checks_test.go` commits a `checks:` list and `checks_timeout_minutes` on a story branch that main does not have, and a checks run of that story runs the branch's commands within the branch's timeout; it fails before this change. Resolution is exercised through the real hook, not an injected `ChecksConfig`.
- Tests cover: a host override that still wins over the branch; a branch with no `checks:` refused as "no checks are named" even when main names some; a branch that adds `checks:` to a project whose main names none, not refused; and a manifest at the commit that does not parse, refused naming the commit.
- `flai/cmd/checks_test.go` shows `flai checks run S-nnnn` running the branch's list, and `flai/cmd/serve_actions_test.go`'s `TestChecksConfigResolvesOwnOverManifestAndRefusesHostWide` holds the new signature.
- `flai test` on the changed paths passes.

## Notes
