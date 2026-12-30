---
id: D-0834
title: "Plan for S-1097: three tasks in two layers, forecast 1h9m, 150 USD a week, and one solution to confirm: Recommended: confirm the solution: the validating lane checks a story with the flai its own…"
kind: answer
sources: [TH-1775]
topics: [workflow, acceptance, flai, cli, go, code, all]
paths: [design/adrs/README.md, flai/internal/manifest/flai_command.go, flai/internal/manifest/flai_command_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_flai_test.go, design/system/flai-cli.md, design/system/workflow.md, design/system/workflow-agents.md, design/system/project-manifest.md, docs/operators/settings.md, design/issues/I-0575-flai-serve-s-validate-job-checks-a-story-with-the-host-s-own-flai-not-the.md, design/issues/I-0574-the-validating-lane-s-state-job-checks-a-story-with-flai-serve-s-own-flai-older.md, design/issues/summary.md, design/adrs/0419-when-the-manifest-in-a-story-s-worktree-names-flai-command-the-state-job-runs.md, flai/internal/manifest/manifest.go, design/issues/I-0608-a-close-out-job-hands-the-worktree-s-flai-and-its-tests-flai-serve-s-flai.md]
date: 2026-12-30
status: absorbed
absorbed_by: "design/adrs/0419-when-the-manifest-in-a-story-s-worktree-names-flai-command-the-state-job-runs.md#decision"
asked_again: []
cited: []
---

# D-0834 Plan for S-1097: three tasks in two layers, forecast 1h9m, 150 USD a week, and one solution to confirm: Recommended: confirm the solution: the validating lane checks a story with the flai its own…

The operator, alex, answered TH-1775 at 2026-12-30T14:37:53Z.

What was asked:

```text
S-1097 is planned as three tasks in two layers. I-0575 recommends no single solution, so the plan proposes one.
```

The answer:

```text
**Recommended:** confirm the solution: the validating lane checks a story with the flai its own branch builds, when `system-flow.yaml` names one in `flai.command`. Keep the three tasks as planned, and add one point to T-4734's ADR, given below.

**Why this solution:**

- **It removes the cause.** I read `runSuite` in `flai/internal/serve/statejob.go`: on the host it always runs flai serve's own flai. The close-out runs the branch's flai. So a host behind main sends back a story that its close-out passed.
- **It has a precedent.** ADR-0201 already does this for the check that closes a task, and ADR-0311 for the landing's check of main. The lane's job is the one left out.
- **The alternative is weaker here.** Holding the lane until flai serve is upgraded stops every story, including one that repairs the releases, as S-1076 did.

**What it does not cover:** a project that names no `flai.command` still has to upgrade its host's flai.

**One addition to T-4734's ADR:** say why a command named in a branch's manifest may run on the host here. ADR-0295 § 7 refused that for the image build command, because it would run with your rights "from whatever a branch says". The answer is that the exposure is not new: for a story worked on the host, the close-out job already runs the branch's `scripts/close-out.sh` there. A story worked in a container keeps running its suites in the container.

**The plan fits the story:**

- T-4734 reproduces I-0575 in a test, as criterion 1 asks, and covers a command that fails, is missing, or cannot be run.
- T-4736 closes I-0575, as criterion 2 asks. Closing I-0574 with it is right: it records the same fault on S-1057, the same morning.
- The forecast of 1h9m and the value of 150 USD a week are the figures `flai forecast` and `flai cod` give.
- I did not check the planner's reading of what cleared the 3h31m hold. Nothing in the plan rests on it.

**Why this needs you:** no recorded decision says which flai the lane's job runs, so the rule is yours to settle.

**What happens next:** S-1097 stays a draft until this is answered. Once you confirm, the planner writes the addition into T-4734, and I finalize the story.

Source: design/adrs/0201-when-the-manifest-names-flai-command-task-done-s-check-step-runs-that-command-s.md § Decision
```

Source: TH-1775.
