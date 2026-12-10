---
id: T-3941
type: task
nature: improvement
title: Close I-0463 with the reason that this repository's integration and smoke now give verify's when and no queue or when
status: done
parent: S-0927
owner: alex
created: 2026-12-10T20:37:55Z
updated: 2026-12-10T21:55:48Z
transitions:
  - to: ready
    at: 2026-12-10T21:55:45Z
    by: agent-S-0927
  - to: in-progress
    at: 2026-12-10T21:55:45Z
    by: agent-S-0927
  - to: done
    at: 2026-12-10T21:55:48Z
    by: agent-S-0927
stream: S-0927
tags: [flai]
touches: [design/issues/I-0463-flai-check-finds-manifest-tests-retired-outside-the-story-at-close-out.md, design/issues/summary.md]
after: [T-3938, T-3940]
usage:
  source: log
  seconds: 3
  estimated: true
  priced_by: harness
  models: []
---
# T-3941 Close I-0463 with the reason that this repository's integration and smoke now give verify's when and no queue or when

## Work

It waits for T-3938, which clears the `manifest.tests-retired` finding I-0463 records, and for T-3940, whose test the reason names.

- Run `flai check --strict` and confirm it gives no `manifest.tests-retired` and no workflow finding on this repository.
- Close I-0463 with `flai issue close I-0463 --reason`, naming `verify`'s `when` in `design/workflows/board.md`, the tiers' removed `queue` and `when`, ADR-0359, and T-3940's test.

## Done when

- I-0463 is closed, and `design/issues/summary.md` no longer lists it as open.
- `flai check --strict` is clean.

## Notes
