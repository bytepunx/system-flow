---
id: T-4440
type: task
nature: improvement
title: The close-out's answers and the rebase-and-resolve refusals carry Open the narrative where they name flai stream open
status: done
parent: S-1043
owner: alex
created: 2026-12-23T04:01:06Z
updated: 2026-12-25T00:34:56Z
transitions:
  - to: ready
    at: 2026-12-25T00:16:33Z
    by: agent-S-1043
  - to: in-progress
    at: 2026-12-25T00:16:34Z
    by: agent-S-1043
  - to: done
    at: 2026-12-25T00:34:56Z
    by: agent-S-1043
stream: S-1043
tags: [cli]
touches: [flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go, flai/internal/serve/resolvejob_test.go, flai/internal/closeout/closeout.go, flai/internal/closeout/closeout_test.go, flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/cmd/verify.go, flai/cmd/verify_test.go, flai/cmd/accept_resolve.go]
after: [T-4439]
usage:
  source: log
  seconds: 1102
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 82
      output: 21481
      cache_read: 4565978
      cache_write: 236308
      cost: 2.615
  strategic:
    - kind: orchestrator
      seconds: 6
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 4
          output: 22
          cache_read: 148441
          cache_write: 18806
          cost: 0.0628
---
# T-4440 The close-out's answers and the rebase-and-resolve refusals carry Open the narrative where they name flai stream open

## Work

Criterion 2. It waits for T-4439, whose method the action names.

- `verifyPass.answer` (`flai/internal/serve/verifyjob.go`, about line 428): **Open the narrative** where the answer names `flai stream open`. It refuses both a close-out and a rebase and resolve request whose worktree is missing, after `resolveRefusal`. `closeout.Answer` (`flai/internal/closeout/closeout.go`) gains the actions field that carries it.
- `storyWorktree` (`flai/cmd/verify.go`, about line 515): the same in its JSON refusal. It refuses `flai verify` before flai serve is asked, and the host API's `verify.run` runs `flai verify`, so it is the refusal the dashboard shows.
- `resolveRefusal` (`flai/internal/serve/resolvejob.go`, about line 57) and `rebase` (about line 189) name no `flai stream open` today: `flai check` and `flai stream sync`. Leave them unchanged unless you find a refusal there that does.
- Build the action with S-1031's type in `flai/internal/actions/action.go`.
- Keep the command where the story's agent reads it. S-1031 and S-1034 change these files too: sync first.

## Done when

- Tests in `verifyjob_test.go` and `verify_test.go` find the action.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043. Work revised by planner-S-1043 as TH-1589 agreed: `flai/cmd/verify.go` added, and `resolvejob.go` found to name no `flai stream open`.
