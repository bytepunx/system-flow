---
id: T-4302
type: task
nature: experiment
title: Write the results document's hypothesis, success measure, and windows before any after figure is read, and commit it
status: done
parent: S-1014
owner: alex
created: 2026-12-18T00:45:46Z
updated: 2026-12-19T04:34:52Z
transitions:
  - to: ready
    at: 2026-12-19T04:34:16Z
    by: agent-S-1014
  - to: in-progress
    at: 2026-12-19T04:34:17Z
    by: agent-S-1014
  - to: done
    at: 2026-12-19T04:34:52Z
    by: agent-S-1014
stream: S-1014
tags: [cli]
touches: [design/experiments/S-1014-compare-rework-lead-time-and-throughput-in-the-weeks-before-and-after-the-validating-lane.md]
usage:
  source: log
  seconds: 35
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 5
      output: 1720
      cache_read: 234424
      cache_write: 21776
      cost: 0.2555
---
# T-4302 Write the results document's hypothesis, success measure, and windows before any after figure is read, and commit it

## Work

Copy `design/experiments/template.md` to the results document this task touches, with `story: S-1014`, and write its `## Hypothesis` and `## Success measure` from criterion 1, before reading any figure from a week after the lane:

- `revalidations_per_landed` falls to 1.1 or below, from about 1.4 between 2026-11-20 and 2026-12-17;
- no story landed needs three or more revalidations (14 did then);
- `job_seconds` per story landed falls;
- throughput and the review-to-done p85 get no more than 10% worse.

Take the before figures from S-1009's Notes, where its baseline is recorded, and E-0041's Notes. In `## What was done`, name the windows:

- the after weeks: the whole ISO weeks from the Monday after S-1013's acceptance, read from its `done` transition;
- the before weeks: as many whole ISO weeks just before S-1010's acceptance;
- the weeks between S-1010's and S-1013's acceptances, if any, read on their own, so that S-1010's effect is told apart from the lane's.

Name the command that will produce the figures, `flai stats --json --since <n>d` run in the main checkout on the host, with a window that reaches the first before week.

Commit it with `task_done`, so that git shows the hypothesis written before any after figure.

Waits for nothing.

## Done when

- The results document has its front matter, `## Hypothesis`, `## Success measure`, and the windows in `## What was done`, with dates.
- It is committed on the story branch, and no after figure is in it yet.

## Notes
