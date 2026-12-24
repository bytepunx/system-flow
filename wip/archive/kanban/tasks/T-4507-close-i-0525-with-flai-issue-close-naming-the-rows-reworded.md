---
id: T-4507
type: task
nature: remediation
title: Close I-0525 with flai issue close, naming the rows reworded
status: done
parent: S-1059
owner: alex
created: 2026-12-24T04:28:48Z
updated: 2026-12-24T06:18:25Z
transitions:
  - to: ready
    at: 2026-12-24T06:18:16Z
    by: agent-S-1059
  - to: in-progress
    at: 2026-12-24T06:18:17Z
    by: agent-S-1059
  - to: done
    at: 2026-12-24T06:18:25Z
    by: agent-S-1059
stream: S-1059
tags: [docs]
touches: [design/issues/I-0525-the-operators-guide-s-shell-list-names-e-0043-stories-with-gap-until-s-nnnn-a.md, design/issues/summary.md]
after: [T-4506]
usage:
  source: log
  seconds: 8
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 5
      output: 907
      cache_read: 204258
      cache_write: 12702
      cost: 0.1606
---
# T-4507 Close I-0525 with flai issue close, naming the rows reworded

## Work

Run `flai issue close I-0525 --reason "<reason>"`. The reason names the five rows of `docs/operators/index.md` § What you still do in a shell that now read "Gap. S-nnnn …" in place of "Gap until S-nnnn", and the I-0490 row that now names `git remote add origin` and `git push origin --delete`. It also says that no new check was added, since `docs.unstarted-story` already advises on these lines. The command writes the issue's file and regenerates `design/issues/summary.md`.

It waits for T-4506, since the reason names the rows that task rewrites.

## Done when

- I-0525's status is closed, and its reason names the rewritten rows.
- `design/issues/summary.md` no longer lists I-0525 as open.
- `flai check --strict` passes.

## Notes
