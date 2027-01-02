---
id: T-5078
type: task
nature: remediation
title: log.entries reads an agent run's log by its path, as the entries the dashboard shows of a run, and no agent may ask for it
status: backlog
parent: S-1176
owner: alex
created: 2027-01-02T12:44:49Z
updated: 2027-01-02T12:52:34Z
transitions: []
stream: S-1176
tags: [cli, go, flaiover, tests]
touches: [flai/internal/hostapi/logs.go, flai/internal/hostapi/logs_test.go, flai/internal/hostapi/writes_actions.go, flai/internal/hostapi/guardreads_test.go, flai/internal/guard/hostapi_test.go, flai/internal/serve/stream.go, flai/internal/serve/stream_test.go, flai/cmd/serve_actions.go, flai/cmd/serve_actions_test.go, flaiover/src/lib/server/agent.ts, design/system/flai-cli.md]
after: [T-5077]
---
# T-5078 log.entries reads an agent run's log by its path, as the entries the dashboard shows of a run, and no agent may ask for it

## Work

It waits for T-5077, whose ADR decides this read, and whose checks of an agent run's log and of the assistant it uses.

The log is raw stream-json, which the operator cannot read even once the page opens it. flai already turns that into short entries, in `streamRun` and `streamEntries` in `flai/internal/serve/stream.go`, but `agent.stream` reads only the newest run of a story, a planned item, or a role. A conversation's failed turn is often not its newest.

It is a method of its own and not a parameter of `agent.stream`, because `agent.stream` is on `guard.HostAPIReads`, the reads any agent may make, and the guard judges a method by its name alone.

- `log.entries` takes `{path, after?}`, `path` as `log.read` takes it and `after` as `agent.stream` takes it, and answers what `agent.stream` answers. It is a read under no host action.
- It makes the path absolute, follows its links, and refuses it as `log.read` does, with the same functions of `logs.go`, a turn's log while the assistant may not run among them. It also refuses a log that is not an agent run's, saying so.
- It opens the log as `readConfinedLog` does, so that a link put in its place between the check and the read is not followed. Share that part rather than write it again.
- `Host` in `writes_actions.go` gains `LogEntries`, wired in `flai/cmd/serve_actions.go` beside `AgentStream`. In `stream.go` it makes the entries with the code `Stream` uses. It finds the run whose `Log` is that path among the project's runs, for its agent, start, end, and outcome, and whether it is under way. flai keeps only the newest run of some kinds, so a log with no run is read all the same, as not running, with its start taken from its name.

`agent.stream` stays as it is.

Put each part of the new method where the last list of `design/conventions/code-quality.md`'s project additions says:

- Its spec is in a table of its own in `logs.go`, registered with `registerWrites` and covered with `coverWrites` in `logs_test.go`.
- Its line in `METHODS` in `flaiover/src/lib/server/agent.ts` names the next flai release. `contract_test.go` fails while the dashboard does not ask for it.
- Its line in `hostAPIWrites` in `guardreads_test.go` gives the reason: it reads the assistant's turns, which no agent reads. Say the same of `log.read` there.
- Its list item is in `design/system/flai-cli.md`, under "The host API's methods".

## Done when

- A test reads a failed turn's log through `log.entries` and gets its entries, the last one the session's end with its error. It does so while a later turn of that conversation is the one flai has recorded.
- Tests cover reading on from `next`, a run under way, and a log with no recorded run.
- A test in `flai/internal/guard/hostapi_test.go` shows that the guard refuses `flai hostapi log.entries` and `flai hostapi log.read` to each sub-agent and to each strategic agent.
- Tests cover the refusal of a turn's log while the assistant may not run, in `log.read`'s words, and on a host that offers no assistant. In both, a story's agent's log still gives its entries.
- Tests cover the other failures: a path `log.read` refuses, a log that is no agent run's, an empty path, an offset below zero, a log that is not there, a link put in place of the log, and a log that ends in the middle of a line.
- The tests of `agent.stream` pass unchanged.
- `flai test` passes on the changed paths, and `flai test --suite integration-changed` on the changed Go files.

## Notes
