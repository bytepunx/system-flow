---
id: T-3627
type: task
nature: remediation
title: Rewrite the suite keys' hub sentence in workflow.md and the board runbook so each step has its own sentence, with no running list of stories
status: done
parent: S-0856
owner: alex
created: 2026-11-27T23:58:15Z
updated: 2026-11-28T22:12:43Z
transitions:
  - to: ready
    at: 2026-11-28T22:11:54Z
    by: agent-S-0856
  - to: in-progress
    at: 2026-11-28T22:12:02Z
    by: agent-S-0856
  - to: done
    at: 2026-11-28T22:12:43Z
    by: agent-S-0856
stream: S-0856
tags: [docs]
touches: [design/system/workflow.md, docs/operators/runbooks/change-the-board.md]
usage:
  source: log
  seconds: 41
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 14
      output: 3365
      cache_read: 1352093
      cache_write: 49281
      cost: 0.6463
---
# T-3627 Rewrite the suite keys' hub sentence in workflow.md and the board runbook so each step has its own sentence, with no running list of stories

## Work

- In `design/system/workflow.md` § Suites a step needs and runs, replace the paragraph that opens "Since S-0807 a story's move and its close-out read `verify`" with one sentence or short paragraph per step that reads the keys: the move and the close-out, the acceptance's gates, the batch, a state's `runs`, the publish, and `flai test --at`. Each says in the present tense what reads which key and links its own paragraph or section; none lists which stories have landed or are still to come. S-0808 was accepted on 2026-11-27 and left the paragraph naming every step "since S-nnnn" and then listing them again by story: read it on main as it is now.
- In `docs/operators/runbooks/change-the-board.md`, after "Since S-0807 a story's move and its close-out read `verify`", replace the sentence "Nothing else reads the keys yet but ..." in the same way: one bullet or sentence per step, beside the ones for S-0810 and S-0811 already there, and no sentence that sums up which steps do and do not read the keys. That sentence still says "the acceptance's gates run as they did", which S-0808 made untrue: say that they read the accept transition's `verify`.
- Waits for no task: it runs beside the check task, and neither changes the other's files.

## Done when

- Neither file holds a sentence that lists which stories have landed or are still to come, nor names a story not yet started.
- Each step that reads the suite keys has its own sentence or paragraph in both files, true to the code on main.
- `flai test design/system/workflow.md docs/operators/runbooks/change-the-board.md` passes.

## Notes

- Two items the planner wrote are dropped to keep to the splits on MS-0696 and MS-0698 (S-0856's agent, 2026-11-28). "A tier's `queue` and `when` keep their meaning until S-0813 retires them" is S-0813's to rewrite, and its branch already rewrites it. The paragraph on hub lines under § Branches and collisions is left out: S-0856 shares workflow.md with S-0857, S-0853, and S-0845 on the word that it changes only § Suites a step needs and runs, and the rule reaches agents through T-3635's project addition to `documentation.md` and T-3632's ADR and check instead.
