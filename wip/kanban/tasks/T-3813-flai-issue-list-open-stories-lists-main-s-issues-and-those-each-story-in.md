---
id: T-3813
type: task
nature: remediation
title: flai issue list --open-stories lists main's issues and those each story in progress or review recorded on its branch, marked with the story and its state
status: done
parent: S-0900
owner: alex
created: 2026-12-09T00:35:59Z
updated: 2026-12-09T01:51:36Z
transitions:
  - to: ready
    at: 2026-12-09T01:22:20Z
    by: agent-S-0900
  - to: in-progress
    at: 2026-12-09T01:22:22Z
    by: agent-S-0900
  - to: done
    at: 2026-12-09T01:51:36Z
    by: agent-S-0900
stream: S-0900
tags: [flai, issues]
touches: [flai/cmd/issue.go, flai/cmd/issue_test.go, flai/internal/issues/stories.go, flai/internal/issues/stories_test.go, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/settings.md, design/system/flai-cli.md]
usage:
  source: log
  seconds: 1740
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 100
      output: 617
      cache_read: 4706192
      cache_write: 204250
      cost: 1.9284
---
# T-3813 flai issue list --open-stories lists main's issues and those each story in progress or review recorded on its branch, marked with the story and its state

## Work

Add a flag to `flai issue list`, `--open-stories` (or a name the agent finds clearer), that lists main's issues as today and then, for each story in progress or in review whose worktree exists, the open issues that story recorded on its branch and main does not hold. `newIssueListCmd` in `flai/cmd/issue.go` reads each story's worktree with `issues.RepoFor`, and `issues.RecordedBy` in `flai/internal/issues/stories.go` names what the story recorded.

- Each branch issue's JSON row carries `recorded_by`: the story's ID and its state. The text output marks it, for example "recorded by S-0092, in progress, on its branch until accepted".
- An issue main holds is listed once, from main, even when a branch changed it.
- A branch issue whose number main also uses for another issue is listed apart, told apart by `recorded_by`.
- A story whose worktree is missing is left out. `RepoFor` falls back to main when the worktree folder is missing, so the new path must not take that fallback, or main's issues would be listed twice.
- `--open-stories` and `--story` are refused together.

Document the flag in `docs/users/flai.md` § Record recurring friction and in `design/system/flai-cli.md`'s `flai issue` row. Regenerate `docs/users/flai-reference.md` and the flag table of `docs/operators/settings.md` with `make flai-reference`.

It waits on no task: it is the first layer, and the host method (T-3814) and the Issues page (T-3815) read what this flag gives.

## Done when

- A test in `flai/cmd/issue_test.go` reproduces I-0449's instance: an issue committed on a story branch in progress, absent from main, is listed by `flai issue list --open-stories --json` with `recorded_by` naming the story and `in-progress`. A plain `flai issue list` still leaves it out.
- Tests cover an issue on both main and a branch, which is listed once; a story in review; and a story with no worktree, which is left out without listing main's issues twice.
- `TestReferenceIsCurrent` and `TestFlagIndexIsCurrent` pass.
- `flai test` passes on the changed paths.

## Notes
