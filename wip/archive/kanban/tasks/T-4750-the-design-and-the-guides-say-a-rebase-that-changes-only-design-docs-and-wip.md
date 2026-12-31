---
id: T-4750
type: task
nature: improvement
title: The design and the guides say a rebase that changes only design, docs, and wip leaves a namespace at the head
status: done
parent: S-1101
owner: alex
created: 2026-12-30T13:33:11Z
updated: 2026-12-30T17:14:55Z
transitions:
  - to: ready
    at: 2026-12-30T17:05:00Z
    by: agent-S-1101
  - to: in-progress
    at: 2026-12-30T17:05:01Z
    by: agent-S-1101
  - to: done
    at: 2026-12-30T17:14:55Z
    by: agent-S-1101
stream: S-1101
tags: [cli]
touches: [design/system/kluster.md, docs/users/flai.md, docs/operators/index.md]
after: [T-4749]
usage:
  source: log
  seconds: 594
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 118
      output: 4914
      cache_read: 1034854
      cache_write: 55208
      cost: 0.7474
---
# T-4750 The design and the guides say a rebase that changes only design, docs, and wip leaves a namespace at the head

## Work

Waits for T-4749, whose rule and ADR it describes.

- `design/system/kluster.md`, § What happens when, **At the head**: state the rule by what differs between the two trees, link the new ADR beside ADR-0292, and replace the sentence that says a commit not in the head's history, as after a rebase or a reset, is not at the head. Say what a commit git no longer has does. Read the rest of the file for text that rests on the old rule, such as the kluster pass's paragraph on "a story whose namespace passed before only design, docs, and wip commits".
- `docs/users/flai.md`: **At the head**, under § What flai says of the namespace before review, says a rebase or reset puts a deploy behind the head. Say instead when it does. Correct **How long a namespace lives**, which speaks only of a deploy followed by such commits.
- `docs/operators/index.md`: the table of what `flai serve` runs says a story entering such a state is deployed. Say it is not when its deploy, and its checks where the state names them, already passed at the head, and link the guide's rule rather than repeat it.

## Done when

- Each of the three documents agrees with the ADR and with `kluster.AtHead`, and each `updated` date is bumped.
- `rg -n "rebase or (a )?reset"` over `design/system` and `docs` finds no sentence that gives the old rule.
- `flai check --strict` and the markdown lint pass on them.

## Notes
