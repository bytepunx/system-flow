---
id: T-3833
type: task
nature: improvement
title: "Confine flai doc show and save the same way: resolveIn refuses a markdown path whose links lead out of the checkout"
status: done
parent: S-0903
owner: alex
created: 2026-12-09T05:05:12Z
updated: 2026-12-09T05:32:00Z
transitions:
  - to: ready
    at: 2026-12-09T05:22:25Z
    by: agent-S-0903
  - to: in-progress
    at: 2026-12-09T05:22:25Z
    by: agent-S-0903
  - to: done
    at: 2026-12-09T05:32:00Z
    by: agent-S-0903
stream: S-0903
tags: [flai, security]
touches: [flai/internal/docedit/docedit.go, flai/internal/docedit/docedit_test.go]
after: [T-3831]
usage:
  source: log
  seconds: 575
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 6
      output: 1052
      cache_read: 783693
      cache_write: 11364
      cost: 0.2687
---
# T-3833 Confine flai doc show and save the same way: resolveIn refuses a markdown path whose links lead out of the checkout

## Work

`resolveIn` in `flai/internal/docedit/docedit.go` has the cause I-0392 names for markdown. It confines the path by string prefix to the design, docs, and wip folders. It then takes the first root where `os.Stat` finds a regular file, which follows a link. So `flai doc show` and `flai doc save` read and save over a file outside the checkout through a link under those folders. The dashboard's `doc.get` already refuses such a link (`hostapi/docs.go`), but `doc.show` and `doc.save` run `flai doc`.

- Call T-3831's helper in `resolveIn` for the file found in each root. Refuse a link that leads out with an error naming the path, and never skip over it to the next root.
- A link that stays inside the checkout is still reached.

This task waits for T-3831, whose `confine.go` helper it calls.

## Done when

- `flai doc show` and `flai doc save` refuse a markdown file under the design, docs, or wip folder that is a link leading out of the checkout, and one under a linked folder that leads out of it, with a reason naming the path.
- A link that stays inside the checkout is still read and saved.
- `docedit_test.go` reproduces each case with `os.Symlink` in a temporary repository, and failed before the fix.
- `scripts/flai-test.sh` passes for `flai/internal/docedit`.

## Notes

Drafted by the planner: the same cause as I-0392 in the markdown path, found at `docedit/docedit.go` `resolveIn`, where `os.Stat` follows the link.
