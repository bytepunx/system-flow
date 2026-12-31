---
id: ADR-0430
title: "The asker of a close-out is told flai serve is not running only when it is not or does not serve the project, and is told to ask again when it runs"
status: proposed
date: 2026-12-31
supersedes: []
superseded_by: []
refines: [ADR-0229]
topics: [workflow, acceptance, flai, cli, verify]
---

# ADR-0430 The asker of a close-out is told flai serve is not running only when it is not or does not serve the project, and is told to ask again when it runs

## Context

[ADR-0229](0229-the-close-out-runs-as-a-flai-serve-job-the-story-s-agent-asks-for-with-the.md) §1 has a story's agent ask flai serve for its close-out through a request file, and wait at most ten seconds for flai serve to take it. A request not taken in that time is withdrawn, and the asker is told that flai serve is not running and to run the close-out itself. Nothing checks whether that is so.

On 2026-12-29 it was not (I-0572). flai serve took requests in the same loop that looks after the validating lane, and the lane's preflight finished 114 times between 02:26:15Z and 03:39:49Z, 34 to 51 seconds apart. An asker waits ten, so whether a request was taken depended on when it was asked. S-1076's agent was told three times that flai serve was not running, while it ran, and ran the close-out by hand. Its commit then had no verify record at its head.

flai serve writes its state beside the host's configuration: its process, when it last wrote, and the projects it serves. flai reads it already to say why a story's agent or the merger cannot be started.

## Decision

The asker of a close-out is told that flai serve is not running only when it is not, or does not serve the project. When it runs and serves the project, the asker is told so, and to ask again.

1. **The check.** When a request was not taken in time, flai withdraws it, as before, and then reads flai serve's state. flai serve runs for the project when that state is at most ten seconds old, its process is alive, and it keeps a connection for the project's main checkout.
2. **flai serve runs.** The answer names flai serve's process, says that the request is withdrawn and that nothing runs for it, and says to ask again. It does not say to run the close-out by hand.
3. **It does not, or that cannot be told.** The answer is ADR-0229 §1's, word for word. With no state, an old one, a dead process, or a flai serve that does not serve the project, the asker runs the close-out itself.
4. **Where it holds.** The MCP tool `verify` over stdio and over HTTP, `flai verify --job`, and the request for a rebase and resolve, `flai accept --resolve`. The last said to start flai serve, and says so now only in the second case. The exit codes stay: 2 for `flai verify --job`, 4 for `flai accept --resolve`.

The ten seconds and the withdrawal of ADR-0229 §1 stay. S-1105 also gives close-out requests a loop of their own. That is no new decision: ADR-0229 §2 says already that flai serve looks for them every second.

## Consequences

- An agent whose request met a busy flai serve asks again, and its close-out runs as a job with its event, journal entry, and verify record.
- An agent told that flai serve is not running can rely on it, and runs its close-out itself.
- When flai serve runs and never takes a request, nothing ends its askers' asking again. The answer names the process, so that the operator can look at it.
- The state read is the one beside the configuration the asker's flai uses. A command run with another configuration than flai serve's finds no state there and answers as before.
- The refusals of a pull request's merge and of a kluster job, which say the same of flai serve without checking, are not changed.

## Alternatives considered

- **Wait longer than ten seconds.** It holds the asker's turn longer whenever flai serve is not there, and a look that takes longer still brings the false answer back.
- **Leave the request in place for flai serve to take later.** The asker would have no job to wait for, and an agent that ran its close-out by hand meanwhile would have a second one start in its worktree.
- **Ask again inside flai, without telling the asker.** It is the longer wait under another name, and hides that flai serve is slow.
- **Say in one answer that flai serve is not running or is busy.** The two cases need different next steps, and flai can tell them apart.
