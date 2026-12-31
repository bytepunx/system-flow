---
id: T-4705
type: task
nature: improvement
title: An ADR decides how a list that several stories add to is kept, so that two additions do not meet on one line
status: done
parent: S-1092
owner: alex
created: 2026-12-30T12:43:25Z
updated: 2026-12-30T15:50:02Z
transitions:
  - to: ready
    at: 2026-12-30T15:48:41Z
    by: system-flow
  - to: in-progress
    at: 2026-12-30T15:48:41Z
    by: system-flow
  - to: done
    at: 2026-12-30T15:50:01Z
    by: agent-S-1092
stream: S-1092
tags: [cli, dashboard]
touches: [design/adrs/README.md, design/adrs/0422-a-list-that-several-stories-add-to-is-kept-so-that-each-addition-is-a-unit-of.md]
usage:
  source: log
  seconds: 80
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 1252
      output: 14234
      cache_read: 1731281
      cache_write: 135344
      cost: 1.6286
    - model: claude-sonnet-5-6
      input: 61
      output: 32385
      cache_read: 2270335
      cache_write: 308720
      cost: 1.3228
---
# T-4705 An ADR decides how a list that several stories add to is kept, so that two additions do not meet on one line

## Work

First, since every other task builds the shape it decides. I-0551 names ways out and recommends none. Write the ADR with `flai adr new`, from its instances and the threads TH-1644, TH-1645, TH-1647, TH-1649, and TH-1652.

What the plan proposes it decide:

1. In Go, a list that several stories add to is assembled from declarations. Each spec table, action example, and row of the write tests is a top-level declaration of its own, beside the code it is about. Two stories that add in different files never meet, and two that add in one file are settled by the declaration merge of ADR-0326.
2. In the dashboard, the methods and the releases that bring them are one table, sorted by method, one line per method. Two additions then land apart unless their names are neighbours.
3. In a design document, each host API method or family has a list item of its own, in place of a share of one table row.

Say why each way out in I-0551 is not enough alone:

- One entry per line with a trailing comma: two additions after the same last line are still two changes at one place, and git stops on them.
- Sorting a short list: `design.init` and `forge.push`, the pair of TH-1649, fall between the same two neighbours in a sorted `METHOD_RELEASES` as it stood then. `designSpecs` and `forgePushSpecs` fall between the same two in a sorted `writeTables`.
- Leaving it to the merger (ADR-0400): it settles the stop, but each one costs a model run and another close-out.

Give a general list merge in `flai/internal/storygit` as an alternative considered: it would have to know each list's syntax, and ADR-0326 rejected keeping both sides of git's hunks.

Name the precedent: `hostAPIWrites` in `guardreads_test.go` is a long sorted list that every host API story adds to, and none of the five threads names that file. Say what stays possible: two stories that add neighbouring methods to the dashboard's table still stop, and the merger or the story's agent settles that.

## Done when

- An accepted ADR records the three decisions, the alternatives with why each was not taken, and the conflict that stays possible.
- It refines ADR-0326 and carries topics.
- `design/adrs/README.md` lists it, written by flai.
- `flai check --strict` is clean for the story.

## Notes
