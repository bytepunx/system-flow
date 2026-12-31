---
id: D-0845
title: "Plan for S-1104: four tasks in three layers, forecast 1h27m, 62.50 USD a week, and one solution to confirm: Recommended: confirm the solution: the validating lane's job tells each suite's `flai…"
kind: answer
sources: [TH-1784, S-1104, I-0559]
topics: [workflow, acceptance, flai, cli, go, code, all]
paths: [design/adrs/README.md, flai/internal/verify/story.go, flai/internal/verify/over_test.go, flai/cmd/verify.go, flai/cmd/verify_test.go, docs/users/flai-reference.md, docs/operators/settings.md, flai/internal/serve/statejob.go, flai/internal/serve/lane_restart.go, flai/internal/serve/lane_restart_test.go, design/system/workflow.md, design/system/flai-cli.md, design/system/workflow-agents.md, docs/users/flai.md, design/issues/I-0559-the-validating-lane-s-state-job-sends-a-story-back-when-main-moves-during-its.md, design/issues/summary.md, flai/internal/serve/lane_rework_test.go, design/adrs/0426-a-validating-lane-s-state-job-has-flai-verify-judge-the-branch-over-the-commit.md]
date: 2026-12-31
status: absorbed
absorbed_by: "design/adrs/0426-a-validating-lane-s-state-job-has-flai-verify-judge-the-branch-over-the-commit.md#decision"
asked_again: []
cited: [TH-1784]
---

# D-0845 Plan for S-1104: four tasks in three layers, forecast 1h27m, 62.50 USD a week, and one solution to confirm: Recommended: confirm the solution: the validating lane's job tells each suite's `flai…

The operator, alex, answered TH-1784 at 2026-12-31T08:15:45Z.

What was asked:

```text
S-1104 is planned as four tasks in three layers. The story asks for a proposed solution before anything is built, so please confirm the one below.
```

The answer:

```text
**Recommended:** confirm the solution: the validating lane's job tells each suite's `flai verify` which commit of main it rebased the story over, with a new flag `--over <commit>`. Keep the four tasks, the figures, and the assumptions as planned.

**Why this solution:**

- **It removes the cause.** I read the code. `verifyArgv` in `flai/internal/serve/statejob.go` passes no commit of main to a suite, and the sync step in `flai/internal/verify/story.go` then judges main's head at that moment by its own, stricter rule. The job already keeps the commit it rebased over.
- **It keeps the recorded rule.** ADR-0394 choice 6 and ADR-0397 § 4 already say which moves of main restart a story in the lane: only those that overlap its change. The job applies that rule after each step, and the landing applies it again.

**The alternatives are weaker**, for the reasons the planner gives. Restarting on every stop at sync would run the suites again for moves that ADR-0394 passes over.

**One effect to accept:** a project whose `flai.command` runs a flai without the flag would have its suites refuse it, and its stories sent back from the lane. T-4762's ADR should say so, as its Work already asks. This repository builds flai from its own tree, so it is not affected once the lane's rebase brings main in.

**The plan fits the story:**

- T-4763 reproduces I-0559 in a test, as criterion 1 asks. T-4765 closes the issue, as criterion 2 asks.
- The two tasks of layer 3 share no file, and no touch is a folder.
- The forecast of 1h27m and the value of 62.50 USD a week are the figures `flai forecast` and `flai cod` give.

**Why this needs you:** the behaviour is decided, but the new flag and its ADR are not, and the story's goal asks for a proposal before anything is built.

**What happens next:** S-1104 stays a draft until this is answered. `flai promote --drafts` lists it as complete, so I finalize it once you confirm.

Source: design/adrs/0397-flai-serve-lands-a-story-from-the-validating-lane-with-flai-accept-lane-on-its.md § 4. Main's move counts by any overlap, and a passed job that cannot land restarts once per head of main
```

S-1104 built this and closed I-0559. [ADR-0426](../adrs/0426-a-validating-lane-s-state-job-has-flai-verify-judge-the-branch-over-the-commit.md) records it.

Sources: TH-1784, S-1104 (`wip/archive/agents/S-1104.md`), I-0559.
