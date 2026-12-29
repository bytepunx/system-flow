---
id: T-4604
type: task
nature: improvement
title: Record the decision that a thread names the criteria it asks to waive, and a resolve that leaves one unsettled needs a reason
status: done
parent: S-1075
owner: alex
created: 2026-12-28T23:57:16Z
updated: 2026-12-29T13:02:22Z
transitions:
  - to: ready
    at: 2026-12-29T13:00:50Z
    by: agent-S-1075
  - to: in-progress
    at: 2026-12-29T13:00:50Z
    by: agent-S-1075
  - to: done
    at: 2026-12-29T13:02:22Z
    by: agent-S-1075
stream: S-1075
tags: [cli]
touches: [design/adrs/README.md, design/adrs/0408-a-thread-names-the-criteria-it-asks-the-operator-to-waive-and-resolving-it.md]
usage:
  source: log
  seconds: 92
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 174
      output: 1900
      cache_read: 491833
      cache_write: 21593
      cost: 0.3098
    - model: claude-sonnet-5-6
      input: 23
      output: 11988
      cache_read: 696979
      cache_write: 143044
      cost: 0.5472
---
# T-4604 Record the decision that a thread names the criteria it asks to waive, and a resolve that leaves one unsettled needs a reason

## Work

Write an ADR with `flai adr new --commit` that refines ADR-0379 and ADR-0402. Today a thread that asks for a waiver is plain text, so flai cannot tell that resolving it waives nothing. The ADR decides:

- **The ask is data.** The opener names the criteria by number when it opens the thread. flai keeps their words in the thread's front matter, under `asks_waiver`, as a waiver keeps its criterion's words. A criterion reworded or ticked since is no longer asked about.
- **Which threads carry it.** Only a thread on a story. Naming criteria marks the thread for the operator alone (ADR-0345).
- **What a resolve says.** The resolving entry says which of the named criteria are waived, by whom and when, and which are neither ticked nor waived.
- **When a resolve is refused.** When a named criterion is neither ticked nor waived, nobody but the opener has answered since the opener's last entry, and no reason is given. The refusal carries the action **Waive criteria n, m**. A reason, or a reply before the resolve, is the "answer otherwise" that I-0556 asks for.
- **What stays.** Resolving never waives by itself. No agent waives (ADR-0379). flai alone writes the action, from the numbers the agent gave, so ADR-0402 § 2 holds.

Give the alternatives turned down: reading the criteria out of the thread's text, a resolve that waives, and refusing a resolve whatever its reason.

It waits for no task. The others build what it decides.

## Done when

- The ADR is accepted, names the front matter field, and gives the refusal's exact condition.
- `design/adrs/README.md` lists it, and `flai check --strict` passes.

## Notes

Drafted by planner-S-1075.
