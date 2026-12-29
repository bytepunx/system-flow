---
id: T-4252
type: task
nature: feature
title: flai serve's story launcher starts and resumes a story's agent on its role's triggers, with auto_restarts from the manifest over the role
status: backlog
parent: S-1003
owner: alex
created: 2026-12-17T21:13:30Z
updated: 2026-12-29T23:03:24Z
transitions: []
stream: S-1003
tags: [cli]
touches: [flai/internal/serve/agents.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/agents_activity.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_test.go, flai/internal/serve/agents_trigger_test.go, flai/internal/manifest/manifest.go, flai/internal/manifest/manifest_test.go, flai/cmd/serve_agent.go, flai/internal/hostapi/hostapi.go]
after: [T-4251]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 8
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 4
          output: 22
          cache_read: 126041
          cache_write: 39731
          cost: 0.0619
---
# T-4252 flai serve's story launcher starts and resumes a story's agent on its role's triggers, with auto_restarts from the manifest over the role

## Work

Read the project's story role, else the baseline, at each look, and gate each start and resume path on its trigger entry: the pull in `look`, a thread answered and a message in `resume`, a reply on any other thread in `startOnReplies`, each send back in `agents_restart.go`, `startReplySentBack` among them, a stopped rebase in `startRebaseStopped`, and a restart with work left in `restartEnded`. Make `withProjectRestarts` take the manifest's `agent.auto_restarts`, else the role's `auto_restarts`, else the host's value. Test that the baseline behaves as today on each path, that a `story.md` without `message` does not resume the agent on a message, and each level of `auto_restarts`. Waits for T-4251, whose baseline file gives today's entries.

## Done when

- The tests pass, and every existing serve test passes, with only the restart-limit test given the role's level.
- Tests cover a start the trigger leaves out, which is logged with its reason and leaves the thread or message awaiting the agent, and a `story.md` that does not parse, which starts nothing and names the file.

## Notes

- planner-S-1003, 2026-12-23: the `withProjectRestarts` test in `agents_test.go` checks the limit's sources, so the role's level likely needs a case there. The Done when says so since 2026-12-29, as TH-1535 proposed and the orchestrator recommended.
- The validating lane's send back (`laneSentBack` in `lane_land.go`) starts no agent itself; the agent starts through `startAcceptSentBack`, so the send back's gate covers it.

Added by planner-S-1003 on 2026-12-29, from the code on main:

- **An answer while the story is in ready.** `look` in `agents_launch.go` has a second resume path (S-0182): a run that ended asking, answered while its story is in ready. Gate it on the thread or the message entry, not on the pull. `answered` gives a thread's or a conversation's ID, which says which.
- **Ungated in `look`:** the usage-limit retry (`afterLimit`) and the operator's queued Retry (`run.Queued`).
- **Gate `resume` before `unblockAsked`.** It closes the story's blocked interval before the start. Gated after it, a story whose agent does not start would no longer show that it waits.
- **A send back with no agent.** `sendBackOnReplies` moves a story back to in-progress whatever the trigger names. `noteReplySentBackOff` logs why no agent started, so give it the trigger's reason too.
- **A restart left out of the trigger** should act as a limit of 0 does today: `stopRestarting` opens its one thread, so the operator learns that the story has no agent.
- **The shipped file must not hide the host's value.** The template ships `story.md` with `auto_restarts: 2`, so every upgraded project has a value in its own file. Taken as the Work's order says, it would beat the host's value everywhere. TH-1535 recommends counting the role's value over the host's only where it differs from the baseline's. S-0997's ADR decides. Test a project with the shipped file and a host value of 5, which must give 5.
- **The thread at the limit** says where the limit came from (`restartLimitSaid`, `limitAdviceSaid`). Give both the role's source.
- **`hostapi.go`** calls `ResolveRestartLimit`, so a new parameter must reach it here for flai to build. T-4269 then passes it the role's value.
