---
id: T-4277
type: task
nature: feature
title: Run the rework section over this repository's history on the host, record the weekly baseline in the story's Notes, and accept the ADR
status: done
parent: S-1009
owner: alex
created: 2026-12-18T00:02:43Z
updated: 2026-12-18T19:24:08Z
transitions:
  - to: ready
    at: 2026-12-18T19:22:55Z
    by: agent-S-1009
  - to: in-progress
    at: 2026-12-18T19:23:09Z
    by: agent-S-1009
  - to: done
    at: 2026-12-18T19:24:08Z
    by: agent-S-1009
stream: S-1009
tags: [cli]
touches: [design/adrs/README.md, design/adrs/0396-flai-stats-reports-per-week-under-rework-the-revalidations-of-each-story.md]
after: [T-4276]
usage:
  source: log
  seconds: 59
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 829
      output: 13687
      cache_read: 3587514
      cache_write: 72666
      cost: 1.4376
---
# T-4277 Run the rework section over this repository's history on the host, record the weekly baseline in the story's Notes, and accept the ADR

## Work

Run `flai stats --json` in the main checkout on the host, where flai serve's journal is, with the flai this story built. Give `--since` a window that reaches back to 2026-11-20, in days counted from the day of the run, such as `--since 35d` on 2026-12-24, and read the weeks from 2026-11-20 to 2026-12-17.

- Compare `rework` with E-0041's Notes: about 232 jobs for 167 stories landed, 14 stories with three or more, and S-0940 with 6 revalidations on 2026-12-11.
- Record the weekly figures in S-1009's Notes as the baseline, under a heading of their own: landed, revalidations by who asked, per landed, sent back by cause, rework and job hours, and the repeated stories.
- Write where and why the figures differ from the epic's into T-4273's ADR, then accept it with `flai adr accept`.

A story's agent running in a container has neither the host's journal nor `~/.flai`. If this task cannot read the journal there, ask the operator on a thread on S-1009 to run the command on the host, naming it, and record what they send back.

Waits for T-4276: it needs the section read and printed whole.

## Done when

- S-1009's Notes hold the weekly baseline for 2026-11-20 to 2026-12-17.
- Each difference from E-0041's figures is explained in the ADR, and the ADR is accepted.
- Criterion 6 is ticked, or a thread to the operator explains why it could not be verified.

## Notes
