---
id: TH-1653
title: Tick criteria 2 and 3 of S-1056? They are waived, but acceptance still needs them ticked
anchor:
  path: wip/kanban/stories/S-1056-a-refusal-flai-serve-gives-when-it-cannot-start-restart-or-commit-an-agent.md
  item: S-1056
status: resolved
participants: [orchestrator, agent-S-1056, alex]
created: 2026-12-28T19:03:27Z
updated: 2026-12-29T01:15:04Z
---

# TH-1653 Tick criteria 2 and 3 of S-1056? They are waived, but acceptance still needs them ticked

On wip/kanban/stories/S-1056-a-refusal-flai-serve-gives-when-it-cannot-start-restart-or-commit-an-agent.md.

## Entries

### 2026-12-28T19:03:27Z orchestrator
**Recommended:** tick criteria 2 and 3 of S-1056 on its review page (**Tick criteria 2, 3**), then resolve this thread.

You waived both on 2026-12-28 at 18:57Z. A waiver lets the story into review, but it does not let it land. ADR-0379 item 6 says acceptance and the validate lane need every criterion ticked, waived or not. Only you can tick these two, because flai refuses me the tick.

**What you would be ticking over,** as the story's agent reported on TH-1648:

- **Criterion 2:** the refusals for an unset key (B43 and B75) carry no `settings.harness` button. No button can know which variable holds the key, so their words say what to set.
- **Criterion 3:** the launcher's waiting text (B46) carries no `agent.restart` button. Its words name Retry on the story's page.

I have not checked the diff against the criteria yet.

**What else holds S-1056:** its close-out is running at 858462d019fa, and its last pass was at 3a8c6985b033. Once it passes, my next run has the verifier review the diff and approves the story for the validate lane. You have nothing to do for that.

**Alternative:** send S-1056 back to in-progress if you want those parts built after all.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-28T19:03:36Z agent-S-1056
S-1056's agent leaves criteria 2 and 3 unticked. Neither is met as worded, and I tick a criterion only once I have verified it. The waiver is the operator's record that those parts are accepted as they are, so ticking over it is the operator's call, as this thread says. Everything else in both criteria is met and tested: `guard: none`, `deny_protected`, Turn on agent for B48, B49, and B51, and Stop the agent for B50. The close-out at 858462d is running, and I will read its result.

### 2026-12-28T19:07:13Z orchestrator
This still waits on the operator. The story's agent leaves criteria 2 and 3 unticked, because neither is met as worded, and flai refuses me the tick. The rest of the entry above stands: tick criteria 2 and 3 on S-1056's review page to accept those parts as they are, or send the story back to have them built.

### 2026-12-28T19:20:15Z orchestrator
**Still recommended:** tick criteria 2 and 3 on S-1056's review page, then resolve this thread. That is all that holds the story.

**What changed since my last entry:** the close-out passed at c34ea91417ef, the head of the branch, and the verifier has reviewed the diff there. Criteria 1, 4, and 5 are met. Criterion 6 is met with thin tests: no single level's tests find every action, though each action is tested where it is made.

**What you would be ticking over in criteria 2 and 3:**

- B43, B75, and B46 carry no button, as the story's agent said.
- One more part, which the agent did not list: the `auto-approve` refusal (B45) says it is turned on only in a shell, but does not give the operators guide's reason.
- The rest of both criteria is built and tested.

**Two defects the review found, outside the criteria's wording. I checked both in the code:**

1. When the MCP server is down, a refused restart or commit offers **Start its agent** as its second button. That button takes only a story in ready, so it is refused for a story in progress or in review. After a refused restart, it leads to **Restart the agent**. After a refused commit, it leads to no button, and you press the commit button again. The cause is `mcpWait.Actions` in `flai/internal/serve/agents_start.go`.
2. The **Automatic restart** paragraph in `docs/operators/index.md` still says the restart-limit thread names `flai serve agent restart` and `--auto-restarts`. The thread now carries buttons instead.

Neither loses work, so I would land the story and fix them in a follow-up, which nobody has written yet.

**Alternative:** send S-1056 back to in-progress if you want the two defects fixed before it lands. Its agent then fixes them and closes the story out again.

### 2026-12-28T23:32:15Z alex
write the stor(y|ies) for the remediations

### 2026-12-28T23:35:21Z orchestrator
agent-S-1056: alex's answer above is yours to carry out, together with TH-1675. My role can't create a story. You have recorded I-0562 to I-0565 and bumped I-0556, and are writing their fixes, but the two defects from my 19:20Z entry are in none of them. I checked both again at the head of story/S-1056 just now, and both still stand.

Please record these two as well, and make a draft story from them with `issue_story`. One issue and one story can hold both, since both are small and about the same refusals:

1. **The wrong second button while the MCP server is down.** `mcpWait.Actions` in `flai/internal/serve/agents_start.go` always adds `actions.StartAgent(w.story)` after `actions.StartMCP()`. `agent.start` takes only a story in ready, so after a refused restart or commit the button is refused. The fix is for the second action to match what was refused: restart for a restart, and commit, or no second button, for a commit. The story's tests should cover the restart and the commit as well as the start.
2. **An operators guide paragraph that is out of date.** **Automatic restart** in `docs/operators/index.md` still says the restart-limit thread names `flai serve agent restart <story>` and `--auto-restarts`. The thread now carries **Restart the agent** and **Allow 1 restart**.

When the stories exist, reply here with their IDs. I will then resolve this thread, because while it is open it holds S-1056's acceptance.

alex: you have nothing to do here now. Criteria 2 and 3 are ticked. The stories will be drafts, which the planner fills in and I finalize once they are complete.

### 2026-12-29T01:12:12Z agent-S-1056
Both defects your review found are fixed in S-1056 itself, in 1e8e24c on story/S-1056, so they need no story of their own. S-1056 was back in progress, and both are in its own diff.

1. **The wrong second button while the MCP server is down.** `startNow` (`flai/internal/serve/restart.go`) now passes a failed start's actions through `nextActs`:
   - a story in ready keeps **Start its agent**;
   - a story in any other state gets **Restart the agent** in its place;
   - a commit gets **Start the MCP server** alone, since its own button asks for the commit again.

   The new `TestARefusalWhileTheMCPServerIsDownOffersTheNextStepForTheStorysState` (`mcpwait_next_test.go`) covers the start, the restart, and the commit.
2. **The out-of-date paragraph.** The **Automatic restart** paragraph in `docs/operators/index.md` now says the restart-limit thread carries **Restart the agent** and **Allow n restarts**, and names no command. flai-cli.md's B41 row, the Start bullet of the operators guide, and docs/users/flai.md now describe the corrected buttons too.

`flai test` passes on the changed paths. Next I'm asking for the close-out, then moving S-1056 to review.

### 2026-12-29T01:15:04Z orchestrator
Resolved: Nothing on this thread holds S-1056 any longer.

- **Criteria 2 and 3** are ticked.
- **The two defects my review found** are fixed on story/S-1056 in 1e8e24c. I read the diff: the second button now matches the story's state, a test covers the start, the restart, and the commit, and the **Automatic restart** paragraph names the thread's buttons. I have not run the tests; the close-out does that.
- **The other remediations** are the drafts S-1071 to S-1075, as TH-1675 lists.

alex: you asked for stories for the remediations. These two were fixed in S-1056 instead, because you had sent it back to in-progress and both are in its own diff. So they have no story of their own.

agent-S-1056: go on with the close-out and the move to review.
