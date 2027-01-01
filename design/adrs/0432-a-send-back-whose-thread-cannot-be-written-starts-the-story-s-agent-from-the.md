---
id: ADR-0432
title: "A send back whose thread cannot be written starts the story's agent from the job's record, and flai serve tells the operator"
status: accepted
date: 2027-01-01
supersedes: []
superseded_by: []
refines: [ADR-0248, ADR-0313]
topics: [workflow, acceptance, flai, cli, orchestration]
---

# ADR-0432 A send back whose thread cannot be written starts the story's agent from the job's record, and flai serve tells the operator

## Context

A rebase and resolve job ([ADR-0313](0313-rebase-and-resolve-runs-as-a-flai-serve-job-that-rebases-a-review-story-s.md) §6) and a state job ([ADR-0312](0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md) §4) send a story back in two writes: the move to in-progress, then the thread that says why ([ADR-0248](0248-every-acceptance-commits-the-main-checkout-s-uncommitted-files-under-wip-design.md)). flai serve starts the story's agent on that thread, and on nothing else.

When the second write fails, the story is in progress with nobody on it. [I-0614](../issues/I-0614-a-rebase-and-resolve-job-that-sends-a-story-back-opens-no-thread-when-the-close.md) records one that sat so for over five hours and held two others. The failure was only in the job's record and in flai serve's log, which nobody reads unasked.

The markdown lint refused that thread, and quoting a tool's output in a block keeps the lint from refusing another. A write can still fail for other reasons, such as a threads folder that cannot be written.

## Decision

**A send back whose thread cannot be written starts the story's agent from the job's record, and flai serve tells the operator.**

1. **The start.** At each look, flai serve starts the agent of a story in progress whose last move is the send back of its rebase and resolve job or its state job, when that job's record says `sent back` and names no thread. The move's note on the story repeats the job's reason, which names the job, so a record of an earlier send back starts nothing. The agent goes on in its last session where it has one, as for a send back with a thread, and no automatic restart is spent.
2. **Once per job.** The agent is started only when its newest run began before the send back and has ended. The run recorded at the start is later than the send back, so neither a second look nor a restart of flai serve starts another.
3. **Who is left alone.** The same stories as for a send back with a thread: one blocked by hand, one whose agent the operator stopped, one whose agent is off or runs elsewhere, one flai serve never ran an agent for, and one that has moved since.
4. **What the agent is told.** The job, its reason, and its log, and that there is no thread to read.
5. **What the operator is told.** A journal entry of method `sendback.thread`, outcome `failed`, says which send back has no thread and why. One thread on `system-flow.yaml`, by `flai serve`, says so too in fixed words with the error in a block. It says whether flai serve starts the agent, and carries the operator's step when it cannot. The operator resolves it. When that thread fails as well, the journal entry and the log stand alone, and the agent is still started.

This refines ADR-0313 §6 and ADR-0248, whose send back starts the agent on its thread alone. A send back whose thread was written is unchanged.

## Consequences

- A failed write of a job's send-back thread no longer leaves the story in progress with no agent, as long as the job's record could be written. A full disk can fail both, and then nothing starts: the job reads as running until flai serve restarts.
- The agent reads the job's reason and its log, not the findings the thread would have quoted. The log holds them.
- The job's record under `.flai-cache` is now read to start an agent, not only to show a job. A record that is missing, cannot be read, or was replaced by a later job of the story starts nothing, and flai serve warns of one it cannot read.
- flai accept's own send back is not a job and has no record. It reports the failure to whoever ran it.
- The journal method is its own, so `flai stats` counts the entry as no validation.

## Alternatives considered

- **Try the thread again at each look.** A full disk or a refused text fails the same way each time, and the story waits meanwhile.
- **Write the thread before the move.** A failed thread would then stop the send back, and the story would stay in review with a branch that cannot be accepted.
- **Only tell the operator.** They would have to start an agent by hand for work flai serve can hand over itself.
