---
id: T-4570
type: task
nature: remediation
title: An ADR records the thread rule on the move to review, who resolves each kind of thread before it, and the awaiting block on a story whose agent runs
status: done
parent: S-1067
owner: alex
created: 2026-12-28T20:19:50Z
updated: 2026-12-29T21:40:25Z
transitions:
  - to: ready
    at: 2026-12-29T21:03:32Z
    by: agent-S-1067
  - to: in-progress
    at: 2026-12-29T21:03:32Z
    by: agent-S-1067
  - to: done
    at: 2026-12-29T21:40:25Z
    by: agent-S-1067
stream: S-1067
tags: [cli, conventions]
touches: [design/adrs/README.md, design/adrs/0410-a-story-s-move-to-review-refuses-while-a-thread-on-it-is-open-or-answered-and.md]
usage:
  source: log
  seconds: 2213
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 60
      output: 273
      cache_read: 2315476
      cache_write: 117549
      cost: 1.0076
---
# T-4570 An ADR records the thread rule on the move to review, who resolves each kind of thread before it, and the awaiting block on a story whose agent runs

## Work

It waits for nothing. T-4541, T-4542, and T-4543 build what it decides.

Write one ADR with `flai adr new`, refining ADR-0301, ADR-0205, ADR-0248, ADR-0312, and S-1062's ADR-0403. It decides four things:

- **The rule's name.** Recommended: widen `no-open-question` to count threads, rather than add a rule. An older flai refuses to open a project whose board names a rule it does not know (I-0518), so a new name could not go on this repository's own board in this story, as criterion 1 asks. The three boards name `no-open-question` already.
- **Who resolves each thread before the move.** Under the rule, no thread may wait for the story to be back in review. List each kind: the story agent's own, flai's send-backs, the orchestrator's finding, a planner's, and flai serve's notices on a story.
  - The story's agent resolves the orchestrator's finding once it has replied with the fix and the commit. The orchestrator checks the new head, and opens a new thread if the finding stands. Say plainly that this changes what S-1061 wrote, that the orchestrator resolves its finding once the story is back in review.
  - A planner's thread stays the orchestrator's or the operator's to resolve, as S-1062 has it, and does not wait for review.
- **The awaiting block while the agent runs.** The block of ADR-0205 now covers a story whose agent is running or ended otherwise. flai serve's own awaiting block does not stop an automatic restart, a send-back's start, or a start on a reply. Only a block an agent or the operator wrote does, as today.
- **A repeated send-back** (ADR-0360). Its thread awaits the operator, so it now holds the story in progress rather than in review.

TH-1673 approved the last three.

## Done when

- The ADR is accepted, names what it refines, and records the alternative not taken for each decision.
- `design/adrs/README.md` lists it, and `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-S-1067. The ADR's own file joins the touches when it is committed.
