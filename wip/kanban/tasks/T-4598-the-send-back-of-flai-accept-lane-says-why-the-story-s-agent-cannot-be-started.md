---
id: T-4598
type: task
nature: remediation
title: The send-back of flai accept --lane says why the story's agent cannot be started, with its action
status: backlog
parent: S-1073
owner: alex
created: 2026-12-28T23:49:08Z
updated: 2026-12-28T23:49:08Z
transitions: []
stream: S-1073
tags: [cli]
touches: [flai/cmd/accept_stop.go, flai/cmd/accept.go, flai/cmd/accept_conflict_test.go]
after: [T-4596, T-4597]
---
# T-4598 The send-back of flai accept --lane says why the story's agent cannot be started, with its action

## Work

When `flai accept --lane`'s own rebase stops on conflicts and neither the merger nor the story's agent can take them, `returnLaneStop` in `flai/cmd/accept_stop.go` writes why the agent cannot be started only in a log line. The send-back's thread carries **Rebase and resolve** alone.

- `returnLaneStop` hands the error of `storyAgentCanRun` to `sendBackStop`, and that to `openSentBack` in `flai/cmd/accept.go`.
- `openSentBack` adds the sentence and the actions that T-4597's exported function gives, the actions before **Rebase and resolve**. With no error it adds nothing.
- `sendBackUnsettled`, which never asks whether the agent can be started, hands none. An acceptance outside the lane, a rebase found in progress, and a stop the merger has keep their words and actions.
- `sentBack`'s fields and `--json`'s `refused` stay as they are. Only flai serve's landing runs `--lane`, so the operator reads the thread, not that answer.

It waits for T-4596, which changes what `storyAgentCanRun` answers and `accept_stop.go`, and for T-4597, whose function it calls.

## Done when

- `TestALaneLandingSendsBackAConflictNeitherCanTake` finds the reason on the thread, **Turn on agent**, and then **Rebase and resolve**.
- For a stopped agent the thread carries **Restart the agent** for the story. For no flai serve running it gives the words and no action but **Rebase and resolve**.
- The send-back when the agent's own thread cannot be opened, and one of an acceptance without `--lane`, have the words and actions they have today.
- `flai test` passes on the changed paths.

## Notes

Drafted by planner-S-1073.
