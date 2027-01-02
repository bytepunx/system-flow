---
id: T-4979
type: task
nature: remediation
title: A turn of the assistant that could not be started records the step kept to a shell on its run and on flai's message in the conversation
status: backlog
parent: S-1149
owner: alex
created: 2027-01-02T10:38:51Z
updated: 2027-01-02T10:38:51Z
transitions: []
stream: S-1149
tags: [cli, go, tests]
touches: [flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, flai/internal/assistant/assistant.go, flai/internal/assistant/store.go, flai/internal/assistant/assistant_test.go, flai/internal/assistant/store_test.go, design/system/strategic-agents.md]
after: [T-4978]
---
# T-4979 A turn of the assistant that could not be started records the step kept to a shell on its run and on flai's message in the conversation

## Work

It waits for T-4978, whose `AgentRun.Shell` and JSON names of `actions.ShellStep` it uses.

`assistantStarter.Run` in `flai/internal/serve/assistant.go` turns every error that keeps a turn from starting into text, in its `fail` closure. It does not call `keepFailure`, so T-4978 does not cover it. An unset key is found there, in `startOf`, and not in `Check`, so the message is already in the conversation when the turn fails.

- In `fail`, record the error's step on the run as T-4978 does, and return it in the turn's result.
- Add `Shell *actions.ShellStep` to `TurnResult` and to `Message` in `flai/internal/assistant`, JSON `shell,omitempty` on the message. `reply` sets it on the message by flai that says the turn failed, and on no other.
- The message's text stays as it is. `assistant.get` and `flai assistant show --json` pass messages whole, so they need no change.

Say it in `design/system/strategic-agents.md` under "How a turn runs": in the `failed` row of the outcome table, flai's message carries the step when the start's error does.

## Done when

- A test sends a message while the harness's key variable is unset. It fails on the code before the fix. The conversation's last message is by flai, names the variable and the Harnesses page as before, and has `shell` with the guide's reason and section. The run recorded for the turn has the same.
- Tests cover the other ends: a turn that could not start for another reason, one that failed after it started, and one that answered each leave no `shell` on the message or the run.
- A test reads a conversation stored before this field, and one stored with it, and both load.
- After the key is set, the next message in that conversation is answered, and the new run has no `shell`.
- No key's value is in the conversation, the run, or the log.
- `flai test` passes on the changed paths, and `flai test --suite integration-changed` on the changed Go files.

## Notes
