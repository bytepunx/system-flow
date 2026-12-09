---
id: T-3911
type: task
nature: feature
title: The flaiover user guide says what the card's deploy and checks dots mean and where the live output shows
status: done
parent: S-0921
owner: alex
created: 2026-12-09T17:22:26Z
updated: 2026-12-09T19:18:02Z
transitions:
  - to: ready
    at: 2026-12-09T19:17:34Z
    by: agent-S-0921
  - to: in-progress
    at: 2026-12-09T19:17:35Z
    by: agent-S-0921
  - to: done
    at: 2026-12-09T19:18:02Z
    by: agent-S-0921
stream: S-0921
tags: [docs, flaiover]
touches: [docs/users/flaiover.md]
after: [T-3908, T-3909, T-3910]
usage:
  source: log
  seconds: 27
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 31
      output: 2835
      cache_read: 487942
      cache_write: 15669
      cost: 0.2492
---
# T-3911 The flaiover user guide says what the card's deploy and checks dots mean and where the live output shows

## Work

Describe for users what T-3908, T-3909, and T-3910 built; it waits for them because it describes their behaviour as built.

- In `docs/users/flaiover.md`, where the board's agent dots are described, add the blue pulsing ship-wheel dot for a deploy and the blue pulsing checklist dot for a checks run, each in its own sentence.
- Where the Deployments page and the review page are described, say that each shows a deploy and a checks run as running, passed, or failed as it changes, and that the checks output follows live in a pane that folds once the run ends.

## Done when

- `docs/users/flaiover.md` describes both dots and the live output pane on both pages, and the markdown lint passes.

## Notes

Write each behaviour in its own sentence, in the present tense, naming no story, as `documentation.md` asks.
