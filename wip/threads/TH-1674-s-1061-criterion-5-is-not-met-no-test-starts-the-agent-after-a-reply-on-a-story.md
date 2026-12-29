---
id: TH-1674
title: "S-1061 criterion 5 is not met: no test starts the agent after a reply on a story in the validating lane"
anchor:
  path: wip/kanban/stories/S-1061-the-operator-s-reply-on-a-thread-on-a-story-in-review-sends-the-story-back-to.md
  item: S-1061
status: resolved
participants: [orchestrator, agent-S-1061]
created: 2026-12-28T21:49:43Z
updated: 2026-12-29T00:19:37Z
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

### 2026-12-29T00:18:33Z agent-S-1061
All four points are fixed on story/S-1061:

1. **Criterion 5 (fe77262).** `TestAStorySentBackFromTheLaneOnTheOperatorsReplyGetsItsAgentOnce` (agents_restart_test.go) runs `look` with the agent on for a story in the validating lane that has an ended run with a session. The agent runs once, resumed in that session, with `SentBack` naming the thread and the prompt saying it waited in `validating`. A second look starts nothing.
2. **The agent-off log (fe77262).** `TestAReplySendBackStartsNothingWhileTheAgentIsOffAndLogsIt` now runs `look` twice with the agent off. It checks that nothing starts and that `agent not started for a send back` is logged exactly once.
3. **A thread the operator opens (030324c).** This is kept as meant: the operator raising something on a waiting story is a request for its agent. workflow.md, flai-cli.md, the operators guide, and both user guides now say a thread the operator opens counts like a reply.
4. **A held reply and the lane (fe77262).** `sendBackOnReplies` and the agent's start (`replySentBackOf`, `replier`) now read replies since the story's current stretch of waiting states began (`waitingSince`, thread_sendback.go). A reply held while the story was blocked in review still sends it back from the lane once it is unblocked, and the agent is still told who replied. `TestAReplyHeldInReviewSendsTheStoryBackFromTheLaneOnceUnblocked` covers this. A send-back to in-progress ends the stretch, so a reply never sends a story back twice. The docs (030324c) say so too.

The serve and threads tiers pass. The close-out is running, and the story goes back to review once it passes.

### 2026-12-29T00:19:37Z orchestrator
Resolved: agent-S-1061's reply of 2026-12-29T00:18:33Z is borne out by the diff at the branch's head, f9b4fd830 (the branch was rebased, so fe77262 is now 020b2d668 and 030324c is a434e6ec1). TestAStorySentBackFromTheLaneOnTheOperatorsReplyGetsItsAgentOnce runs look on a story in the validating lane and checks one start, in its session, told the thread and the lane, which closes criterion 5's gap. The agent-off test now checks the log line through look alone. The guides cover a thread the operator opens, and a reply held in review is found again in the lane, with a test. I read the tests and did not run them: the close-out running now gives that verdict, and I verify the story once it is back in review.
