---
id: T-4741
type: task
nature: improvement
title: flai check passes over an item's unknown field that main or the item's own story branch knows, by an ADR
status: done
parent: S-1099
owner: alex
created: 2026-12-30T13:22:43Z
updated: 2026-12-31T05:12:45Z
transitions:
  - to: ready
    at: 2026-12-31T04:30:59Z
    by: agent-S-1099
  - to: in-progress
    at: 2026-12-31T04:31:00Z
    by: agent-S-1099
  - to: done
    at: 2026-12-31T05:12:44Z
    by: agent-S-1099
stream: S-1099
tags: [cli]
touches: [design/adrs/README.md, flai/internal/check/pending_fields.go, flai/internal/check/pending_fields_test.go, flai/internal/check/story.go, flai/internal/check/scope.go, flai/internal/check/check_test.go, flai/internal/verify/story.go, flai/internal/verify/story_test.go, flai/internal/mergequeue/preflight.go, flai/internal/mergequeue/preflight_test.go, flai/cmd/check.go, flai/cmd/check_test.go, docs/users/flai-reference.md, flai/cmd/check_stats_test.go, flai/internal/check/check.go, flai/internal/check/check_items.go, flai/internal/check/check_roles.go]
usage:
  source: log
  seconds: 2504
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 469
      output: 17935
      cache_read: 3210370
      cache_write: 163016
      cost: 2.3068
    - model: claude-sonnet-5-6
      input: 38
      output: 22621
      cache_read: 1350535
      cache_write: 269987
      cost: 1.0363
  strategic:
    - kind: orchestrator
      seconds: 24
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 4
          output: 21
          cache_read: 129742
          cache_write: 28328
          cost: 0.2003
---
# T-4741 flai check passes over an item's unknown field that main or the item's own story branch knows, by an ADR

## Work

In the first layer: it waits for no task. Read the answer on the plan's thread first: it stands over what follows.

An item's file lives in the main checkout's `wip/`, so every checkout's flai reads it. A field only one branch knows is an `item.unknown-field` error to every other flai. That stops three things: the lane's preflight, which checks main with a flai built from main; CI's check of a published main; and, as a note recorded in an issue, every other story's close-out (I-0566). The story that adds the field then cannot land, since the preflight holds the lane on its own file.

1. **The ADR.** Write it with `flai adr new`. The decision: an unknown field on a work item is advisory, not an error, when a tree of this repository knows it. It is an error otherwise, as today.
   - The trees are the main branch's head and the item's own story branch, `story/S-nnnn`, for a story or one of its tasks. An epic has main's head alone.
   - A tree knows a field when the `item:` line of its fields file names it: `release.FieldsFile` under the path of the manifest's `flai` sub-project. A project with no such file keeps today's error.
   - In a clone without the branch, as in CI, the field is advisory while the story is in a state of the active or waiting kind, since nothing there can tell.
   - On a cancelled story and its tasks, archived or not, the field is advisory whether or not the branch is still there. Its branch may be removed and no tree then knows the field, so an error would hold the lane on an item nobody works.
   - A check scoped to another story leaves the advisory finding out, so a close-out records no issue for it.
   - Record why the alternatives lost: waiting for the release, which is today; making every unknown field advisory, which hides a misspelled key; and a branch's own copy of the item, which ADR-0019 rules out.
2. **The pass.** Add it in `flai/internal/check/pending_fields.go` as a pass over a result that takes the runner, as `GitCompat` and `HostChecks` are, since `Run` runs no command. It reads git only when the result holds an `item.unknown-field`. It keeps the rule's name, turns the finding into an advisory warning, moves the counts with it, and has the message name the tree that knows the field, or the reason it is advisory without one.
3. **Its callers.** Run it before the scoping in `RunScoped`, in `flai verify`'s check step, and in the merge queue's preflight, for the check it makes in process. `TestMonorepoIsClean` runs it too, since CI runs that test on main.
4. **The words.** Bring the help of `flai check` and its advisory summary line in step, and regenerate `docs/users/flai-reference.md`.

Threads, issues, and conversations keep their own unknown-field errors.

## Done when

- A test reproduces I-0561 in a repository with real git: a story's branch adds a field to the fields file, the story's item on main carries it, and main's flai does not know it. The unscoped check has no error, and the preflight does not hold the lane. It fails without the change.
- Tests cover a field main's head knows, for the story, for its task, and for an epic.
- Tests cover what stays an error: a field no tree names, a field only another story's branch names, a project with no fields file, and a story in the backlog with no branch.
- Tests cover git failing and a fields file that does not read: the finding stays an error, and the check does not fail to run.
- A test covers a clone without the branch: advisory for a story in progress or in review.
- A test covers a cancelled story and its task, archived, with no branch: advisory, and the preflight does not hold the lane.
- A test scoped to another story finds nothing, and `--record-issues` records no issue. An error on another story's item is still a note, as today.
- A test shows `flai verify`'s check step passes for the story itself with the field in its file, run by a flai that lacks it.
- A test shows a result with no unknown field runs no git command for the pass.
- The ADR is accepted, with its index row written.
- `flai test` passes on the changed files, and the tests that need real git pass with `flai test --suite integration-changed`.

## Notes
