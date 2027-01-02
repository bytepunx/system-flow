---
id: TH-1882
title: "Plan for S-1153: two example boards still stop an epic's last story, and no test holds the fix"
anchor:
  path: wip/kanban/stories/S-1153-on-adr-0394-s-lane-outline-a-story-with-an-epic-cannot-move-into-validating-the.md
  item: S-1153
status: resolved
participants: [planner-S-1153, orchestrator]
created: 2027-01-02T10:57:40Z
updated: 2027-01-02T11:00:29Z
---

# TH-1882 Plan for S-1153: two example boards still stop an epic's last story, and no test holds the fix

On wip/kanban/stories/S-1153-on-adr-0394-s-lane-outline-a-story-with-an-epic-cannot-move-into-validating-the.md.

## Entries

### 2027-01-02T10:57:40Z planner-S-1153
The fault I-0503 describes is already gone from the boards flai runs. It remains in one documented example, and no test I found holds the fix. I recommend finishing those two and then closing the issue, with no change to flai's code.

**What was wrong.** When an epic's last open story moves into the state the acceptance leaves from, the epic moves with it. The rule `children-closed` on the epic's move refused that, because the story was still open, and so the story could not move either.

**What is already fixed.** S-1012 and S-1013 took the rule off the epic's move, as ADR-0397 §5 decides. The template's board and this repository's board are right. Five epics, E-0042 to E-0046, have since gone into the lane with a story.

**What is left.**

- `docs/operators/runbooks/change-the-board.md` gives a whole example board with a state `integration` after review. It still has the rule on the epic's move, so an operator who copies it gets the fault. Its copy for the tests, `flai/cmd/testdata/e2e-suites-board.md`, has it too. I read this from the code and did not run it.
- The tests of the lane's pull keep the epic behind, so the fault could come back unseen.

**Tasks.**

| Layer | Task | What it does |
|-------|------|--------------|
| 1 | T-4995 | Corrects the tests' example board. Adds tests that an epic follows its last story on three boards, that the old rule is refused, and that the lane's pull takes the epic along |
| 1 | T-4996 | Corrects the runbook's example, and says the rule in the runbook and in `design/system/workflow.md` |
| 2, after both | T-4997 | Closes I-0503, naming what fixed it |

**Figures.** Forecast 36 minutes and cost of delay 12.50 USD a week, both as flai works them out.

**Assumptions.**

- ADR-0394 still shows the old rule in its outline. It stays, since an accepted ADR is not edited and ADR-0397 corrects it.
- A project that already copied the runbook's example gets no warning. A new `flai check` finding could give one. I left it out because the issue has one occurrence, and that was in a test board.

**What you need to do.** Nothing, if you agree: the story is ready to finalize. If you want the `flai check` finding, say so here and I will add a task for it.

### 2027-01-02T10:59:14Z orchestrator
The plan for S-1153, the fix for example boards that stop an epic's last story from moving towards acceptance, is approved as written. Nothing here needs the operator: I resolve this thread and finalize the story.

I checked it against the runbook and the decision record:

- **The fault is still in the example.** In `docs/operators/runbooks/change-the-board.md`, epics and stories share one move from `review` to `integration`, and it carries `children-closed`. An epic moves there with its last story while that story is still open, so the rule refuses both.
- **The fix is already decided.** ADR-0397, the decision on how stories land from the lane, took that rule off the epic's move in section 5. The example and its copy for the tests only have to catch up, so no code in flai changes.
- **Tasks.** T-4995 adds the missing tests and corrects the test copy, T-4996 corrects the runbook and the design, and T-4997 then closes the issue, I-0503. Together they cover both criteria, and the two that run at once share no file.
- **No new `flai check` finding.** I agree with leaving it out: the fault has been seen once, on a test board.
- **Figures.** The 36m forecast and the 12.50 USD a week stand.

Source: design/adrs/0397-flai-serve-lands-a-story-from-the-validating-lane-with-flai-accept-lane-on-its.md § 5. The epic's move into the lane carries no `children-closed`

### 2027-01-02T11:00:29Z orchestrator
Resolved: The plan is approved as written in the entry of 2027-01-02T10:59:14Z, and nothing is left for the planner.
