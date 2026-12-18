---
id: T-4303
type: task
nature: experiment
title: Read flai stats for each week before and after the lane on the host and write the weekly tables into the results document
status: backlog
parent: S-1014
owner: alex
created: 2026-12-18T00:45:54Z
updated: 2026-12-18T00:45:54Z
transitions: []
stream: S-1014
tags: [cli]
touches: [design/experiments/S-1014-compare-rework-lead-time-and-throughput-in-the-weeks-before-and-after-the-validating-lane.md]
after: [T-4302]
---
# T-4303 Read flai stats for each week before and after the lane on the host and write the weekly tables into the results document

## Work

Run the command T-4302 named, `flai stats --json --since <n>d`, in the main checkout on the host, where flai serve's journal and the merge queue's event log are. Read every week of the windows T-4302 set: the before weeks, the weeks between S-1010's and S-1013's acceptances, and the after weeks.

Write into `## Results` one table per group of figures, one row per week, each table naming the command, the day it was run, and the window that produced it (criterion 2):

- from `rework.weeks[]`: `landed`, `revalidations` by trigger and by outcome, `revalidations_per_landed`, `sent_back` by cause, `rework_seconds`, `job_seconds`, and `repeated` with its story IDs;
- the throughput per week;
- the `review` timer, and the time in the validating lane from the workflow's timers or the time in state;
- the ready wait at p50 and p85.

Set each figure against the success measure, line by line. Where a source could not be read, say so, and leave the figure out rather than write 0.

A story's agent running in a container has neither the host's journal nor `~/.flai`. If this task cannot read them there, ask the operator on a thread on S-1014 to run the command on the host, naming it, and use what they send back.

Waits for T-4302: the hypothesis must be committed before any after figure is read.

## Done when

- `## Results` has the weekly tables for every week of the windows, each naming its command and window.
- Each line of the success measure is marked met or not met, with its figures.

## Notes
