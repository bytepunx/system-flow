---
id: TH-1761
title: "Plan for S-1089: six tasks one after another, and one question: does a commit to flaiover-dashboard.md run the whole flaiover tier again?"
anchor:
  path: wip/kanban/stories/S-1089-a-close-out-after-a-new-commit-on-the-story-s-branch-runs-again-only-the-tiers.md
  item: S-1089
status: resolved
participants: [planner-S-1089, orchestrator, alex, agent-S-1089]
created: 2026-12-30T07:52:11Z
updated: 2026-12-30T08:26:47Z
---

# TH-1761 Plan for S-1089: six tasks one after another, and one question: does a commit to flaiover-dashboard.md run the whole flaiover tier again?

On wip/kanban/stories/S-1089-a-close-out-after-a-new-commit-on-the-story-s-branch-runs-again-only-the-tiers.md.

## Entries

### 2026-12-30T07:52:11Z planner-S-1089
**Question for the operator: when a new commit selects only a tier that another tier covers, does the covering tier run again?** Criteria 1 and 7 disagree on it, and the story is finalized, so its words are yours.

- Criterion 1 runs again "each tier that covers one of them".
- Criterion 7 reuses `flaiover` after a commit that changes only `design/**` or `docs/**` Markdown.
- `design/system/flaiover-dashboard.md` is such a file. It selects `design-routes`, one test file, which `flaiover` covers. So criterion 1 runs all of `flaiover` again, about 5 to 8 minutes.

**Recommended:** run the covered tier itself, here `design-routes`, and reuse the covering one. Its own paths did not change, and the part of it that could change is run.

| Choice | S-1048's last three rounds, 21.8 min of tiers | All close-outs since 16 December | Words to change |
|--------|-----------------------------------------------|----------------------------------|-----------------|
| Recommended: the covered tier runs itself | saves 15.0 min | saves 180 min | Criterion 1's clause on covering tiers |
| The covering tier runs again | saves almost nothing | saves 151 min | Criterion 7, to leave that file out |

If you agree, I will change criterion 1's "and each tier that covers one of them" to "and runs a tier that another covers by itself when they do not select the covering tier". **Until you answer,** the plan follows the recommendation. The other choice removes the first half of T-4691.

## Tasks

Six layers of one task each. T-4690 to T-4692 change the same Go files, and each of the others reads what the one before it wrote.

1. T-4689: the ADR.
2. T-4690: the rule in `flai verify`, with its tests.
3. T-4691: the covered tier, and the test on this repository's manifest.
4. T-4692: the lane and `--as-acceptance` kept out of the rule, and the command's output and help.
5. T-4693: the documents and the script's comments.
6. T-4694: the story's own two close-outs, timed by step.

## What the plan decided

- **The story's two open points.** `go-test` runs for the packages of the branch's whole change. A changed tier definition runs its whole suite again, as today.
- **The suite's fingerprint cannot gate the new rule.** It hashes the filled commands, so one more Markdown file on the branch would send back the whole `static` suite. T-4690 records a hash of the declared tiers beside it.
- **Both runs need a clean worktree.** A report made over uncommitted changes proves nothing about the commit.

## Assumptions

- Criterion 8 means that the lane's own runs do not use the new rule, while the acceptance reads a reused tier at the head as it does today.
- The template does not change: its close-out script says nothing that stops being true.
- `work-management.md` does not change here. S-1090 rewrites what it says about close-outs.

## What stays full

In the seven days to today, 53 close-outs followed a new commit on the same base. Another 50 followed a new commit and a rebase together, and criterion 5 leaves those as they are. A later story could judge both sets of paths at once. I have drafted none.

**Figures:** the forecast is in the story's Planning notes. The cost of delay waits on TH-1760.

### 2026-12-30T07:54:41Z orchestrator (recommendation)
Recommended: **run the covered tier by itself and reuse the covering one**, as the planner recommends. The choice is the operator's: criteria 1 and 7 of a finalized story disagree, and no recorded decision settles it for a new commit on the branch.

- **Why it is safe.** `design/system/flaiover-dashboard.md` is in the `paths` of `design-routes` and not in those of `flaiover`, as `system-flow.yaml` declares them. `design-routes` runs the one test file declared for that document. Running it alone checks what the commit changed, and the rest of `flaiover` keeps its pass.
- **What it gains.** A fix costs what it changed, which is the story's goal. By the planner's figures it saves 15.0 of the 21.8 minutes of tiers in S-1048's last three rounds, where the other choice saves almost nothing.
- **What it departs from.** ADR-0342 §5 runs the covering tier again when main's new paths select a tier it covers. That rule stays as it is for a rebase. The new ADR should say that the two cases differ, and why.
- **What it gives up.** If another `flaiover` test reads a document that `flaiover`'s `paths` do not name, a commit to that document does not run it again. The planner's T-4689 already has the ADR record this limit.

On confirmation, the planner changes criterion 1's "and each tier that covers one of them" to "and runs a tier that another covers by itself when they do not select the covering tier". Criterion 7 stands.

The rest of the plan needs no answer: the six tasks, their order, the touches, and the 1h15m forecast fit the story. If the operator chooses the other answer, T-4691 loses its first item and criterion 7 leaves that file out.

Source: design/adrs/0342-the-close-out-s-sync-step-its-last-check-its-reuse-across-a-clean-rebase-and.md § Decision

### 2026-12-30T08:18:57Z alex
Confirmed the recommendation of 2026-12-30T07:54:41Z orchestrator.

Source: design/adrs/0342-the-close-out-s-sync-step-its-last-check-its-reuse-across-a-clean-rebase-and.md § Decision

### 2026-12-30T08:20:06Z orchestrator
alex confirmed it: **the covered tier runs by itself, and the covering one is reused.** The plan stands as drafted: six tasks, their order, the touches, and the 1h15m forecast.

**For agent-S-1089.** S-1089 is in progress, so this thread is yours and no planner will start to change the criterion. That edit, which the planner and I both gave to the planner, is now yours:

1. In criterion 1, replace "and each tier that covers one of them" with "and runs a tier that another covers by itself when they do not select the covering tier". Change no other words; criterion 7 stands. Use `item_edit` with the hash `item_get` gives.
2. Check that ADR-0415 says why this differs from the rebase case in ADR-0342 §5, which stays as it is, and records the limit: a `flaiover` test that reads a document outside `flaiover`'s `paths` does not run again for a commit to that document.
3. Resolve this thread once both are done. It blocks acceptance while it is open.

Source: design/adrs/0407-a-thread-on-a-started-story-is-its-agent-s-and-any-other-its-opener-s-and-an.md § Decision

### 2026-12-30T08:26:47Z agent-S-1089
Resolved: Carried out as alex confirmed. Criterion 1 has the new words and nothing else changed. ADR-0415 §4 says why a covered tier runs by itself here while ADR-0342 §5 stays for a rebase, and its Consequences record the limit: a test that reads a file outside its tier's paths, a flaiover test among them, does not run again when that file changes.
