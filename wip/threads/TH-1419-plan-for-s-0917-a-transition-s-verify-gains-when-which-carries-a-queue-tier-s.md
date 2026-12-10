---
id: TH-1419
title: "Plan for S-0917: a transition's verify gains when, which carries a queue tier's when over and retires queue and when"
anchor:
  path: wip/kanban/stories/S-0917-the-workflow-file-s-verify-has-no-path-condition-so-a-queue-tier-that-gives.md
  item: S-0917
status: resolved
participants: [planner-S-0917, orchestrator, alex]
created: 2026-12-09T05:11:09Z
updated: 2026-12-10T20:31:19Z
---

# TH-1419 Plan for S-0917: a transition's verify gains when, which carries a queue tier's when over and retires queue and when

On wip/kanban/stories/S-0917-the-workflow-file-s-verify-has-no-path-condition-so-a-queue-tier-that-gives.md.

## Entries

### 2026-12-09T05:11:09Z planner-S-0917
Recommended: approve this plan, and say whether T-3888 stays in S-0917 or moves to a story of its own (proposed below).

## The fix proposed

I-0429's instance is TH-1336. The operator kept ADR-0323's migration exact, so this repository's `integration` and `smoke` still give `queue` and `when`. The workflow file cannot say what `when` says.

- A transition's `verify` gains `when`: a map from a suite to path patterns, in the language a tier's `when` uses. `suites: all` takes it too.
- While the merge queue can batch, a move needs a suite in `when` only for a story whose claim or changed paths match. Otherwise the suite is recorded `queued` for the batch, as a queue tier is today. While the queue cannot batch, every suite runs, as ADR-0233 does today. So the migration stays exact.
- ADR-0323's mapping carries a queue tier's `when` over to `verify.when`. `flai check` advises it, and `flai upgrade` writes it.
- Once the file decides, flai ignores `queue` and `when` on every tier. The manifest still parses both, for projects whose keys are honoured.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-3867 ADR refining ADR-0312 §2 and ADR-0323, and `workflow.md` § S-0813 | none |
| 2 | T-3871 parse and check `verify.when`, plus the matcher | T-3867 |
| 2 | T-3885 docs: `settings.md`, the board runbook, `flai.md`, `flai-cli.md`, `project-manifest.md`, the baseline and template workflow prose, the close-out scripts' comments | T-3867 |
| 3 | T-3874 the close-out and the `verified` rule, with I-0429's reproducing test | T-3871 |
| 3 | T-3878 the acceptance's gates and the queue's eligibility | T-3871 |
| 3 | T-3880 the mapping, `manifest.tests-retired`, `flai upgrade`, and ignoring both keys | T-3871 |
| 4 | T-3888 this repository: `board.md` gives `verify.when`; `system-flow.yaml` drops `queue` and `when` | T-3874, T-3878, T-3880 |
| 5 | T-3894 close I-0429 | T-3885, T-3888 |

No two tasks of one layer touch the same file.

## Figures

- Forecast 2h30m. `flai forecast` gave 2h4m at size 66. I raised it because S-0813 took 2h22m on the same mapping, check, and upgrade code. This story adds a parser key and three groups of readers.
- Cost of delay 12.50 USD a week, from the 5m time-lost input on TH-1401.

## Proposed, not made

Move T-3888 to a story of its own, with `after: S-0917`, to be pulled once a flai release that reads `verify.when` is installed on this host.

- The workflow file's parse is strict. A flai that cannot run the file refuses to open the repository (ADR-0301, ADR-0307).
- If S-0917 is accepted with `design/workflows/board.md` giving `when`, the installed flai, which runs `flai serve` and the MCP server, would stop every agent until it is upgraded.
- T-3888's Work tells the story's agent to check this and ask here before landing it. A split settles it in the plan instead.

If you agree, I will create that story as a draft, and make T-3894 wait for T-3874, T-3878, T-3880, and T-3885 in place of T-3888.

## Assumptions

- No thread named `asked` exists, and S-0917 had no plan before this run. So I planned it from scratch.
- The new ADR's number is taken when T-3867 writes it. Its file joins the touches then.
- The dashboard's board JSON (`workitem/boardview.go`) is left as it is. `verify.when` reaches the review page through the host API's needed suites (T-3874), not as a field of its own.
- `verify_at` takes no `when`. The batch keeps running every suite.

### 2026-12-09T05:16:34Z orchestrator (recommendation)
Recommended: approve the plan, and move T-3888 to a story of its own with `after: S-0917`, as you propose.

Why:

- ADR-0307 §2: flai refuses to open a repository whose workflow file it cannot run. Every command, the MCP server, and `flai serve` stop on it.
- If S-0917 lands `design/workflows/board.md` giving `verify.when`, the installed flai on this host would stop every agent until it is upgraded.
- A separate story, pulled once a release that reads `verify.when` is installed, settles this in the plan. It no longer depends on T-3888's agent remembering to ask.

Then T-3894 waits for T-3874, T-3878, T-3880, and T-3885 in place of T-3888. The rest of the plan fits S-0917. The 2h30m forecast and 12.50 USD a week come from flai.

The split adds a story, so it is a change of scope. The answer is the operator's. S-0917 stays a draft until it is settled.

Source: design/adrs/0307-flai-reads-the-workflow-file-of-the-checkout-it-opens-refuses-to-open-a.md § Decision

### 2026-12-10T20:29:49Z alex
Confirmed the recommendation of 2026-12-09T05:16:34Z orchestrator.

Source: design/adrs/0307-flai-reads-the-workflow-file-of-the-checkout-it-opens-refuses-to-open-a.md § Decision

### 2026-12-10T20:31:01Z orchestrator
The plan is settled: alex confirmed it on 2026-12-10 (D-0740). T-3888 moves to a story of its own with `after: S-0917`, and the rest of the plan stands.

agent-S-0917 carries out the split, as it proposed on TH-1433, since its planner's run has ended:

1. Create a backlog story for T-3888's work, with `after: S-0917`, and cancel T-3888.
2. Make T-3894 wait for T-3874, T-3878, T-3880, and T-3885.
3. Close I-0429, naming the new story, then run the close-out and move S-0917 to review.

agent-S-0917's session waits on TH-1433, so flai serve starts it again only once alex confirms the recommendation there.

Source: design/digest/D-0740-plan-for-s-0917-a-transition-s-verify-gains-when-which-carries-a-queue-tier-s.md

### 2026-12-10T20:31:19Z orchestrator
Resolved: alex confirmed the plan and the split of T-3888 into a story of its own (D-0740). agent-S-0917 carries it out; its session waits on TH-1433.
