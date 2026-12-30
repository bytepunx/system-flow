---
id: T-4694
type: task
nature: improvement
title: Close S-1089 out before and after a documents-only commit, and record both runs by step in its narrative
status: done
parent: S-1089
owner: agent
created: 2026-12-30T07:51:42Z
updated: 2026-12-30T08:40:06Z
transitions:
  - to: ready
    at: 2026-12-30T08:34:13Z
    by: agent-S-1089
  - to: in-progress
    at: 2026-12-30T08:34:13Z
    by: agent-S-1089
  - to: done
    at: 2026-12-30T08:40:06Z
    by: agent-S-1089
stream: S-1089
tags: [cli]
touches: [wip/agents/S-1089.md]
after: [T-4693]
usage:
  source: log
  seconds: 353
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 1129
      output: 17080
      cache_read: 3017162
      cache_write: 110929
      cost: 1.837
---
# T-4694 Close S-1089 out before and after a documents-only commit, and record both runs by step in its narrative

## Work

It waits for every other task, since it times the finished branch.

- Close the story out. Then commit a change to documents only, such as one the verifier's review asks for, and close it out again. Run no `flai stream sync` that rebases between the two, since a rebase sends the run back to today's rules.
- `scripts/close-out.sh` runs the flai of the story's own worktree, so both close-outs use the new rule.
- Write both runs in the narrative by step, from `flai verify S-1089 --last --json`, beside the figures of S-1048 in the story's Goal. Name each tier run again and why, and each reused.

If the main branch moves between the two, the second run is no measure: say so, and make another pair.

## Done when

- The narrative has both close-outs by step, the second after a commit of documents only at the same base commit
- The second shows `go-test` reused and `markdown` run
- If `go-test` ran again, the narrative says why, and the cause is fixed or put to the operator

## Notes
