---
id: T-3924
type: task
nature: feature
title: "Settle the rebase onto S-0909's ci-pins rules: merge design/tech/ci.md and let ci-pins.sh check a root with no scripts folder"
status: done
parent: S-0905
owner: alex
created: 2026-12-09T21:14:38Z
updated: 2026-12-09T21:14:44Z
transitions:
  - to: ready
    at: 2026-12-09T21:14:40Z
    by: agent-S-0905
  - to: in-progress
    at: 2026-12-09T21:14:40Z
    by: agent-S-0905
  - to: done
    at: 2026-12-09T21:14:44Z
    by: agent-S-0905
stream: S-0905
tags: []
touches: [design/tech/ci.md, scripts/ci-pins.sh]
usage:
  source: log
  seconds: 4
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 8
      output: 3262
      cache_read: 629903
      cache_write: 16450
      cost: 0.3005
---
# T-3924 Settle the rebase onto S-0909's ci-pins rules: merge design/tech/ci.md and let ci-pins.sh check a root with no scripts folder

## Work

S-0909's acceptance sent S-0905 back (TH-1432): the rebase stopped on `design/tech/ci.md`, where both stories rewrote the `ci-pins.sh` pin item and the `release-flai.yml` and `vulnerability-scan.yml` rows. Keep both sides' rules and rows. After the rebase, `scripts/ci-pins-release-key-test.sh` (S-0909) failed: its fixture copies only the workflows and `.goreleaser.yaml`, so S-0905's script rule's `find scripts` failed under `set -e` before `ci-pins.sh` printed any finding. Guard the rule so a root with no `scripts/` folder has nothing to check.

## Done when

- `design/tech/ci.md` holds both stories' rules, tests, and rows, with no conflict marker.
- `scripts/ci-pins.sh`, `scripts/ci-pins-test.sh`, and `scripts/ci-pins-release-key-test.sh` all pass.

## Notes
