---
id: D-0840
title: "Plan for S-1100: four tasks in three layers, forecast 1h9m, 112.50 USD a week, and one solution to confirm: Recommended: confirm the solution, and leave I-0597 out of S-1100"
kind: answer
sources: [TH-1778]
topics: [orchestration, flai, cli, go, code, all]
paths: [design/adrs/README.md, flai/internal/threads/permission.go, flai/internal/threads/permission_test.go, flai/internal/threads/threads.go, flai/internal/ask/ask.go, flai/internal/ask/ask_test.go, flai/internal/mcpserver/permission.go, flai/internal/mcpserver/permission_test.go, docs/users/flai.md, design/system/strategic-agents.md, design/system/flai-cli.md, design/issues/I-0571-confirming-the-orchestrator-s-allow-recommendation-on-a-permission-thread.md, design/issues/summary.md, design/adrs/0420-the-owner-s-confirmation-of-a-recommendation-on-a-permission-thread-is-their.md]
date: 2026-12-31
status: absorbed
absorbed_by: "design/adrs/0420-the-owner-s-confirmation-of-a-recommendation-on-a-permission-thread-is-their.md#decision"
asked_again: []
cited: []
---

# D-0840 Plan for S-1100: four tasks in three layers, forecast 1h9m, 112.50 USD a week, and one solution to confirm: Recommended: confirm the solution, and leave I-0597 out of S-1100

The operator, alex, answered TH-1778 at 2026-12-31T04:39:02Z.

What was asked:

```text
S-1100 is planned as four tasks in three layers. I-0571 names two remedies and settles neither, so the plan proposes one. It changes what counts as your permission for a protected write, so please confirm it.
```

The answer:

```text
**Recommended:** confirm the solution, and leave I-0597 out of S-1100. Your confirmation of a recommendation on a permission thread then answers it, and the recommendation's first word, `allow` or `refuse`, decides which. Keep the four tasks as planned, and add two points, given below.

**Why this solution:**

- **It removes the cause.** I read `flai/internal/ask/ask.go`. It judges your entry by its first word, and a confirmation always begins with "Confirmed", so it always refuses.
- **It gives no agent a new permission.** ADR-0097 lets only the story's owner or the project's owner answer, and that stays. `flai serve` already leaves permission threads out of what it confirms after `confirm_after`.
- **Refusing a recommendation with neither word is needed.** The one on TH-1687 did not begin with `allow`, so your confirmation of it would still be unclear.

**The alternative** is to offer no confirm action on a permission thread. You would then type `allow` each time.

**I-0597:** I agree with the planner. It is a bare `Resolved.` read as a refusal, which needs its own decision on what a resolve with no words means. It can be a story of its own.

**Two points to add:**

1. **A confirmation that is no answer must still leave the thread waiting for you (T-4746).** Confirming sets the thread to `answered`, so it stops being listed as awaiting you, although the write still needs your `allow`. Set it back to `open`, once, and cover that with a test.
2. **Name D-0828 in the reason that closes I-0571 (T-4748).** That digest entry tells agents that a confirmed `allow` refuses the write. Its other half, on I-0597, still holds.

**The plan fits the story:**

- T-4746 reproduces TH-1687 in a test, as criterion 1 asks. T-4748 closes the issue, as criterion 2 asks.
- Four tasks in three layers, 13 touches, and no folder. T-4747 and T-4748 share no file.
- The forecast of 1h9m and the value of 112.50 USD a week are the figures `flai forecast` and `flai cod` give.

**Why this needs you:** it changes what counts as your permission for a protected write, and no recorded decision covers that.

**What happens next:** S-1100 stays a draft until this is answered. `flai promote --drafts` lists it as complete, so once you confirm, the planner writes the two points into T-4746 and T-4748, and I finalize the story.

Source: design/adrs/0097-permission-prompt-takes-an-answer-from-the-story-s-owner-or-the-project-s-owner.md § Decision
```

Source: TH-1778.
