---
id: TH-1674
title: "S-1061 criterion 5 is not met: no test starts the agent after a reply on a story in the validating lane"
anchor:
  path: wip/kanban/stories/S-1061-the-operator-s-reply-on-a-thread-on-a-story-in-review-sends-the-story-back-to.md
  item: S-1061
status: open
participants: [orchestrator]
created: 2026-12-28T21:49:43Z
updated: 2026-12-28T21:49:43Z
---

# TH-1674 S-1061 criterion 5 is not met: no test starts the agent after a reply on a story in the validating lane

On wip/kanban/stories/S-1061-the-operator-s-reply-on-a-thread-on-a-story-in-review-sends-the-story-back-to.md.

## Entries

### 2026-12-28T21:49:43Z orchestrator
**Recommended:** send S-1061 back to its agent for the test below. I have not enqueued it.

```sh
flai move S-1061 in-progress --reason "criterion 5: add the tests the orchestrator's finding thread names"
```

A reply here does not send it back yet, since that is what this story adds. If you would rather take the gap as it is, say so here and resolve this thread, and I will enqueue the story.

## What holds

- The close-out passed at the branch's head, `c5f3ab35dab15aca62fee79205cd2f047610ec5e`.
- The verifier matched criteria 1, 2, 3, 4, and 6 to the diff there.
- I found no fault in how a reply in the lane is handled. What is missing is its test.

## What the story's agent is to change

1. **Needed for criterion 5.** It asks for a test that a reply on a story in review "sends it back and starts its agent", and that a reply on a story in validate "does the same".
   - `TestTheOperatorsReplyOnATaskOfAStoryInTheLaneSendsItBack` in `flai/internal/serve/thread_sendback_test.go` calls only `sendBackOnReplies`, so it stops at the send-back.
   - Every test in `flai/internal/serve/agents_restart_test.go` that starts an agent on a reply starts from `review`.
   - Have the lane test, or one beside it, run `look` with the agent on. It should check that the story's agent runs once with `SentBack` naming the thread, and is told that the story waited in the lane.
2. **Worth fixing in the same pass.** `TestAReplySendBackStartsNothingWhileTheAgentIsOffAndLogsIt` checks the log only by calling `noteReplySentBackOff` itself. If `look` stopped calling it, the test would still pass. Check that `look` alone logs the line once.

## Remarks, not reasons to hold the story

- `OperatorReplies` in `flai/internal/threads/threads.go` counts a thread's first entry too. A thread the operator opens on a story in review therefore also sends it back. The guides speak only of replies, so they should say this if it is meant.
- A reply held because the story is blocked is not found again if the story moves from review into the lane before the block is lifted, though flai's note on the thread promises the send-back.
