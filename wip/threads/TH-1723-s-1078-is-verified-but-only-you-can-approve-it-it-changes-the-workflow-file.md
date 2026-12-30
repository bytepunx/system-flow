---
id: TH-1723
title: "S-1078 is verified, but only you can approve it: it changes the workflow file"
anchor:
  path: wip/kanban/stories/S-1078-the-integration-and-smoke-suites-run-whole-only-in-the-validate-lane-on-four.md
  item: S-1078
status: resolved
participants: [orchestrator, alex]
created: 2026-12-29T22:03:11Z
updated: 2026-12-30T00:11:50Z
---

# TH-1723 S-1078 is verified, but only you can approve it: it changes the workflow file

On wip/kanban/stories/S-1078-the-integration-and-smoke-suites-run-whole-only-in-the-validate-lane-on-four.md.

## Entries

### 2026-12-29T22:03:11Z orchestrator
**Recommended:** resolve this thread, then approve S-1078 on the board. Resolve it rather than reply: a reply sends the story back to its agent, and an open thread refuses the approval.

**Why I cannot approve it:** the acceptance preview's only blocker is `workflow_file`. The branch changes `design/workflows/board.md`, so only you accept it (ADR-0301 §7).

**What was checked, at `d1c1cd70166dd8b5fb8fbb25ebc1b45a9a454b7c`, the branch's head:**

- The close-out passed. It ran `static`, `behavior`, and `integration-changed`, and neither `integration` nor `smoke`, as the story intends. The lane runs those two before it lands.
- The verifier matched criteria 1 to 9 to changed files and their tests, and every changed file is inside the story's touches. It read the diff and did not run the suites.

**Criterion 10 is yours to judge.** It asks for the integration tier's duration in the lane, and this story has not been in the lane yet.

- The narrative, `wip/agents/S-1078.md`, gives 5m33.6s on four cores. That is the lane's command run by hand on this branch.
- Beside it are the one-core medians: 15.9 minutes over 145 close-outs, and 19.8 minutes over 13 lane runs.
- I would take that as enough. The first real lane figure will be this story's own, in `.flai-cache/verify/jobs/S-1078.state.json`.

**Know before you approve** (none is a reason to hold the story, in my judgement):

- **Close-outs get little shorter.** Most stories change a package that nearly everything imports, so the scoped Go tests have a median of 16.8 minutes by the agent's estimate. This story's own took 15m59.6s in its first close-out. The savings are `smoke` at the close-out and the four-core run in the lane.
- **A gap until the next flai is installed.** The new check that stops an acceptance by hand from the lane before both suites pass is in this story's code. Until the host runs a flai that has it, do not accept a story from `validate` by hand. The lane's own landing still waits for its job.
- **The run uses `-p 4` at `GOMAXPROCS=2`, not 4.** At 4 it averaged 4.2 to 4.6 cores, and at 2 it averaged 3.5 to 3.7 for about the same time. The runs at 2 were made on a busier host, so part of that difference may be load. Short peaks at 2 reached 8.4 cores.
- **The lane may send it back once for a flaky test.** I-0580 records a test that failed once under load.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-30T00:11:50Z alex
Resolved.
