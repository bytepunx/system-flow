---
id: S-1014
type: story
nature: experiment
title: Compare rework, lead time, and throughput in the weeks before and after the validating lane, and recommend keeping, changing, or dropping it
status: ready
parent: E-0041
owner: alex
created: 2026-12-17T21:57:44Z
updated: 2027-01-02T12:40:46Z
transitions:
  - to: ready
    at: 2026-12-18T18:01:36Z
    by: alex
  - to: in-progress
    at: 2026-12-19T04:31:46Z
    by: agent-S-1014
  - to: ready
    at: 2026-12-30T08:19:24Z
    by: alex
blocked:
  - from: 2026-12-19T04:35:24Z
    reason: "the after weeks, 2026-W52 and W53, have not happened yet: no figure after the validating lane exists until 2027-01-04; unblock on or after that date (TH-1550 asks whether to measure later, past the holidays)"
tags: [cli]
topics: [metrics, workflow, acceptance]
touches: [design/experiments/S-1014-compare-rework-lead-time-and-throughput-in-the-weeks-before-and-after-the-validating-lane.md, design/experiments/README.md]
after: [S-1013, S-1009]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 315
  priced_by: harness
  turns:
    - day: 2026-12-19
      work: 22
    - day: 2026-12-21
      work: 5
  models:
    - model: claude-opus-5-5
      input: 64
      output: 23256
      cache_read: 3170093
      cache_write: 294471
      cost: 3.4552
  strategic:
    - kind: planner
      seconds: 220
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 54
          output: 18793
          cache_read: 5452967
          cache_write: 238231
          cost: 3.3725
    - kind: orchestrator
      seconds: 357
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 63
          output: 465
          cache_read: 2131721
          cache_write: 296256
          cost: 0.8921
        - model: claude-opus-5-6
          input: 27
          output: 180
          cache_read: 1214089
          cache_write: 212544
          cost: 1.8226
        - model: claude-sonnet-5-6
          input: 7
          output: 58
          cache_read: 139140
          cache_write: 55484
          cost: 0.0961
forecast:
  duration: 1h
  delivery: 2027-01-02T20:49:00Z
  basis: "Its own forecast of 1h; 10th in the pull order with an in-progress limit of 2, behind S-1159, S-1167, S-0998, S-1166, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150 and S-0241."
  by: flai
  at: 2027-01-02T12:40:46Z
finalized:
  by: alex
  at: 2026-12-18T18:01:20Z
---
# S-1014 Compare rework, lead time, and throughput in the weeks before and after the validating lane, and recommend keeping, changing, or dropping it

## Goal

The operator knows whether the validating lane did what E-0041 set out to do, from figures rather than impressions. Once the lane has run for at least two whole ISO weeks, this story reads S-1009's `rework` section and the existing flow figures for the same number of weeks before and after it. It writes a results document recommending that the lane be kept as is, changed (its limit, its `runs`, or the triggers that restart it), or dropped.

## Acceptance criteria

- [x] The results document under `design/experiments/` states the hypothesis before reading any after figure: with the lane at limit 1, `revalidations_per_landed` falls to 1.1 or below (from about 1.4 between 2026-11-20 and 2026-12-17), no story landed needs three or more revalidations (14 did then), `job_seconds` per story landed falls, and throughput and the review-to-done p85 get no more than 10% worse.
- [ ] It gives, for each week before and after, from `flai stats --json`: `rework.weeks[]` (`landed`, `revalidations` by trigger and outcome, `sent_back` by cause, `rework_seconds`, `job_seconds`, `repeated`), the throughput, the `review` timer and the time in the validating lane, and the ready wait. It names the command and window that produced each figure.
- [ ] It looks at the stories the lane sent back, by cause, and says whether any of them would have landed under the old board, and at the longest waits in review for approval, and says whether the lane's limit, not the approvals, was the constraint.
- [ ] It recommends adopt, adapt (saying what to change, such as a limit of 2, or different `runs`), or drop, and the operator's choice at acceptance is recorded in the story's Notes. Any change it recommends is filed as an issue or a draft story under E-0041.

