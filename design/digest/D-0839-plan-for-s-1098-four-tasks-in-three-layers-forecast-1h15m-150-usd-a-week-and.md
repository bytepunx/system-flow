---
id: D-0839
title: "Plan for S-1098: four tasks in three layers, forecast 1h15m, 150 USD a week, and one solution to confirm: Recommended: confirm the solution: `flai serve` opens one thread to you when a flai release…"
kind: answer
sources: [TH-1776]
topics: [release, flai, cli, go, code, all]
paths: [flai/internal/selfupgrade/workflowrun.go, flai/internal/selfupgrade/workflowrun_test.go, design/adrs/README.md, flai/internal/serve/releasewait.go, flai/internal/serve/releasewait_test.go, flai/internal/serve/upgrade.go, flai/internal/serve/upgrade_test.go, flai/internal/serve/serve.go, flai/cmd/serve.go, flai/cmd/serve_actions.go, flai/cmd/serve_actions_test.go, design/system/flai-cli.md, design/tech/ci.md, docs/operators/index.md, docs/operators/runbooks/backup.md, docs/users/flai.md, design/issues/I-0587-a-tagged-flai-release-whose-workflow-fails-is-raised-to-nobody-flai-serve-says.md, design/issues/summary.md, design/adrs/0421-flai-serve-tells-the-operator-on-one-thread-of-a-flai-release-still-unpublished.md]
date: 2026-12-31
status: absorbed
absorbed_by: "design/adrs/0421-flai-serve-tells-the-operator-on-one-thread-of-a-flai-release-still-unpublished.md#decision"
asked_again: []
cited: []
---

# D-0839 Plan for S-1098: four tasks in three layers, forecast 1h15m, 150 USD a week, and one solution to confirm: Recommended: confirm the solution: `flai serve` opens one thread to you when a flai release…

The operator, alex, answered TH-1776 at 2026-12-31T04:35:38Z.

What was asked:

```text
S-1098 is planned as four tasks in three layers. I-0587 suggests a remedy but settles none, so the plan proposes one.
```

The answer:

```text
**Recommended:** confirm the solution: `flai serve` opens one thread to you when a flai release is still unpublished an hour after it first found it so. Keep the four tasks as planned, and add two points to T-4738, given below.

**Why this solution:**

- **It removes the cause.** I read `flai/internal/serve/upgrade.go`. An unpublished release is only logged, and looked for again each minute. ADR-0161 and ADR-0392 both record that silence as a consequence.
- **It has a precedent.** ADR-0332 §4 does the same for a failed login: one thread per project, recorded so that a restart opens no second one, and resolved when the cause is gone.
- **Reading the run without `forge` is right.** The list of releases is already read with the host's GitHub token when there is one, and with no host action. The run is a read of the same repository.

**The alternative** is to read the run only with `forge` on, as I-0587 suggests. A project that accepts locally would then get the thread without the run that explains it.

**Two points to add to T-4738:**

1. **A newer tag does not restart the wait.** `FlaiOutdated` answers only the newest tag. With releases tagged often, a newer tag can arrive within the hour. Each recorded release keeps its own wait after it stops being the newest, and a test covers a second tag that arrives before the first has waited its hour.
2. **The thread has its own title.** On its first look after a start, `flai serve` resolves its upgrade threads by their title (ADR-0392 §6). The new thread's title must not match that pattern, and a test shows that it does not.

**The plan fits the story:**

- T-4738 reproduces I-0587 in a test, as criterion 1 asks. T-4740 closes the issue, as criterion 2 asks.
- Four tasks in three layers, 18 touches, and no folder.
- The forecast is 1h15m, where `flai forecast` gives 43m. The planner raised it for the GitHub call, the record kept across restarts, and the life of the thread.
- The value is 150 USD a week, the figure `flai cod` gives.

**Why this needs you:** the solution is a design decision not yet recorded. It refines two accepted ADRs, and the story's goal asks for a proposal before anything is built.

**What happens next:** S-1098 stays a draft until this is answered. `flai promote --drafts` lists it as complete, so once you confirm, the planner writes the two points into T-4738 and I finalize the story.

Source: design/adrs/0332-a-run-that-ends-on-the-harness-s-failed-login-holds-every-start-on-its-account.md § Decision
```

Source: TH-1776.
