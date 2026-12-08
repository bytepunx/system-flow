---
id: T-3785
type: task
nature: remediation
title: Say in CLAUDE.md and tooling.md's project additions that the flaiover dashboard is built and run by flai dashboard
status: done
parent: S-0892
owner: alex
created: 2026-12-08T09:05:16Z
updated: 2026-12-08T10:28:08Z
transitions:
  - to: ready
    at: 2026-12-08T10:22:52Z
    by: system-flow
  - to: in-progress
    at: 2026-12-08T10:22:52Z
    by: system-flow
  - to: done
    at: 2026-12-08T10:28:08Z
    by: agent-S-0892
stream: S-0892
tags: [docs]
touches: [CLAUDE.md, design/conventions/tooling.md]
usage:
  source: log
  seconds: 316
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 9
      output: 1667
      cache_read: 678143
      cache_write: 13689
      cost: 0.2556
---
# T-3785 Say in CLAUDE.md and tooling.md's project additions that the flaiover dashboard is built and run by flai dashboard

## Work

Every agent reads these two sentences at the start of every session, and both say the dashboard does not exist. Waits for no task: no other task touches these files.

- `CLAUDE.md`, About this repository: replace "Not started; see E-0003." in the `flaiover/` bullet with what is true: flaiover is built, released by `.github/workflows/release-flaiover.yml`, and run with `flai dashboard`.
- `design/conventions/tooling.md`, Project additions (below the marker only): replace "The dashboard does not exist yet (E-0003); until then `flai board` and `flai stats` are the views" with a sentence that says `flai dashboard` runs it, consistent with the baseline rule above the marker. Leave the baseline untouched.

`template/` has no copy of either sentence, so nothing changes there. Bump `tooling.md`'s `updated`.

## Done when

- Neither file says the dashboard is not started or does not exist.
- `design/conventions/tooling.md`'s baseline above the marker is unchanged, and the markdown lint passes on both files.

## Notes
