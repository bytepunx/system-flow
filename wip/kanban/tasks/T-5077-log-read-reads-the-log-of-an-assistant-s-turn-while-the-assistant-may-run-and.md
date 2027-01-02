---
id: T-5077
type: task
nature: remediation
title: log.read reads the log of an assistant's turn while the assistant may run, and says when a log is an agent run's
status: backlog
parent: S-1176
owner: alex
created: 2027-01-02T12:44:38Z
updated: 2027-01-02T12:52:23Z
transitions: []
stream: S-1176
tags: [cli, go, tests, design]
touches: [design/adrs/README.md, flai/internal/hostapi/logs.go, flai/internal/hostapi/logs_test.go, design/system/strategic-agents.md]
---
# T-5077 log.read reads the log of an assistant's turn while the assistant may run, and says when a log is an agent run's

## Work

The chat already links the log path in flai's notice, since `render` in `flaiover/src/lib/markdown.ts` makes each log path a link to the log page. The link leads to a refusal. `agentLogOwned` in `flai/internal/hostapi/logs.go` takes as a log's subject only a story's ID, a built-in strategic agent's kind, or a role's name. The log of an assistant's turn is named `<key>-assistant-<conversation>-<start>.log`, and that subject is none of these.

A turn's log holds the operator's conversation, so the rules [ADR-0374](../../../design/adrs/0374-the-dashboard-reaches-the-operator-s-assistant-through-five-host-methods-reads.md) gives the reads of conversations hold for it too: no agent reads it, and nobody reads it while the assistant is off.

Write an ADR with `flai adr new` that refines ADR-0300 and ADR-0374, and accept it. It decides:

- `log.read` also reads the log of a turn of the project's assistant, in `flai serve`'s `agents` folder.
- It reads that log only while the assistant may run for the project, as `assistant.get` answers a conversation only then. Otherwise it refuses, in the words that say what is off and how to turn it on. Every other log is read as before, whatever the host actions say.
- Its answer says when the log is an agent run's, as `agent_run`, left out otherwise.
- A read of its own, `log.entries`, answers an agent run's log as short entries, under the same confinement and the same refusals. The task on `log.entries` builds it.
- Neither read joins `guard.HostAPIReads`. `agent.stream` is on that list, and the guard judges a method by its name alone, so a `log` parameter there would let every agent read the operator's conversations. The ADR names that as the alternative it turns down.
- `agent.stream` with the role `assistant` already answers the newest turn to any agent. The ADR says so in its consequences and leaves it as it is.

Then change the code:

- `agentLogOwned` takes the subject `assistant-<conversation>` when the conversation has the form flai gives its IDs, `c-<UTC time>-<six hex digits>`. Nothing looser: the project's key must still not read another project's runs, such as those of a project whose key is this one's and a hyphen.
- `log.read` refuses such a log while `Host.Assistant`'s `Check` does, with `assistantOff`, and where the host offers no assistant, with `noAssistant`. It asks once it knows the log is the project's turn's, and before it looks at the file, so that the refusal does not say whether the log is there.
- `LogRead` gains `agent_run`, set for a log in the `agents` folder that the project owns.
- `logReadable`, the words each refusal ends on, names the assistant's turns.

In `design/system/strategic-agents.md`, say in a sentence of its own under "From the dashboard" that the dashboard reads a turn's log through `log.read` while the assistant is on, citing the ADR.

## Done when

- A test reads the log of an assistant's turn named as I-0537 names it, by its absolute path and by `~/`, while the assistant may run. It fails on the code before the fix.
- Tests cover the refusal while the assistant may not run: with the host action off, with `assistant.agent` disabled, and on a host that offers no assistant, as `flai hostapi` in a shell. Each says what is off, and answers the same whether the log is there or not. In each of them the logs of a story's agent and of a role are still read.
- Tests cover the other refusals: another project's turn, a project's whose key starts with this one's, a subject that only begins with `assistant-`, a file in the turn's cache folder, and a link from such a name to another file.
- A test shows that the log of a turn that is not there, as after its conversation was deleted, is answered as none.
- A test shows `agent_run` on a story's agent's, a role's, and a turn's log, and absent on a job's log and on `serve.log`.
- The ADR is accepted and in the index.
- `flai test` passes on the changed paths.

## Notes
