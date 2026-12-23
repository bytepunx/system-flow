---
id: S-1029
type: story
nature: improvement
title: When a story lands, flai rebases each open story it overlaps at once, and settles its conflicts without sending it back
status: backlog
owner: alex
created: 2026-12-23T03:29:31Z
updated: 2026-12-23T03:29:31Z
transitions: []
tags: []
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
draft: true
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

## Notes

Raised by authstar's operator on 2026-12-22, after an analysis of authstar's 36 rebase send-back threads since 2026-11-15. The operator's words: "this should have been happening all along, we should not push something we can detect and address down to the operator."

Related: S-0867 (rebase and resolve, automatic, escalates to an agent only on conflict), S-0792 and S-1010 (re-verify only when main's change overlaps the story), and S-1027/S-1028 (the merger on a rebase's conflicts). ADR-0394 choice 8 took the opposite path to save re-verifies. S-1010's narrowed trigger already keeps those few, so this story reuses it rather than reverting to rebasing on every main commit.

In authstar the `rebase-merge` host action is off (`flai serve actions`), so on 2026-12-22 the lane aborted the conflicted rebases instead of handing them to the merger. Turning it on would not have kept the stories out of in-progress, since ADR-0400 §5 still sends them back.