## Tasks
- T-4302 Write the results document's hypothesis, success measure, and windows before any after figure is read, and commit it
- T-4303 Read flai stats for each week before and after the lane on the host and write the weekly tables into the results document
- T-4304 Judge each send-back out of the lane by cause against the old board, and each longest wait in review for approval against the lane's limit
- T-4305 Recommend adopt, adapt, or drop, file each change it recommends as an issue or a draft story under E-0041, and index the document
- T-4306 Ask the operator to choose adopt, adapt, or drop, and record the choice in the story's Notes and the results document

## Notes

- `after`: S-1013, the lane on this repository's board, and S-1009, the figures. Promote this story only once the lane has run two whole weeks; the after weeks start on the Monday after S-1013 is accepted.
- The baseline figures are in E-0041's Notes and, once S-1009 is accepted, in its Notes as the section reports them.
- S-1010 narrows the rebase trigger before the lane exists. Its effect is part of the before-and-after difference. If S-1010 is accepted well before S-1013, the document can separate the two by reading the weeks between them on their own.

### Planning

Written by planner-S-1014 on 2026-12-18. The plan is summarised on the plan's thread on this story.

Touches:

| Touch | Source | Why |
|-------|--------|-----|
| `design/experiments/S-1014-compare-rework-lead-time-and-throughput-in-the-weeks-before-and-after-the-validating-lane.md` | declared | The results document, criteria 1 to 4. |
| `design/experiments/README.md` | layout | Its table lists every results document with its recommendation. |

`flai touches suggest` found nothing: no commit on main has changed the declared document, which does not exist yet. Left out: the issues and draft stories criterion 4 files, which flai writes under `design/issues/` and `wip/` and which no claim counts (ADR-0284, ADR-0334); and S-1014's own Notes, which T-4306 writes with `item_edit`. No code, design, or docs document changes: an experiment records what it found here, and a change it recommends is a story of its own.

`after`:

- S-1013: this story reads the lane S-1013 adds to `design/workflows/board.md`, and S-1013's acceptance sets where the after weeks start.
- S-1009: this story reads the `rework` section S-1009 adds to `flai stats --json`, and the weekly baseline recorded in its Notes. S-1013 names S-1009 too; this story reads S-1009's output itself, so it stands.

S-1012, which runs the lane, and S-1008, whose ADR defines it, are reached through S-1013 and not named again. S-1010 writes nothing this story reads; its acceptance date only splits the before weeks, read from its transitions.

Tasks, in five layers, one after the other, since all five write the one results document:

1. T-4302 writes the hypothesis, the success measure, and the windows, and commits them before any after figure is read (criterion 1).
2. T-4303 reads `flai stats --json` on the host and writes the weekly tables (criterion 2).
3. T-4304 judges each send-back out of the lane and each long review wait (criterion 3).
4. T-4305 recommends, files the follow-ups, and indexes the document (criterion 4, first part).
5. T-4306 asks the operator to choose, and records the choice (criterion 4, second part).

Topics: `acceptance` was added, since T-4304 judges the send-backs out of the state the acceptance leaves from.

Figures:

- Forecast: 1h, raised from `flai forecast`'s 30m (size 5). The story reads about eight weeks of six `flai stats` sections, judges each send-back and long wait story by story, files follow-ups, and asks the operator. Delivery is 2027-01-04T01:00Z, not `flai forecast`'s 2026-12-19T07:48Z: the story cannot start until two whole ISO weeks follow S-1013's acceptance. S-1013 is forecast for 2026-12-19T06:35Z, so the after weeks are 2026-W52 and 2026-W53, and the earliest start is Monday 2027-01-04.
- Cost of delay: no value yet. Neither S-1014 nor E-0041 has inputs, so `flai cod` cannot work one out. TH-1540 already asks the operator for an input on E-0041 and recommends `time_lost_per_cycle: 4h`, so no second question is asked here. Once the input is set, the value is written on the next plan.
