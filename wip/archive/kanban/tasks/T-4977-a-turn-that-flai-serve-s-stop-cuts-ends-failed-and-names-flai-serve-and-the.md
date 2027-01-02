---
id: T-4977
type: task
nature: remediation
title: A turn that flai serve's stop cuts ends failed and names flai serve and the upgrade, never the operator, and I-0536 is closed
status: done
parent: S-1148
owner: alex
created: 2027-01-02T10:26:45Z
updated: 2027-01-02T11:52:26Z
transitions:
  - to: ready
    at: 2027-01-02T11:49:11Z
    by: agent-S-1148
  - to: in-progress
    at: 2027-01-02T11:49:11Z
    by: agent-S-1148
  - to: done
    at: 2027-01-02T11:52:25Z
    by: agent-S-1148
stream: S-1148
tags: [cli, go, tests, issues]
touches: [flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, flai/internal/serve/assistanthost.go, flai/internal/serve/assistanthost_test.go, flai/internal/serve/serve.go, design/issues/I-0536-flai-serve-s-auto-upgrade-restart-kills-an-assistant-turn-in-progress-and.md, design/issues/summary.md, design/adrs/0441-the-auto-upgrade-waits-for-the-assistant-s-turns-from-the-dashboard-as-it-waits.md]
after: [T-4975]
usage:
  source: log
  seconds: 194
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 276
      output: 11046
      cache_read: 1652361
      cache_write: 96321
      cost: 1.3231
---
# T-4977 A turn that flai serve's stop cuts ends failed and names flai serve and the upgrade, never the operator, and I-0536 is closed

## Work

- Give the context a dashboard's turn runs under a cause when it ends, as `klusterPass.start` does with `kluster.ErrServeStopped` (`context.WithCancelCause`). Tell flai serve's own stop from a project it stops serving, which `running.halt` and `running.drain` in `flai/internal/serve/serve.go` end alone.
- `waitTurn` and `turnEnded` in `flai/internal/serve/assistant.go` read the cause. A turn cut with one of these ends `OutcomeFailed`, with no `Stopped`, and with the why T-4974 words. It names the release when the upgrade had been asked for, which T-4975 keeps. It feeds no budget state. A context that ended without such a cause, as Ctrl-C ends `flai assistant send`'s, is the operator's stop, as today.
- `AgentRun.stopped()` and its words stay as they are for the operator's stop of every other agent. Bring the comments on `turnEnded` and at the head of `assistanthost.go` in line.

The release must be readable before the host answers: the host restarts flai serve as it installs, so the stop can come first.

Then close the issue with `flai issue close I-0536 --reason "<what fixed it>"`, naming the ADR and the tests that hold the fix.

It waits for T-4975, whose record of the release asked for it reads, and with which it shares `assistanthost.go` and `serve.go`.

## Done when

- A test cuts a turn of the assistant host by ending flai serve's context after the upgrade was asked for. It fails on the code before the fix. The conversation then names flai serve and the release, and the words `stopped by the operator` are in neither the conversation, the run's record, nor the agent event.
- Tests cover the other ends: flai serve stopped with no upgrade asked for; a project no longer served while flai serve runs on; and a turn whose context ended with no cause, which still reads `stopped by the operator at <time>`.
- A test shows that a cut turn feeds no budget state, and that the next message in its conversation starts a turn.
- I-0536 reads `status: closed` with the reason, and `design/issues/summary.md` no longer lists it.
- `flai test` passes on the changed paths, and `flai test --suite integration-changed` on the changed Go files.

## Notes
