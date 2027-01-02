---
id: T-5012
type: task
nature: improvement
title: A strategic agent's failed start and an assistant's turn that could not start record the actions their error carries, and agent.status and assistant.get serve them
status: backlog
parent: S-1157
owner: alex
created: 2027-01-02T11:15:52Z
updated: 2027-01-02T11:15:52Z
transitions: []
stream: S-1157
tags: [cli, go, tests]
touches: [flai/internal/serve/agents.go, flai/internal/serve/agents_start.go, flai/internal/serve/start_test.go, flai/cmd/serve_actions.go, flai/cmd/serve_actions_test.go, flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, flai/internal/assistant/assistant.go, flai/internal/assistant/store.go, flai/internal/assistant/assistant_test.go, flai/internal/hostapi/assistant.go, flai/internal/hostapi/assistant_test.go, design/system/flai-cli.md, design/system/strategic-agents.md]
after: [T-5011]
---
# T-5012 A strategic agent's failed start and an assistant's turn that could not start record the actions their error carries, and agent.status and assistant.get serve them

## Work

It waits for T-5011, which changes the same package, `flai/internal/serve`, and the same design document. It can run beside the task on the review page, since they share no file.

A story's agent's run records its failed start's actions since S-1072. No other run does.

- Record them for a strategic agent's run in `keepFailure` in `agents_start.go`, which the planner, the orchestrator, the analyzer, the curator, and the role launcher each call before they store the run. Leave a story's run to `startFailed` and `recordedActs`, which put the action right for the story. Clear them when the error carries none. Bring the comments on `AgentRun.Actions`, `keepFailure`, and `startFailed` in line.
- The assistant's turns do not go through `keepFailure`. In the `fail` closure of `assistantStarter.Run`, record the error's actions on the run and return them in `TurnResult`. `reply` sets them, as `actions,omitempty`, on flai's message that the turn failed, and on no other message.
- `agent.status` serves the actions of a story's run alone through `servedRun`. Serve those of every other run it answers with the same way: `plans`, `orchestrator`, `past_orchestrators`, `analyzer`, `past_analyzers`, `curator`, and each role's `running`, `run`, and `runs`.
- `assistant.get` passes messages on whole. Serve each message's actions through `serveActions`.

S-1149 adds `shell`, a step kept to a shell, to the same run, result, and message. When it is on main first, put the actions beside it. When it is not, this task needs nothing of it.

In `design/system/flai-cli.md`, the item **A run's `actions`** under S-1072 says that a strategic agent's run records none: say what it records now, and that `agent.status` serves it. In `design/system/strategic-agents.md`, say under "How a turn runs" that flai's message on a turn that could not start carries the error's actions.

## Done when

- A test starts each strategic agent that `TestEveryAgentsFailedStartKeepsItsStepKeptToAShell` covers with an error that carries an action, and finds the action on the run read again from `agents.json`. It fails on the code before the change.
- A test starts the planner in a container with the image missing and the image job turned off, and its recorded run has **Make the image**.
- A test sends the assistant a message in the same state: the conversation's last message is by flai, says why as before, and has **Make the image**, as the run does.
- Tests show that a start that fails for an error with no action, a turn that failed after it started, and one that answered record none, and that a later failure leaves no old action behind.
- A story's run records what it did before, **Start its agent** as **Restart the agent** among it.
- A test reads a conversation stored without the field.
- Tests show `agent.status` serving the action on each kind of run listed, and `assistant.get` on the message, with `host_action` `agent`, enabled only while it is on for the project.
- `flai test` passes on the changed paths, and `flai test --suite integration-changed` on the changed Go files.

## Notes
