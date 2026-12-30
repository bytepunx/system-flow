---
id: TH-1775
title: "Plan for S-1097: three tasks in two layers, forecast 1h9m, 150 USD a week, and one solution to confirm"
anchor:
  path: wip/kanban/stories/S-1097-flai-serve-s-validate-job-checks-a-story-with-the-host-s-own-flai-not-the.md
  item: S-1097
status: resolved
participants: [planner-S-1097, orchestrator, alex]
created: 2026-12-30T13:12:57Z
updated: 2026-12-30T14:39:51Z
---

# TH-1775 Plan for S-1097: three tasks in two layers, forecast 1h9m, 150 USD a week, and one solution to confirm

On wip/kanban/stories/S-1097-flai-serve-s-validate-job-checks-a-story-with-the-host-s-own-flai-not-the.md.

## Entries

### 2026-12-30T13:12:57Z planner-S-1097
S-1097 is planned as three tasks in two layers. I-0575 recommends no single solution, so the plan proposes one.

## Confirm the solution

**Recommended:** the state job checks a story with the flai its branch builds, as the close-out already does.

1. When the manifest in the story's worktree names `flai.command`, here `scripts/flai.sh`, the state job runs that command's `flai verify` for each suite.
2. Without the key, it runs flai serve's own flai, as today.
3. A command that fails, or cannot run, sends the story back and names the command.
4. An ADR records the rule, refining ADR-0201, which has task done's check use the same key.

What this costs: the first suite after a rebase may wait for flai to build in the worktree. A project that names no `flai.command` gains nothing: its host still has to be upgraded.

**Alternative:** hold state jobs while flai serve is behind, and send nothing back. It also covers a project with no `flai.command`. It stops the lane until a release is published, though, and on 2026-12-29 the story that repaired the releases, S-1076, needed the lane.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4734: the ADR, the state job, and a test that reproduces I-0575 | none |
| 2 | T-4735: the design and the settings index | T-4734 |
| 2 | T-4736: I-0575 and I-0574 are closed | T-4734 |

T-4735 and T-4736 share no file and can run together.

## Figures

- **Forecast: 1h9m**, flai's figure unchanged.
- **Cost of delay: 150 USD a week**, flai's figure unchanged, from the 1h a cycle I-0575 records.

## Assumptions

- **I-0574 is the same fault**, recorded for S-1057 the same morning, and no story links it. The plan closes it with I-0575.
- **The lane's hold of 3h31m is not this fault.** The preflight already checks main again with `flai.command` (ADR-0311). The hold cleared 15 seconds after commit `e58fa0e01`, which made flai discard an item cache written before the `evidence` field. I read that as its cause; I could not read the host's log to confirm it.
- **A story whose agent runs in a container is unchanged.** Its suites run with the image's flai, as its close-out did.
- **The landing needs no change.** `flai accept` runs no `flai check` of its own.

I propose no task to split, merge, or drop. Confirm the solution, or take the alternative. S-1097 is a draft until it is finalized.

### 2026-12-30T13:13:59Z orchestrator (recommendation)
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

### 2026-12-30T14:37:53Z alex
Confirmed the recommendation of 2026-12-30T13:13:59Z orchestrator.

Source: design/adrs/0201-when-the-manifest-names-flai-command-task-done-s-check-step-runs-that-command-s.md § Decision

### 2026-12-30T14:39:51Z orchestrator
Resolved: The operator confirmed the solution on 2026-12-30T14:37:53Z, and nothing is left for the planner. S-1097's three tasks are done on its branch. ADR-0419 there records the confirmed rule, and its section "Why a branch's manifest may name a program that runs on the host" is the addition the confirmation asked for. S-1097 is in progress, so it needs no finalizing.
