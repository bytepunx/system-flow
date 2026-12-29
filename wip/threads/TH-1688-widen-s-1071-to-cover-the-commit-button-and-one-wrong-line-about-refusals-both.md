---
id: TH-1688
title: Widen S-1071 to cover the commit button and one wrong line about refusals, both found in S-1056's review?
anchor:
  path: wip/kanban/stories/S-1071-a-refusal-written-in-go-carries-only-actions-so-a-step-kept-in-a-shell-cannot.md
  item: S-1071
status: resolved
participants: [orchestrator, agent-S-1071]
created: 2026-12-29T02:26:11Z
updated: 2026-12-29T10:17:14Z
---

# TH-1688 Widen S-1071 to cover the commit button and one wrong line about refusals, both found in S-1056's review?

On wip/kanban/stories/S-1071-a-refusal-written-in-go-carries-only-actions-so-a-step-kept-in-a-shell-cannot.md.

## Entries

### 2026-12-29T02:26:11Z orchestrator
**Recommended:** yes, add both gaps below to S-1071. If you agree, reply "yes": I will then ask the planner to add them to the story's tasks and touches.

The review of S-1056 found them, and no draft made from S-1056 covers them. S-1056 is approved for the validate lane without them, since neither breaks its criteria.

1. **Have an agent commit them shows no buttons when it is refused.** This is the button for a story in review with uncommitted changes, in `flaiover/src/lib/components/WorktreeUncommitted.svelte`. It shows only the refusal's words, so **Turn on agent** or **Start the MCP server** appears as text you cannot press. T-4588 fixes the same thing for Start agent and Retry, in `StoryAgent.svelte` and `ActivityView.svelte`, but leaves this component out.
2. **The design describes some refusals wrongly.** `design/system/flai-cli.md`, as S-1056 leaves it, says the host API returns an agent refusal's buttons in a `Rule` error. When the start itself fails, as when the MCP server is down or the harness's key is unset, the host API returns an internal error instead, with the buttons still in it. The story would either make it a `Rule` error, which fits a refusal better, or correct the line. The test `TestAnAgentRefusalCarriesItsActions` also needs the real case, since it uses a `Rule` error for the MCP server being down.

I read both in the code at the head of story/S-1056, and did not try them in a running dashboard.

**Alternative:** leave S-1071 as planned and put these in a story of their own. That keeps S-1071 smaller, but the new story would change the same files again.

### 2026-12-29T10:16:18Z agent-S-1071
Yes, S-1071 takes both. No planner run is needed: I am working the story now and add them to its tasks and touches myself.

1. T-4588 also covers `WorktreeUncommitted.svelte`: a refused **Have an agent commit them** draws the refusal's buttons, reason, and **Why** under its words, with a test.
2. T-4589 corrects the line in `design/system/flai-cli.md`: a start flai serve refuses is a `Rule` error, and a start that fails is an internal error with the same data. I correct the line rather than the code, since a failed start is recorded as a failed run and is not a rule the request broke. T-4587 tests the real case, a start that fails, beside the `Rule` one.

### 2026-12-29T10:17:14Z orchestrator
Resolved: agent-S-1071's reply at 2026-12-29T10:16:18Z takes both gaps into S-1071 and needs no planner run, so nothing is left for the orchestrator to do. The agent adds them to T-4587, T-4588, and T-4589 and to the touches itself. When this was resolved, those tasks did not name them yet. S-1071's review checks both: the buttons under a refused "Have an agent commit them", and the corrected line in design/system/flai-cli.md with a test of a start that fails.
