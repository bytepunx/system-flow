---
id: T-4256
type: task
nature: feature
title: flai task done and task_done run the steps the story's role names, in its order
status: backlog
parent: S-1004
owner: alex
created: 2026-12-17T21:13:46Z
updated: 2027-01-01T00:23:37Z
transitions: []
stream: S-1004
tags: [cli]
touches: [flai/internal/taskdone/taskdone.go, flai/internal/taskdone/taskdone_test.go, flai/cmd/task_done.go, flai/cmd/task_done_test.go, flai/internal/mcpserver/task.go, flai/internal/mcpserver/task_test.go, flai/internal/buildinfo/task-done-rules.txt, docs/users/flai-reference.md]
after: [T-4255]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 3
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 2
          output: 12
          cache_read: 70477
          cache_write: 16132
          cost: 0.0316
---
# T-4256 flai task done and task_done run the steps the story's role names, in its order

## Work

Make `taskdone.Run` read the loop from the project's story role, else the baseline, and run its steps in its order, stopping at the first that fails as today. Name a step left out in the answer, in `flai/cmd/task_done.go`'s printers and in the MCP tool's text in `flai/internal/mcpserver/task.go`. Test that the baseline gives today's result step for step, and that a `story.md` without `check` skips it and says so. Waits for T-4255, whose baseline loop it runs.

## Done when

- The tests pass, and every existing `taskdone` and `task_done` test passes unchanged.
- Tests cover a step that fails, which stops the loop at its place in the role's order, and a `story.md` that does not parse, which closes nothing and names the file.

## Notes

- Planner-S-1004: `Run` holds the steps as a slice literal over the step constants. `taskDoneInstructions` in `task.go` says "all seven in that order" and reaches the MCP instructions through `server.go` and `folder.go`. `docs/users/flai-reference.md` is generated from `task_done.go`'s Short and Long: run `make flai-reference` after changing them, or `TestReferenceIsCurrent` fails.
- Planner-S-1004, 2026-12-29, from the code:
  - **Raise the task-done rules number.** `flai/internal/buildinfo/task-done-rules.txt` holds 2. ADR-0180 §1 raises it by one in the change that alters what task done does. Otherwise an older flai closes tasks by today's loop in a project that changed its own. No test holds the number itself.
  - **Fit the answer after the last step.** `inbox()` calls `r.res.Fit()`, which keeps the answer under 40,000 bytes (ADR-0179) only while inbox runs last. With inbox moved earlier, a later step's result adds to an answer already fitted. Call `Fit` once the loop ends, stopped or not, and test it with inbox before `check` and a long inbox.
  - **Keep the baseline's JSON as it is.** Give the list of steps left out `omitempty`, so that the baseline's answer has no new key. `ExitCode` and `Stopped` go by the step's name, so a new order changes neither.
  - **Read the main branch's story role, not the worktree's.** `Options.Repo` may be opened from the story's worktree, where the agent can edit `story.md`. Use S-0998's loader and the copy S-0997's ADR names. The main branch's, read with git, is confirmed on TH-1534 and TH-1536 as what that ADR recommends.
  - **Test the MCP tool too.** Criterion 3 names it, so `task_test.go` takes a case with a `story.md` that leaves out `check`.
- Planner-S-1004, 2027-01-01:
  - **Where to read it.** `storygit.MainBranch` gives the branch. If S-0998 left no function that reads the file with git, write the read in `taskdone.go`, since T-4257 changes `story.go` at the same time.
  - **Tell a missing file from a git error.** A main branch with no `story.md` runs the baseline's loop. When git itself fails, close nothing and give what git said, since the project may have changed its loop.
  - **Commit `story.md` on main in the tests.** One only written to the main checkout or the worktree is not read. Test that too: a loop changed in the story's worktree alone changes nothing.
  - **Use T-4254's step names** from `flai/internal/roles` for the step constants, so that each step is named in one place.
  - **Run the tests that need real git yourself.** The tests of a close skip under `-short`, and since ADR-0411 no close-out runs them: they would first fail in the validating lane. Run `flai test --suite integration-changed` with the changed paths before the task is closed.
