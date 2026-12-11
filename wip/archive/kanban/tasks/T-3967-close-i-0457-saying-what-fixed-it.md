---
id: T-3967
type: task
nature: remediation
title: Close I-0457 saying what fixed it
status: done
parent: S-0934
owner: alex
created: 2026-12-11T05:06:27Z
updated: 2026-12-11T06:42:48Z
transitions:
  - to: ready
    at: 2026-12-11T06:42:42Z
    by: agent-S-0934
  - to: in-progress
    at: 2026-12-11T06:42:42Z
    by: agent-S-0934
  - to: done
    at: 2026-12-11T06:42:48Z
    by: agent-S-0934
stream: S-0934
tags: [issues]
touches: [design/issues/I-0457-flai-kluster-env-and-flai-kluster-exec-give-a-story-s-agent-main-s-cluster-not.md, design/issues/summary.md]
after: [T-3965]
usage:
  source: log
  seconds: 6
  estimated: true
  priced_by: harness
  models: []
---
# T-3967 Close I-0457 saying what fixed it

## Work

Close the issue the story remediates, for criterion 2. In the story's worktree, run `flai issue close I-0457 --reason "<reason>"`. The reason says that `flai kluster env` and `exec` now build their variables from the cluster of the `kluster:` block at the namespace record's commit, through T-3964's call. It also names the test T-3965 added. `flai issue close` writes the issue file and regenerates `design/issues/summary.md`.

It waits for T-3965: the reason names the fix and its test, which exist only once that task is done.

## Done when

- I-0457's status is `closed`, with a reason that names the fix and its test.
- `design/issues/summary.md` no longer lists I-0457.
- `flai check --strict` passes.

## Notes
