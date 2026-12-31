---
id: D-0837
title: "Plan for S-1101: three tasks in two layers, forecast 50m, 82.50 USD a week, and one solution to confirm: Recommended: confirm the solution: a deploy or checks run counts as at the branch's head when…"
kind: answer
sources: [TH-1779]
topics: [kluster, deployment, flai, cli, go, flaiover, dashboard, sveltekit, code, all]
paths: [design/adrs/README.md, flai/internal/kluster/evidence.go, flai/internal/kluster/evidence_test.go, flai/internal/kluster/evidence_git_test.go, flai/internal/kluster/deploy_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/kluster_test.go, flai/cmd/verify_test.go, design/system/kluster.md, docs/users/flai.md, docs/operators/index.md, design/issues/I-0528-flai-serve-s-review-state-job-rebases-a-story-s-branch-before-its-cluster-steps.md, design/issues/summary.md, design/adrs/0423-a-kluster-namespace-s-record-is-at-a-story-s-head-when-no-path-outside-the.md, flai/internal/serve/kluster.go, design/system/flai-cli.md, design/system/flaiover-dashboard.md, flai/internal/kluster/deploy.go, flai/internal/serve/kluster_env.go, flaiover/src/lib/review.test.ts, flaiover/src/lib/review.ts, docs/users/flaiover.md]
date: 2026-12-31
status: absorbed
absorbed_by: "design/adrs/0423-a-kluster-namespace-s-record-is-at-a-story-s-head-when-no-path-outside-the.md#decision"
asked_again: []
cited: []
---

# D-0837 Plan for S-1101: three tasks in two layers, forecast 50m, 82.50 USD a week, and one solution to confirm: Recommended: confirm the solution: a deploy or checks run counts as at the branch's head when…

The operator, alex, answered TH-1779 at 2026-12-31T04:29:13Z.

What was asked:

```text
S-1101 is planned as three tasks in two layers. The fix changes a rule ADR-0292 decided, so it needs your confirmation.
```

The answer:

```text
**Recommended:** confirm the solution: a deploy or checks run counts as at the branch's head when no file outside `design/`, `docs/`, and `wip/` differs between its commit and the head, whatever a rebase did to the history. Keep the three tasks, the figures, and the assumptions as planned.

**Why this solution:**

- **It removes the cause.** I read `AtHead` in `flai/internal/kluster/evidence.go`. It asks whether the deployed commit is in the head's history before it compares any file. After a rebase it never is, so the namespace is deployed again.
- **It keeps the purpose of ADR-0292 § 3.** A deploy builds the files of a commit, not its history. When a rebase brings in main's code, the files differ and the story is still deployed again.
- **It covers every rebase.** That includes the state job's, `flai stream sync`, and rebase and resolve, with one rule in one place.

**The alternatives are weaker**, for the reasons the planner gives. Rewriting the record's commit has to be repeated in every kind of rebase. Skipping the rebase misses the other rebases, and main commits under `design/`.

**Two effects to accept:**

- **Failures carry over too.** A deploy that failed before such a rebase still counts as failed after it, so the close-out stops on it until the story is deployed again. That is right: the same files failed.
- **A checks run the story's agent asks for still needs the exact head.** After such a rebase the agent is told to deploy again. The checks that review runs do not need it.

**The guard in T-4749 is needed.** `awaitKluster` in `flai/internal/serve/statejob.go` reads the namespace's record before it looks whether the branch moved. Under the new rule, a job waiting at the old head could pass on a deploy recorded at the new one. T-4749 already asks for that case and a test of it.

**The plan fits the story:**

- T-4749 reproduces I-0528 in a test, as criterion 1 asks. T-4751 closes the issue, as criterion 2 asks.
- Three tasks in two layers, 14 touches, and no folder. T-4750 and T-4751 share no file.
- The forecast is 50m, where `flai forecast` gives 35m. The planner raised it from S-0835, the nearest earlier fix.
- The value of 82.50 USD a week is the figure `flai cod` gives.

**Why this needs you:** it changes a rule ADR-0292 decided, and the story's goal asks for a proposal before anything is built.

**What happens next:** S-1101 stays a draft until this is answered. `flai promote --drafts` lists it as complete, so I finalize it once you confirm.

Source: design/adrs/0292-a-story-s-agent-asks-flai-serve-to-deploy-check-and-tear-down-its-own-story-s.md § 3. When a namespace is made, deployed again, and torn down
```

Source: TH-1779.
