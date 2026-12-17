---
id: T-4143
type: task
nature: feature
title: File, bump, and list issues in the host's system-flow project with flai issue --upstream
status: done
parent: S-0978
owner: alex
created: 2026-12-16T16:15:48Z
updated: 2026-12-16T21:43:05Z
transitions:
  - to: ready
    at: 2026-12-16T21:31:25Z
    by: system-flow
  - to: in-progress
    at: 2026-12-16T21:31:25Z
    by: system-flow
  - to: done
    at: 2026-12-16T21:43:05Z
    by: agent-S-0978
stream: S-0978
tags: [cli]
touches: [flai/internal/serve/upstream.go, flai/internal/serve/upstream_test.go, flai/cmd/issue.go, flai/cmd/issue_test.go, flai/internal/issues/issues.go, flai/internal/issues/record.go, flai/internal/issues/record_test.go, docs/users/flai-reference.md, docs/operators/settings.md, flai/cmd/project.go, flai/internal/issues/stories.go]
usage:
  source: log
  seconds: 700
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2090
      output: 7969
      cache_read: 1266182
      cache_write: 77926
      cost: 1.0439
---
# T-4143 File, bump, and list issues in the host's system-flow project with flai issue --upstream

## Work

Give `flai issue new`, `flai issue bump`, and `flai issue list` a flag, `--upstream`, that runs them in the system-flow project on this host instead of the checkout they run in. Today each takes its project from the working directory (`flai/cmd/project.go`), and nothing in flai can say which served project is system-flow.

- Find the project in `flai/internal/serve/upstream.go`: among the projects `flai serve` serves (`serve.Dir.Projects()`, `projects.json`), the one whose manifest's `repo` names `github.com/bytepunx/system-flow`, in its https, ssh, or `.git`-suffixed forms. When none does, the command fails with an error of its own kind that says no system-flow project is served on this host, writes nothing, and never falls back to the checkout it runs in (criterion 5).
- `--upstream` writes in that project's main checkout and leaves the issue file and `summary.md` uncommitted, as `issue_new` does today. The next acceptance or story start in system-flow commits them ([ADR-0248](../../../design/adrs/0248-every-acceptance-commits-the-main-checkout-s-uncommitted-files-under-wip-design.md), [ADR-0352](../../../design/adrs/0352-flai-story-start-and-flai-stream-open-commit-the-main-checkout-s-uncommitted.md)). `--upstream` with `--autocommit` is refused.
- `flai issue new --upstream` records which project it came from, the calling checkout's manifest `name`, in the issue and in each occurrence a bump adds, so the assistant cannot leave it out (criterion 3).
- `flai issue new --upstream` bumps the open issue of the same title instead of opening a second, through `issues.FindOpenByTitle` (`flai/internal/issues/record.go`), and says which it did (criterion 2). `flai issue list --upstream` lets the caller find an open issue for the same gap under another title, and `flai issue bump --upstream I-nnnn` bumps it.
- Run in system-flow itself, `--upstream` finds that same project and behaves as without it.
- Regenerate `docs/users/flai-reference.md` with `make flai-reference`.

Waits for nothing: it is the first layer.

## Done when

- [ ] `flai issue new --upstream`, `bump --upstream`, and `list --upstream` act on the served project whose `repo` is `bytepunx/system-flow`, run from another project's checkout, and a test shows each against a registry of two projects.
- [ ] A new issue with the title of an open one bumps it, and the answer names the issue bumped.
- [ ] The issue file names the project it came from, and a test shows it.
- [ ] With no such project served, each exits non-zero with its own message, and no file changes in either checkout.
- [ ] `--upstream` with `--autocommit` is refused, and nothing is committed in system-flow.
- [ ] `flai test` passes on the changed paths, and `docs/users/flai-reference.md` is current.

## Notes

The way the project is found, by its manifest's `repo`, and leaving the issue uncommitted are the plan's assumptions, put to the operator on the plan thread. A different answer changes this task alone.
