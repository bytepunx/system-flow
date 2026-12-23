---
id: S-1029
type: story
nature: improvement
title: When a story lands, flai rebases each open story it overlaps at once, and settles its conflicts without sending it back
status: ready
owner: alex
created: 2026-12-23T03:29:31Z
updated: 2026-12-23T03:39:23Z
transitions:
  - to: ready
    at: 2026-12-23T03:39:16Z
    by: orchestrator
tags: [cli, template]
topics: [workflow, acceptance, merge-queue, template]
touches: [design/adrs/0401-when-a-story-lands-flai-rebases-each-open-story-it-overlaps-at-once.md, design/adrs/README.md, flai/internal/workflow/review.go, flai/internal/workflow/review_test.go, flai/internal/serve/autoresolve.go, flai/internal/serve/autoresolve_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/merger.go, flai/internal/serve/merger_test.go, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/eligible_test.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/kinds.go, flai/internal/serve/kinds_test.go, flai/internal/serve/landsync.go, flai/internal/serve/landsync_test.go, flai/internal/serve/serve.go, flai/internal/itemedit/notice.go, flai/internal/itemedit/notice_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/lane_land.go, flai/internal/serve/lane_land_test.go, flai/cmd/accept.go, flai/cmd/accept_conflict_test.go, flai/internal/serve/landrebase_test.go, design/system/workflow.md, design/system/flai-cli.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, template/CHANGELOG.md, docs/operators/runbooks/change-the-board.md, docs/operators/index.md, docs/users/flai.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 83
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 32
          output: 218
          cache_read: 864300
          cache_write: 168870
          cost: 0.3861
cost_of_delay:
  inputs:
    time_lost_per_cycle: 2h
    by: orchestrator
    at: 2026-12-23T03:32:24Z
  value: 300
  by: planner-S-1029
  at: 2026-12-23T03:37:46Z
forecast:
  duration: 5h
  delivery: 2026-12-23T10:14:00Z
  basis: "Its own forecast of 5h; 1st in the pull order with an in-progress limit of 2, behind S-1014."
  by: flai
  at: 2026-12-23T03:39:23Z
finalized:
  by: orchestrator
  at: 2026-12-23T03:38:34Z
---
# S-1029 When a story lands, flai rebases each open story it overlaps at once, and settles its conflicts without sending it back

## Goal

When a story lands on main, flai brings every other open story that the landing overlaps up to date at once, by itself: it rebases each one's branch and settles what the rebase can. A story should never reach the validating lane, or acceptance, already behind a change flai saw land. It should never be sent back to in-progress for a conflict flai detected hours earlier, or leave the operator to notice and push it along.

Today flai detects the overlap and does nothing with it. [ADR-0394](../../../design/adrs/0394-a-validating-lane-a-state-of-the-waiting-kind-after-review-with-a-wip-limit-of.md) choice 8(a) says stories waiting in review are "never rebased or re-verified before their turn", and `lookBehind` (`flai/internal/serve/autoresolve.go`) skips them. The `overlapped` notice reaches the story, but its agent is told to do nothing with it. So the lane's entry rebase is the first rebase. With a lane limit of 1, every landing invalidates the stories queued in review behind it, and N stories that touch the same lines cost up to N−1 send-backs, each with a fresh close-out and cluster deploy.

Seen in authstar on 2026-12-22, the day it took up the validating lane. Its E-0008 client stories each added a language at the same places in `ci.yml`, `scripts/test.sh`, `system-flow.yaml`, and two docs. flai reported the overlap ahead of time: `wip.overlap` at S-0135's close-out, then "story/S-0135 conflicts with story/S-0136 (in review) … see MS-0214" in S-0135's own lane job. When S-0135 landed at 11:16:26, S-0136 entered validate in the same second. Its rebase stopped on five paths, flai aborted it, and S-0136 went back to in-progress (authstar TH-0294). S-0134 had met the same over S-0133 an hour before (TH-0293), and S-0145 met it over S-0114 later (TH-0298). In each case the conflict was additive: keep both sides' lines. Authstar recorded it as its I-0125, now at count 3.

## Acceptance criteria
- [ ] When a story lands on main, through the lane or `flai accept`, flai serve rebases, at once, each story in review or any other waiting state before the lane whose branch changes a path the landing changed. Stories already in the lane are covered too. It judges overlap with the shared function `lookBehind` and the acceptance gate use (S-1010, ADR-0303), and it asks once per main head.
- [ ] A rebase that settles cleanly leaves the story where it is, in its state and its place in the lane's order. Its close-out runs again only where S-1010's rule says main brought in something its verify must cover; otherwise its last verify carries over. No thread is opened and nothing is asked of the operator.
- [ ] A rebase that stops on conflicts goes to the merger in the story's worktree (ADR-0400) while the story stays in review. While the merger cannot run, it goes to the story's agent, started by flai serve on a thread of the story's own, again without moving the story to in-progress. The story is held from entering the lane until the merge or the agent's fix is done and its close-out has passed. It is never sent back to in-progress, and never put to the operator, for a conflict alone.
- [ ] An in-progress story that the landing overlaps is synced at once when its worktree is clean and no job runs in it; otherwise at its agent's next `task_done` or `flai stream sync`. Its agent is told what landed and what the sync did.
- [ ] The lane's entry rebase then finds the story current in the normal case. When main has moved again since, the lane's existing restart rule applies. The lane's own send-back on a conflict stays only as the fallback for a conflict the merger and the agent both could not settle.
- [ ] A test in `flai/internal/serve` reproduces authstar's case: two stories in review add lines at the same place in a shared file, and the first lands. The second is rebased while in review, its conflict goes to the merger or its agent, it never moves to in-progress, and it enters the lane already rebased over the first.
- [ ] A new ADR supersedes ADR-0394 choice 8(a) with this behaviour, and amends ADR-0400 §5's lane row. `design/system/workflow.md`, `design/system/flai-cli.md`, `work-management.md`'s rule on the `overlapped` notice, and the operators guide say what flai now does when a story lands.

## Tasks
- T-4369 Write the ADR: a landing rebases each open story it overlaps, and a conflict stays with the story where it waits
- T-4370 flai serve asks for the rebase of each story waiting before the lane that a landing overlaps, once per main head
- T-4371 A conflicted rebase of a story in review goes to the merger with the story kept in review, and the lane holds the story until it is settled
- T-4372 flai serve syncs each in-progress story a landing overlaps when its worktree is clean and idle, and tells its agent what landed and what the sync did
- T-4373 While the merger cannot run, flai serve starts the story's agent on a thread of its own for a conflicted rebase, with the story kept in review
- T-4374 The lane's entry rebase hands a conflict to the merger or the story's agent, and sends the story back only when neither can settle it
- T-4375 A real-git test in flai/internal/serve reproduces authstar's two stories in review that add lines at the same place
- T-4376 The design, the convention, the template, and the operators guide say what flai does to each open story when a story lands

## Notes

Raised by authstar's operator on 2026-12-22, after an analysis of authstar's 36 rebase send-back threads since 2026-11-15. The operator's words: "this should have been happening all along, we should not push something we can detect and address down to the operator."

Related: S-0867 (rebase and resolve, automatic, escalates to an agent only on conflict), S-0792 and S-1010 (re-verify only when main's change overlaps the story), and S-1027/S-1028 (the merger on a rebase's conflicts). ADR-0394 choice 8 took the opposite path to save re-verifies. S-1010's narrowed trigger already keeps those few, so this story reuses it rather than reverting to rebasing on every main commit.

In authstar the `rebase-merge` host action is off (`flai serve actions`), so on 2026-12-22 the lane aborted the conflicted rebases instead of handing them to the merger. Turning it on would not have kept the stories out of in-progress, since ADR-0400 §5 still sends them back.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `design/adrs/0401-…md`, `design/adrs/README.md` | Criterion 7. 0401 is the next free number today. The file name is a prediction, and `flai task done` narrows the touch to the file written. |
| `flai/internal/serve/autoresolve.go` and its test, `flai/internal/workflow/review.go` and its test | Criterion 1 and the goal. Layout: `lookBehind` takes its candidates from `AwaitsAcceptance`, so with the lane only the lane's state is asked. `AwaitsApproval` in `review.go` names review. |
| `flai/internal/serve/resolvejob.go` and its test | Criteria 2 and 3. Co-change with `autoresolve.go`. Layout: `handToMerger` and `settle` send back today, even when the merger has the conflict. |
| `flai/internal/serve/merger.go` and its test | Criterion 3. Layout: `lookRebases` starts the merger on a story's rebase merge. |
| `flai/internal/mergequeue/eligible.go` and its test | Criterion 3: the hold from the lane. Layout: `ComputeWith` holds the eligibility reasons the lane reads. |
| `flai/internal/serve/agents_restart.go`, `kinds.go`, and their tests | Criterion 3's fallback. Layout: every send-back start gates on `isActive`, so none starts an agent for a story in review. |
| `flai/internal/serve/landsync.go` and its test (new), `flai/internal/serve/serve.go`, `flai/internal/itemedit/notice.go` and its test | Criterion 4. Layout: no flai serve code syncs a story in progress today. The `overlapped` notice is written by `RecordOverlap` in `notice.go`. |
| `flai/internal/serve/statejob.go`, `lane_land.go`, `flai/cmd/accept.go`, and their tests | Criterion 5. Co-change with `resolvejob.go` and `accept_overlap.go`. Layout: `runRebase` and `settle` in `statejob.go`, and `flai accept --lane`'s own conflict send-back. |
| `flai/internal/serve/landrebase_test.go` (new) | Criterion 6, following the real-git helpers in `resolvejob_test.go` and `flai/cmd/accept_conflict_test.go`. |
| `design/system/workflow.md`, `design/system/flai-cli.md`, `design/conventions/work-management.md`, `docs/operators/runbooks/change-the-board.md`, `docs/operators/index.md` | Criterion 7 and design. |
| `template/root/design/conventions/work-management.md`, `template/CHANGELOG.md` | Design: a convention change lands in the template in the same story, with its changelog line (co-change 11%). |
| `docs/users/flai.md` | Co-change, 43%: the user guide describes what flai serve does to a story in review. |

No folder touch. No `after`: S-1010, S-1011, S-1012, S-1027, and S-1028, whose output this story builds on, are all done.

Figures:

- Forecast 5h, raised from `flai forecast`'s 1h17m. Its rate is the median over 242 improvement stories, while this one is as wide as S-1027 (4.7h of agent time) and S-1012 (5.5h). Each had an ADR, changes to flai serve's jobs, real-git tests, and design docs. Delivery is moved out by the same 3h43m.
- Cost of delay 300 USD a week, from `flai cod`. The input is `time_lost_per_cycle: 2h`, at the project's 150 USD an hour and a 168h cycle. The orchestrator set it on TH-1578, as the planner recommended: about six authstar send-backs a week at about 20 minutes each. The value stands as worked out.
