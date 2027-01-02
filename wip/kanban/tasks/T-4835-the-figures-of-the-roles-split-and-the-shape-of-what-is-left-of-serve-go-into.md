---
id: T-4835
type: task
nature: improvement
title: The figures of the roles split and the shape of what is left of serve go into code-domains.md
status: backlog
parent: S-1128
owner: agent
created: 2026-12-31T13:03:43Z
updated: 2027-01-02T09:49:57Z
transitions: []
stream: S-1128
tags: [cli]
touches: [design/system/code-domains.md, design/system/flai-cli.md, design/system/strategic-agents.md, design/system/flaiover-dashboard.md, design/system/server-performance.md, design/system/workflow-agents.md]
after: [T-4834]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 10
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 0
          output: 0
          cache_read: 58105
          cache_write: 3084
          cost: 0.0784
---
# T-4835 The figures of the roles split and the shape of what is left of serve go into code-domains.md

## Work

Criterion 6, and the list criterion 2 asks for. Its place in the plan: last, since it measures what the moves gave.

Run `scripts/test-cost.sh` as the baseline was run and write this split's row, with the time of what is left of `serve`. Write the list of what stays in `serve` and why. Update the package tree and each path that moved in `flai-cli.md` and `strategic-agents.md`.

If the figure misses its target, open a thread on this story with the figure, the target, and a recommendation to keep or undo the split, and end as for any question.

## Done when

- The row has both figures, the target, and the command, and says whether the target was met.
- No design or docs line names a file that moved.
- `flai check --strict` and the markdown lint pass.

## Notes

Added by planner-S-1128 on 2026-12-31:

- **Say which selection a figure is for,** as T-4815's Notes do. `serve` imports the roles, so a change to them still selects `serve` wherever importers are tested. The close-out tests the changed packages alone (ADR-0411).
- **What to expect.** In eight recorded whole runs of 15 and 16 November, the tests of the roles' files took 30 to 32 s of the 61 to 66 s of `serve`'s, and those of what stays 13 to 14 s. On 2026-12-31 the orchestrator ran `serve`'s short tests on the main checkout, and they took 111 s.
- **Six slow tests, all in the roles' files, took about 40 of the 111 s:**
  - 10 s each in `orchestrate_test.go`: `TestAnOrchestratorRunOnTheUsageLimitWaitsForTheBudgetStateNotOrchestrateRetry` and `TestAnOrchestratorRunOnTheFailedLoginWaitsForTheBudgetStateNotOrchestrateRetry`.
  - 5 s each: `TestADefinedRoleRunGoneIsSettledAtALook` and `TestADefinedRoleRunOnTheUsageLimitSetsTheBudgetState` in `role_test.go`, `TestARoleStartedForAReplyIsToldTheThread` in `role_events_test.go`, and `TestAssistantHostTurnEndsWithItsProject` in `assistanthost_test.go`.
- **Their cause is `settle` in `agents_test.go`,** the cleanup of the test lab. It waits up to five seconds for each process the journal names to leave a file saying it ended. In these tests that file never comes, and each logs `settle gave up waiting`. In four of them the test made up the run, so no stub agent was started for it.
- **They must not count as the saving of this split.** S-1240 makes them quick before it.
- **Where moved files are named:** 14 places in `flai-cli.md`, 11 in `strategic-agents.md`, 17 in `flaiover-dashboard.md`, most of them rows of its inventory, and two each in `server-performance.md` and `workflow-agents.md`. Several name the file without its folder.
- **The names with `serve.` in front** in `strategic-agents.md`, such as `serve.Plan` and `serve.RunRole`, stay true while `serve` keeps one line for each.
- **ADRs, analysis reports, and issues keep the old names.** They are records of their time.

Added by planner-E-0048 on 2027-01-02:

- **The target,** once the six tests are quick: a change to another part of `serve` runs at least 17 s less. S-1240 checks that figure against what it measures, so take the one in the table.
- **S-1117 measured 61 s** for the roles' tests on 2026-12-31, about 40 of them the waits of the six. That replaces the shares expected above.

Added by planner-S-1128 on 2027-01-02:

- **Take both times in one session on one host,** as T-4824 of S-1122 does: one run of `scripts/test-cost.sh --save` on the commit this story started from, and one on its head. Do not take the time S-1240 wrote, about 81 s, as the time before. S-1122 lands in between and takes about 25 s out of `serve`, which this split would then be credited with. Write the measured time in the row in place of the 81 s.
- **The roles' 61 s were measured over slightly other files.** They include the tests of `releasewait.go`, which stays in `serve`, and leave out those of `delegate.go`, which came later and moves. Nobody has timed either apart. Correct the file list and the count of methods on the upgrade in the roles' section of `code-domains.md`.
- **Each test that T-4857 leaves in `serve` counts against the target.** Say in the row how much of a miss comes from those tests.
