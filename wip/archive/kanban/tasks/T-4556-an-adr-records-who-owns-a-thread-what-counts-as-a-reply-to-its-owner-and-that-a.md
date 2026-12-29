---
id: T-4556
type: task
nature: improvement
title: An ADR records who owns a thread, what counts as a reply to its owner, and that a reply starts a planner without the orchestrator
status: done
parent: S-1063
owner: alex
created: 2026-12-28T19:46:13Z
updated: 2026-12-29T09:39:26Z
transitions:
  - to: ready
    at: 2026-12-29T09:25:10Z
    by: agent-S-1063
  - to: in-progress
    at: 2026-12-29T09:25:10Z
    by: agent-S-1063
  - to: done
    at: 2026-12-29T09:39:26Z
    by: agent-S-1063
stream: S-1063
tags: [cli]
touches: [design/adrs/README.md, design/adrs/0407-a-thread-on-a-started-story-is-its-agent-s-and-any-other-its-opener-s-and-an.md]
usage:
  source: log
  seconds: 856
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 85
      output: 13431
      cache_read: 2041382
      cache_write: 143835
      cost: 1.4458
---
# T-4556 An ADR records who owns a thread, what counts as a reply to its owner, and that a reply starts a planner without the orchestrator

## Work

The decision under criteria 1, 2, and 3. It waits for nothing. T-4521 reads its owner rule.

Two accepted ADRs decide otherwise today. ADR-0222 rejected "Start the planner on every operator entry, without the orchestrator", since it spends on every confirmation. ADR-0181 has a pending recommendation on a thread await the story's agent unless that agent opened it, which is half of I-0515.

Write one ADR with `flai adr new`, with `--refines` on ADR-0181 and ADR-0222. It records:

- **Who owns a thread.** The story's agent owns a thread on its story, a task of it, or its narrative, whoever opened it. Any other thread is its opener's. Say who owns a planner's thread on a story still in the backlog or ready, which has no agent yet: recommended, the planner, until the story starts. A planner's cost of delay question and its plan are on such threads.
- **What counts as a reply.** An entry by anyone but the owner, after the owner's last. A resolve, a pending recommendation, and a notice of flai's own are none. The confirmation flai serve writes after `confirm_after` is one.
- **How a planner's start is bounded.** Recommended: it waits `orchestration.coalesce` after the reply, and starts only if the thread is still open then. The orchestrator answers and resolves most plan threads, so those start no run. Several replies start one run.
- **What starts no one.** A story's agent the operator stopped, and a story with a block an agent or the operator wrote.

Give the alternatives and why each was not taken. Leaving the planner to the orchestrator's judgement is one: a confirmation by flai serve never reached the planner that way (TH-1636, TH-1655).

Accept it with `flai adr accept`. Its own file widens this task's touches when it is committed. Its number is not known yet.

## Done when

- The ADR is accepted through flai, and the generated index `design/adrs/README.md` lists it.
- `flai check --strict` and the markdown lint pass on it.

## Notes

Drafted by planner-S-1063.
