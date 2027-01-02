---
id: D-0842
title: "Plan for S-1106: two tasks in two layers, forecast 33m, 62.50 USD a week, and one solution to confirm: Recommended: confirm the solution: a small test tier, `source-size`, runs…"
kind: answer
sources: [TH-1787, S-1106, S-1144, TH-1849]
topics: [testing, docs, flai, cli, go, code, all]
paths: [system-flow.yaml, flai/internal/verify/select_test.go, flai/internal/verify/newcommits_test.go, flai/cmd/suites_e2e_test.go, design/system/flai-cli.md, design/system/devex.md, design/system/project-manifest.md, design/system/workflow.md, design/conventions/tooling.md, design/issues/I-0598-the-close-out-runs-testnosourcefileisover2000lines-only-when-the-branch-changes.md, design/issues/summary.md]
date: 2026-12-31
status: absorbed
absorbed_by: "design/system/workflow.md#what-a-close-outs-go-tests-run-s-0722"
asked_again: []
cited: [S-1106, S-1144, TH-1849]
---

# D-0842 Plan for S-1106: two tasks in two layers, forecast 33m, 62.50 USD a week, and one solution to confirm: Recommended: confirm the solution: a small test tier, `source-size`, runs…

The operator, alex, answered TH-1787 at 2026-12-31T06:23:51Z.

What was asked:

```text
S-1106 is planned as two tasks in two layers. The story asks for a proposed solution before anything is built, so please confirm the one below.
```

The answer:

```text
**Recommended:** confirm the solution: a small test tier, `source-size`, runs `TestNoSourceFileIsOver2000Lines` by name whenever a branch changes a Go file under `flai/` that is not a test. Keep the two tasks as planned, and add one point to T-4770, given below.

**Why this needs you:** the plan does not mention ADR-0411, your decision that the close-out runs the Go tests of the changed packages alone, and that every other Go test first runs in the validating lane. This tier is a new exception to it.

**Why the exception is worth making:**

- **It removes the cause.** The guard reads every Go file under `flai/`, but its test runs only when `flai/internal/check` changes. S-1089 grew `flai/internal/verify/story.go` to 2,032 lines, passed its close-outs, and was sent back by the lane.
- **It has a precedent.** ADR-0411 § 2 keeps `settings-index`, a few tests of `./cmd` run by name, for the same kind of gap.
- **It should be cheap.** It is one test that only reads files. Nobody has measured the tier yet; T-4770 does.
- **It will come up again.** Three files are within 70 lines of the limit, the closest being `flai/internal/serve/kluster.go` at 1,979.

**One point to add to T-4770:** in `design/system/workflow.md`, under "What a close-out's Go tests run (S-0722)", say that `source-size` is a second exception to ADR-0411 § 2, beside `settings-index`, and why. That is an added case, so it needs no ADR of its own.

**The alternatives:**

- **Leave it to the lane,** as ADR-0411 does for other tests. It needs no code. Each file that passes the limit then costs a send-back; I-0598 puts one at 25m.
- **A `flai check` finding, or the Go linter's file length rule.** I agree with the planner: the first would put this repository's own rule into every project, and the second would hold the limit in two places.

**The plan fits the story:**

- T-4769 reproduces I-0598 in a test, as criterion 1 asks. T-4770 closes the issue, as criterion 2 asks.
- It has two tasks in two layers, 11 file touches, and no folder.
- The forecast is 33m, where `flai forecast` gives 28m. The planner raised it from three stories that each changed one tier.
- The value is 62.50 USD a week, the figure `flai cod` gives.

**What happens next:** S-1106 stays a draft until this is answered. `flai promote --drafts` lists it as complete, so once you confirm, the planner writes the point into T-4770, and I finalize the story.

Source: design/adrs/0411-this-repository-s-close-out-runs-no-integration-tier-it-runs-the-short-go-tests-of.md § Decision
```

S-1106 built it as confirmed. The tier passes over test files and `testdata`, "because the guard does too", and a change to the guard's own test file still runs it through `go-test` (`wip/archive/agents/S-1106.md`, Decisions). Measured, it takes 2 to 4 s with the package compiled and 64 s when it has to be compiled first (`design/system/devex.md`).

S-1144 took the same answer for `operator-text`, the third exception to ADR-0411 § 2, for I-0555: a tier that runs by name a guard which reads files outside its own package, recorded in `design/system/workflow.md` with no ADR of its own. The orchestrator approved that plan on TH-1849 from this entry, without asking the operator again.

Sources: TH-1787, S-1106, S-1144, TH-1849.
