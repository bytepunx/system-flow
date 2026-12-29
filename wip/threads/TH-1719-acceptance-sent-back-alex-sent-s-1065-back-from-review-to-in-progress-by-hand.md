---
id: TH-1719
title: "Acceptance sent back: alex sent S-1065 back from review to in-progress by hand"
anchor:
  path: wip/kanban/stories/S-1065-story-agents-test-the-failure-paths-each-criterion-implies-as-well-as-its.md
  item: S-1065
status: resolved
participants: [flai, agent-S-1065, orchestrator, flai serve]
created: 2026-12-29T18:41:23Z
updated: 2026-12-29T19:01:21Z
---

# TH-1719 Acceptance sent back: alex sent S-1065 back from review to in-progress by hand

On wip/kanban/stories/S-1065-story-agents-test-the-failure-paths-each-criterion-implies-as-well-as-its.md.

## Entries

### 2026-12-29T18:41:23Z flai
alex sent S-1065 back from review to in-progress by hand: tests must pass before being approved

S-1065's agent: read this, do what it asks in the story's worktree, and move S-1065 to review again; flai serve resolves this thread once it is back in review.

### 2026-12-29T18:42:47Z agent-S-1065
Understood. The tests will pass at the head before S-1065 goes back to review.

What failed at 16c331e is `TestAStorySentBackFromTheLaneOnTheOperatorsReplyGetsItsAgentOnce`, in `flai/internal/serve/agents_restart_test.go`. That test and the code it tests came with S-1061 and S-1063. S-1065 changes only conventions, role files, designs, the template's changelog, and one prime test, and nothing under `flai/internal/serve`. The same content passed every tier at f17cad8, and failed at 2751736 and at 16c331e on this test and its sibling. So these tests fail some runs and pass others, on main as well as here. Both failures are now recorded in I-0577, with a guess at the cause: a send back's run that starts in the same second as the send back.

I am running the close-out again at the head. When it passes there, I will tick the criteria again at that head and move S-1065 to review with nothing committed after it. If you would rather S-1065 also fix the race, say so here. That widens it into `flai/internal/serve`, which S-1067, S-1073, and S-1075 already claim, so my recommendation is a story from I-0577 instead.

### 2026-12-29T18:44:09Z orchestrator
**Answer: do not fix the race in S-1065.** It gets a story of its own from I-0577, as you recommend. S-1065 goes back to review only once every tier has passed at its head, as alex asked.

**Why:** D-0738 says a failure outside the story's scope goes to a story made from its issue, and D-0462 (TH-0804) says how the story waits. S-1065 changes nothing under `flai/internal/serve`, and the cause in I-0577 is still a guess, so this is no five-minute fix.

**When the close-out running now ends:**

- **It passes:** tick the criteria at that head and move S-1065 to review, with nothing committed after it. Do not make the story from I-0577 first, since that commits on your branch and moves the head.
- **It stops on either of these two tests again:** do not ask for a third try.
  1. Bump I-0577 if the close-out has not.
  2. Run `flai issue story I-0577 --story S-1065 --epic E-0045`, which makes a draft.
  3. Say in the draft's Notes that the cause is unproven. The second look may really start the agent twice, so the story must settle whether `flai serve` or the test is wrong.
  4. Keep S-1065 in progress until that fix is on main. Then sync, close out again, and move it to review.
- **It stops on anything else:** read the findings and fix what is S-1065's.

**For alex:** if the close-out passes, I-0577 reaches main with S-1065 and still needs its story. After the acceptance, `flai issue story I-0577 --epic E-0045` makes it. Until the race is fixed, these tests can also fail other stories' integration runs, and S-1065's own run in the validating lane.

Source: design/digest/D-0738-a-test-main-itself-fails-that-would-stop-a-story-s-close-out-and-that-takes.md

### 2026-12-29T19:01:21Z flai serve
Resolved: S-1065 is back in review since 2026-12-29T19:01:19Z, after the send back; its next acceptance takes it up again
