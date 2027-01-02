---
id: T-4252
type: task
nature: feature
title: flai serve's story launcher starts and resumes a story's agent on its role's triggers, with auto_restarts from the manifest over the role
status: backlog
parent: S-1003
owner: alex
created: 2026-12-17T21:13:30Z
updated: 2027-01-02T09:10:19Z
transitions: []
stream: S-1003
tags: [cli]
touches: [flai/internal/serve/agents.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/agents_activity.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_test.go, flai/internal/serve/agents_trigger_test.go, flai/internal/manifest/manifest.go, flai/internal/manifest/manifest_test.go, flai/cmd/serve_agent.go, flai/internal/hostapi/hostapi.go, docs/users/flai-reference.md, flai/internal/serve/sendback_record.go, flai/internal/serve/sendback_record_test.go]
after: [T-4251]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 23
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 4
          output: 22
          cache_read: 126041
          cache_write: 39731
          cost: 0.0619
        - model: claude-opus-5-6
          input: 5
          output: 24
          cache_read: 169608
          cache_write: 28691
          cost: 0.254
---
# T-4252 flai serve's story launcher starts and resumes a story's agent on its role's triggers, with auto_restarts from the manifest over the role

## Work

Read the project's story role, else the baseline, at each look, from the one copy S-0997's ADR names, and gate each start and resume path on its trigger entry:

- the pull in `look`;
- a thread answered and a message in `resume`, and in `look`'s second resume path (S-0182), for a run that ended asking and was answered while its story is in ready: it goes by the thread or the message entry, not the pull;
- a reply on any other thread in `startOnReplies`;
- each send back in `agents_restart.go`, `startReplySentBack` among them. `sendBackOnReplies` moves the story back whatever the trigger names, so `noteReplySentBackOff` logs the trigger as the reason no agent started;
- a stopped rebase in `startRebaseStopped`;
- a restart with work left in `restartEnded`. Left out of the trigger, it acts as a limit of 0 does today: `stopRestarting` opens its one thread.

The usage-limit retry (`afterLimit`) and the operator's queued Retry (`run.Queued`) stay ungated.

Take the restart limit in the order below, as S-0997's ADR settles it:

1. the manifest's `agent.auto_restarts`;
2. the project's `story.md`, where its `auto_restarts` differs from the baseline's;
3. the host's `agent.auto_restarts`;
4. the baseline's 2.

`ResolveRestartLimit` and `withProjectRestarts` take the role's value and name it as a source, and so do the words of the thread at the limit (`restartLimitSaid`, `limitAdviceSaid`). `flai/internal/hostapi/hostapi.go` calls `ResolveRestartLimit`, so the new parameter reaches it here for flai to build; T-4269 then passes it the role's value.

Test that the baseline behaves as today on each path, that a `story.md` without `message` does not resume the agent on a message, and each level of `auto_restarts`, with a project that holds the shipped file and a host value of 5, which gives 5. Waits for T-4251, whose baseline file gives today's entries.

## Done when

- The tests pass, and every existing serve test passes, with only the restart-limit test given the role's level.
- Tests cover a start the trigger leaves out, which is logged with its reason and leaves the thread or message awaiting the agent, and a `story.md` that does not parse, which starts nothing and names the file.

## Notes

- planner-S-1003, 2026-12-31: the Work took the order and the paths above from these Notes, as confirmed on TH-1535. S-0997's ADR has the last word on the order, on the copy of `story.md`, and on which entry covers a reply on another thread, a send back on a reply, and a stopped rebase.
- The validating lane's send back (`laneSentBack` in `lane_land.go`) starts no agent itself; the agent starts through `startAcceptSentBack`, so the send back's gate covers it.

Added by planner-S-1003 on 2026-12-31, from the code on main at `342f203e4`:

- **One wait must not hide another.** `answered` gives the first thing that answers a run, the thread before any conversation. With the thread entry left out, a run whose question is answered would be refused on the thread, and a message to its story would never start it. Judge each answer against the trigger and go on to the next. `replyStarts` skips a run that `answered` answers, since `resume` starts it: skip it only where `resume` still would.
- **The awaiting block is closed before any start** (ADR-0410 §3). `markAwaitingAll` closes it once no thread awaits the operator, whatever the trigger names. So a story whose agent is not started no longer shows as blocked, and the log is what says why. This replaces the earlier note on `unblockAsked`, which is gone.
- **The thread when restarts are left out of the trigger.** `limitActions` offers **Allow n restarts**, which sets the manifest's value. That would restart nothing here. Offer **Restart the agent** alone, and say that the project's `story.md` leaves restarts out.
- **A `story.md` that does not parse** is not a trigger without restarts: spend no restart and open no thread at the limit for it.
- **One rule for "differs from the baseline's".** Write it once, where `hostapi.go` can call it too, so that T-4269 cannot drift from it.
- **The help of `flai serve agent set` and the words of `flai serve agent show`** in `serve_agent.go` call the host's limit the fallback for a project whose manifest sets none. Name the role there. `docs/users/flai-reference.md` is generated from that help, so generate it again.
- Planner (planner-E-0040, 2027-01-02), from the code on main at `f26ff7b8f`:
  - **A start path in a file of its own.** `startRecordSentBack` in `flai/internal/serve/sendback_record.go` starts the agent of a story sent back with no thread (ADR-0432). Gate it on the send back's entry. Left out of the trigger, no thread says why the story waits, so the log must. The file and its test are now among the touches.
  - **The delegate's decision** on a thread, and the resolve that says an act is done (ADR-0436), go through `resume`, `startOnReplies`, and `startReplySentBack`. Each follows the entry of the path it takes.
  - **A dated block** (ADR-0418) is closed in `dated_block.go` whatever the trigger names. The story then starts through the pull in `look`, whose entry covers it.
