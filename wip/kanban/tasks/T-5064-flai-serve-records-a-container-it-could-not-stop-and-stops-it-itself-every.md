---
id: T-5064
type: task
nature: improvement
title: flai serve records a container it could not stop and stops it itself, every minute until it is gone
status: backlog
parent: S-1172
owner: alex
created: 2027-01-02T12:26:02Z
updated: 2027-01-02T12:26:02Z
transitions: []
stream: S-1172
tags: [cli]
touches: [flai/internal/serve/container_left.go, flai/internal/serve/container_left_test.go, flai/internal/serve/container.go, flai/internal/serve/container_test.go, flai/internal/serve/stop.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_hold.go, flai/internal/serve/agents_state.go, flai/internal/serve/serve.go, design/system/flai-cli.md]
---
# T-5064 flai serve records a container it could not stop and stops it itself, every minute until it is gone

## Work

It waits for no task.

`stopContainer` in `flai/internal/serve/container.go` runs `docker stop` once. When that fails, the run is recorded as stopped all the same, and the journal tells the operator to run `docker stop` in a shell. Nothing tries again. This is the cause I-0532 records. Its callers are `Stop` (a story's agent), `OrchestratorStop` (the operator's stop of the orchestrator), and `halt` (the `orchestrate` action turned off, or a run past its time limit).

**Record it.** When the stop fails, keep an entry for the project in `serve/agents.json`, beside the runs in `AgentState`:

- the container's name, and the program that stops it
- the story, or the role's name, whose run it was
- when the stop was asked for, when it was last tried, and what docker said

Keep it apart from the run, since a story's next run replaces the last one and its record. One container has one entry. Record it through `updateAgent`, which locks the file, because `flai serve agent stop` runs in a process of its own.

**Try again.** Put this in a new file, `flai/internal/serve/container_left.go`. `flai serve` tries each entry at its first look and then every minute:

- A stop that passes, or a container docker says does not exist, removes the entry. Journal it once, under the action of the stop it finishes, naming the container and when the stop was asked for.
- A stop that fails keeps the entry with docker's new words and the time. Log it, but not again while the words stay the same.
- Leave alone a container whose name a live run records. An agent sent back from review goes on in its last session, and its container then has the same name.
- No host action gates this: it finishes a stop already asked for, and turning `orchestrate` off is itself one of those stops.
- Run it in the background, as `reminder.soon` in `remind.go` does. A `docker stop` can take ten seconds or never answer, and it must hold up neither the looks nor the end of `flai serve`.

**The words.** The journal's entry for a failed stop says that the container could not be stopped, what docker said, and that `flai serve` tries again every minute until it is gone. It names no command.

**The program.** `stopContainer` takes its program from the project's harness named `container`. From reading the code, an agent on a harness of type `container` with another name and a `--program` of its own would be stopped with the wrong program. Check this with a test, and if it is so, stop it with the program that started it.

Bring the two paragraphs on stopping in `design/system/flai-cli.md` in line: **Stop and resume** in the section on the container harness, and **Stop** in the one on a strategic agent's container.

## Done when

- [ ] A test reproduces I-0532: `docker stop` fails as a story's agent is stopped, and a later look stops the container with no one's help, removes the entry, and journals it once. It fails on the code before the change.
- [ ] Tests cover the same entry for the orchestrator, from the operator's stop and from `orchestrate` being turned off, and that it is tried while both host actions are off.
- [ ] Tests cover a stop that fails again, which keeps the entry and logs once per wording; a container that is already gone; and docker not found.
- [ ] A test shows that an entry outlives a restart of `flai serve` and the story's next run.
- [ ] A test shows that the container of a live run with the same name is left alone.
- [ ] A test shows that a `docker stop` that does not answer holds up neither a look nor the end of `flai serve`.
- [ ] A test shows which program stops an agent on a container harness with a name and a program of its own.
- [ ] No message names `docker stop` as a step, `design/system/flai-cli.md` describes the retry, and `flai test` on the changed paths and `flai test race` pass.

## Notes
