---
id: T-4369
type: task
nature: improvement
title: "Write the ADR: a landing rebases each open story it overlaps, and a conflict stays with the story where it waits"
status: done
parent: S-1029
owner: alex
created: 2026-12-23T03:38:08Z
updated: 2026-12-23T03:48:59Z
transitions:
  - to: ready
    at: 2026-12-23T03:43:53Z
    by: agent-S-1029
  - to: in-progress
    at: 2026-12-23T03:43:53Z
    by: agent-S-1029
  - to: done
    at: 2026-12-23T03:48:58Z
    by: agent-S-1029
stream: S-1029
tags: [cli]
touches: [design/adrs/README.md, design/adrs/0401-when-main-s-head-moves-flai-serve-rebases-each-story-waiting-before-the.md]
usage:
  source: log
  seconds: 305
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 115
      output: 12815
      cache_read: 2741742
      cache_write: 99358
      cost: 1.3391
---
# T-4369 Write the ADR: a landing rebases each open story it overlaps, and a conflict stays with the story where it waits

## Work

Write the ADR with `flai adr new`, at the next free number (0401 when this was planned), and accept it. It settles what the code tasks build, so it comes first and waits for nothing.

- It refines ADR-0394, ADR-0395, ADR-0400, and ADR-0313, and replaces ADR-0394 choice 8(a): stories that wait in review, or in any waiting state before the lane, are rebased when a landing overlaps them. Do not set `superseded_by` on ADR-0394 or ADR-0400, since only one choice and one row change. Say in the new ADR which parts it replaces.
- The trigger. A landing is any move of main's head, whether through the lane, `flai accept`, or the merge queue. flai serve judges each open story against it with the gate's own function (`verify.BehindMainWhen`, S-1010), once per main head, as `lookBehind` does now. Say whether "a path the landing changed" means the gate's overlap or any path the branch changes. The story's criterion 1 asks for the gate's function.
- A clean rebase leaves the story in its state, with its approval and its place in the lane's order. Its close-out runs again only for the tiers main's paths select (ADR-0330, ADR-0156).
- A conflicted rebase of a story in review. While the merger can run, it is recorded as the story's rebase merge, and the story stays in review. While it cannot, the story's agent is started on a thread of the story's own, with the story still in review. Say how the merge continues once every file is approved, and who runs the close-out after it. Say what holds the story from the lane meanwhile: an eligibility reason.
- The lane's entry rebase. Say where a conflict goes when the merger or the agent can take it: back to review with the merge recorded, not to in-progress. The send-back stays only as the fallback when neither can settle it. Amend ADR-0400 §5's lane row and its rebase-and-resolve row.
- An in-progress story. flai serve syncs it at once when its worktree is clean and no job runs in it. Otherwise its next `task_done` or `flai stream sync` does it. The `overlapped` notice tells its agent what landed and what the sync did.
- What an agent does with the `overlapped` notice on a story in review now, replacing ADR-0394 choice 8's last paragraph.

## Done when

- The ADR is accepted under `design/adrs/`, its row is in `design/adrs/README.md`, and it names each part of ADR-0394 and ADR-0400 it replaces or amends.
- It decides every point above, so that the code tasks need no further decision.
- `flai check --strict` passes.

## Notes

Drafted by planner-S-1029. The file name in the touches is a prediction; `flai task done` narrows it to the file written.
