---
id: ADR-0389
title: "A kluster request of a story's agent is answered with a waiting job only when an agent asked for it and it answers the request, else takes that job's place, and a look queues no checks run behind its story's deploy at that head"
status: accepted
date: 2026-12-17
supersedes: []
superseded_by: []
refines: [ADR-0292]
---

# ADR-0389 A kluster request of a story's agent is answered with a waiting job only when an agent asked for it and it answers the request, else takes that job's place, and a look queues no checks run behind its story's deploy at that head

## Context

[ADR-0292](0292-a-story-s-agent-asks-flai-serve-to-deploy-check-and-tear-down-its-own-story-s.md) §1 keeps one job per story in the kluster queue: "A request while a job of the story waits or runs is answered with that job's id and queues nothing." A deploy at a newer head was the one exception.

[I-0481](../issues/I-0481-flai-serve-answers-a-story-s-kluster-teardown-with-a-waiting-checks-job-of.md) shows where that rule fails. A story's agent asked for a deploy, whose checks run as its tail. The story moved to review while that tail ran, and a look queued a second checks run of the story at the same head. That checks job waited behind other stories' deploys. The operator sent the story back to in-progress, and its agent asked three times for a teardown. Each request was answered with the look's checks job and queued nothing. The checks job was then refused unrun, since a look's job does not run for a story in progress, and nothing logged why. The agent's namespace stayed up until the operator tore it down by hand.

Three things combined: a request was answered with a job of another kind, a job no agent asked for answered an agent's request, and the look queued a checks run its story's deploy was about to run.

## Decision

**A request from a story's agent is answered with a job of its story that runs, or with one that waits only when an agent asked for it and it answers the request. Otherwise the asked job takes the waiting one's place. A look queues no checks run while a deploy of its story at that head runs or waits, and logs a job it refuses unrun.**

This refines ADR-0292 §1's "One job per story in the queue". The rest of ADR-0292 stands.

### 1. Which waiting job answers a request

| Request | Answered with a waiting job its agent asked for that is |
|---------|-----------------------------------------------------------|
| Teardown | A teardown |
| Checks | Any job, since a deploy runs the checks as its tail |
| Deploy | A checks run, a teardown, or a deploy at the request's head |

- A job that runs answers any request of its story, as before.
- A waiting job no agent asked for, one a look queued, answers no request. A look's job of a story in progress is refused unrun, or runs nothing, so an agent waiting on it would never get its `kluster` event.

### 2. What the asked job replaces

- When no waiting job answers the request, the asked job takes the place in the queue of the first waiting job of its story. Any other waiting job of the story is removed. With none waiting, the job goes to the end of the queue.
- So a teardown asked while an asked deploy waits replaces that deploy, and the agent gets the teardown's event. Each story has one asked job's state file, so two asked jobs of one story in the queue would overwrite each other's state.

### 3. What the looks queue and log

- A look queues no checks run alone of a story while a deploy of that story at that head runs or waits, whoever asked for it. That deploy runs the checks once it passes, while the `checks` host action is on.
- A job a look queued that is refused before it runs anything is logged at info as `kluster job not run`, with its story, kind, job id, and why. No agent is told its end, so the log is its only trace.

## Consequences

- An agent sent back from review can tear its namespace down while a look's job of its story still waits. Its deploy and checks requests are not held behind a look's job either.
- A teardown asked while the agent's own deploy waits drops that deploy, which the agent no longer wants.
- The review no longer runs a story's checks twice at one head when its agent's deploy is still running them.
- The serve log says why each look job ended without running.

## Alternatives considered

- **Queue the teardown behind the waiting job.** The asked teardown would wait for a job that is refused unrun, or for a deploy the agent no longer wants. Two asked jobs of one story would also share one state file.
- **Refuse the request while a look's job waits.** The agent cannot clear a look's job, so it could not act on the refusal.
- **Have the look's job tell the agent its end.** The agent did not ask for it, and its end says nothing about the teardown it asked for.
