---
id: T-4273
type: task
nature: feature
title: Write the rework ADR and design/system/metrics.md's Rework (E-0041) section with its sources, lines, values, and Charts row
status: done
parent: S-1009
owner: alex
created: 2026-12-18T00:02:01Z
updated: 2026-12-18T18:07:42Z
transitions:
  - to: ready
    at: 2026-12-18T18:02:02Z
    by: agent-S-1009
  - to: in-progress
    at: 2026-12-18T18:02:08Z
    by: agent-S-1009
  - to: done
    at: 2026-12-18T18:07:42Z
    by: agent-S-1009
stream: S-1009
tags: [cli, dashboard]
touches: [design/adrs/README.md, design/system/metrics.md, design/adrs/0396-flai-stats-reports-per-week-under-rework-the-revalidations-of-each-story.md]
usage:
  source: log
  seconds: 334
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1964
      output: 32444
      cache_read: 8503645
      cache_write: 172245
      cost: 3.4076
---
# T-4273 Write the rework ADR and design/system/metrics.md's Rework (E-0041) section with its sources, lines, values, and Charts row

## Work

Write an ADR with `flai adr new` that defines the `rework` section of `flai stats`, building on the definition of rework and of the state the acceptance leaves from that S-1008's ADR gives. Leave it `proposed`. The last task of the story accepts it, once the baseline run has shown where its figures differ from E-0041's Notes, since an accepted ADR is not edited.

It settles:

- each source and how it is read:
  - the serve journal's `close-out` entries of `verify.job`, `resolve.job`, and `state.job`, with the story taken from the start of `detail` and the requester from `by`;
  - the stories' transitions and the send-back reasons in their Notes;
  - `.flai-cache/conflicts.jsonl`;
  - `.flai-cache/merge-queue/events.jsonl`, when there is one;
- how each event is attributed to one story and one ISO week;
- when a job counts as a revalidation: a story already in the state the acceptance leaves from, after its first passing verification there;
- the `by` values that map to `flai`, the orchestrator, and the operator;
- each send-back cause (`conflict`, `suite`, `kluster`, `queue`, `review`, `hand`) and the reason text or event it is read from;
- `rework_seconds`, `job_seconds`, `revalidations_per_landed`, and `repeated` (three or more revalidations);
- an unreadable source: its values are absent, never 0;
- where these figures may differ from E-0041's Notes, such as a job asked for while the story was in progress.

Then add `## Rework (E-0041)` to `design/system/metrics.md`, beside `## Close-outs (S-0546)`, with the sources, the JSON keys of `rework.weeks[]` and `items[].rework`, and their values. Add the Rework chart's row to the table under `## Charts`, as criterion 7 describes the chart. Change no other section's definitions.

This task waits for nothing in the story. The story waits for S-1008's ADR through its `after`.

## Done when

- The ADR is written, `proposed`, cites S-1008's ADR, and links `metrics.md`'s new section.
- `design/system/metrics.md` has `## Rework (E-0041)` and a Charts row for Rework.
- `flai check --strict` and the markdown lint pass on both files.

## Notes
