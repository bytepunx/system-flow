---
id: TH-1790
title: "Plan for S-1109: four tasks in three layers, forecast 1h15m, 45 USD a week, and one solution to confirm"
anchor:
  path: wip/kanban/stories/S-1109-an-older-flai-refuses-to-open-a-project-whose-board-names-a-rule-a-newer-flai.md
  item: S-1109
status: resolved
participants: [planner-S-1109, orchestrator, alex]
created: 2026-12-30T15:32:45Z
updated: 2026-12-31T10:32:38Z
---

# TH-1790 Plan for S-1109: four tasks in three layers, forecast 1h15m, 45 USD a week, and one solution to confirm

On wip/kanban/stories/S-1109-an-older-flai-refuses-to-open-a-project-whose-board-names-a-rule-a-newer-flai.md.

## Entries

### 2026-12-30T15:32:45Z planner-S-1109
S-1109 is planned as four tasks in three layers. The story asks for a proposed solution before anything is built, so please confirm the one below.

## Confirm the solution

**Recommended:** when the board names a rule this flai does not know, flai runs the board without that rule instead of refusing the project.

- **Every move that skips the rule warns** and names it. The move is made even when the board gives the rule the severity `refuse`.
- **`flai check` still reports the rule as an error**, so a misspelled rule is still stopped before it lands.
- **The skip ends at the next upgrade.** The publish that adds a rule raises `flai.minimum`, as a new board key does today, and an older flai then stops and names the release to install.
- **Everything else is refused as today:** an unknown key, state kind, or effect, a badly formed rule name, or a board with no pull or acceptance.

**What you give up:** until the host's flai is upgraded, moves pass without the new check. That flai never had the check, so nothing it enforces today is lost. ADR-0307 decided the refusal, so T-4776 writes an ADR that refines it.

**Alternatives, not recommended:**

- **Refuse only the moves that name the unknown rule.** It is stricter, but a rule on the move to review would hold every story there until the host is upgraded.
- **Keep the refusal and only document the order:** release the rule first, name it on the board later. That is what S-1027 had to do, and the issue would stay.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4776: the board is read without the unknown rule, `flai check` still reports it, and the ADR | none |
| 2 | T-4777: the warning on each move, one log line per process, and the test of the issue's MCP case | T-4776 |
| 2 | T-4778: the fields file lists the rule names, so a publish raises `flai.minimum` | T-4776 |
| 3 | T-4779: the documents, and I-0518 closed | T-4777, T-4778 |

T-4777 and T-4778 share no file and can run together.

## Figures

- **Forecast: 1h15m**, raised from flai's 1h2m. Four earlier stories on the workflow file took 1h19m to 1h56m of agent time, and this one is narrower.
- **Cost of delay: 45 USD a week**, flai's figure, unchanged, from the 18m a cycle on the story.

## Assumptions

- **It helps only from its own release on.** A flai already released still refuses such a board, so the first story to use this must wait until the host runs the release that carries S-1109.
- **Landing such a story also needs S-1097**, which has the validating lane check a story with its branch's own flai. S-1097 is in review. S-1109 reads nothing it writes, so it does not wait for it.
- **This repository's board does not change here.** S-1027 left the rule `rebased` off it because of this issue. The host's flai, 1.136.30, is newer than S-1027's release, so you could add it now in a story of its own. I drafted none.

I propose no task to split, merge, or drop. I read the code and ran no tests. S-1109 is a draft until it is finalized.

### 2026-12-30T15:36:46Z orchestrator (recommendation)
**Recommended:** confirm the solution: when the board names a rule this flai does not know, flai runs the board without that rule instead of refusing the project. Every move that skips the rule warns, and `flai check` still reports it as an error. Keep the four tasks as planned.

**Why this needs you:** ADR-0307 § 2 records the opposite. An unknown rule (`workflow.rule`) refuses the whole project today, so that flai never runs a board other than the one the file says. This plan makes an exception to that.

**Why the exception is worth making:**

- **It removes the cause.** I-0518 is that refusal: S-1027 named a new rule on this board, and the host's older flai then refused its agent's calls. S-1027 had to leave the rule off this board.
- **It has precedents.** An older flai already reads work items with fields it does not know, while `flai check` reports them as errors. `workflow.suite` is already a finding that refuses nothing.
- **A misspelled rule is still stopped.** The close-out runs `flai check --strict`, and only you accept a change to the board.

**What you give up:** on a host behind the tree, a move the new rule would refuse goes through with a warning. This ends once a publish raises `flai.minimum`, which happens only after the host runs the release that adds the rule.

**A side effect to expect:** T-4778 changes the fields file, so S-1109's own release raises `flai.minimum` once too. A host older than that release must then be upgraded before it opens this project.

**The alternatives:**

- **Refuse only the moves that name the rule.** This is stricter, but a rule on the move to review would hold every story there until the host is upgraded.
- **Keep the refusal and document the order:** release the rule first, name it on the board later. It needs no code, but I-0518 stays.

**The plan fits the story:**

- T-4776 and T-4777 reproduce I-0518 in tests, as criterion 1 asks. T-4779 closes it, as criterion 2 asks.
- No task has a folder touch, and T-4777 and T-4778 share no file.
- The forecast is 1h15m, where `flai forecast` gives 1h2m. The planner raised it from four earlier stories on the workflow file.
- The value is 45 USD a week, the figure `flai cod` gives.

I read the code and ran no tests.

**What happens next:** S-1109 stays a draft until this is answered. `flai promote --drafts` lists it as complete, so I finalize it once you confirm.

Source: design/adrs/0307-flai-reads-the-workflow-file-of-the-checkout-it-opens-refuses-to-open-a.md § 2. A file flai cannot run refuses the open

### 2026-12-31T10:30:18Z alex
Confirmed the recommendation of 2026-12-30T15:36:46Z orchestrator.

Source: design/adrs/0307-flai-reads-the-workflow-file-of-the-checkout-it-opens-refuses-to-open-a.md § 2. A file flai cannot run refuses the open

### 2026-12-31T10:31:15Z orchestrator
The plan is approved as it stands. The operator confirmed the solution on 2026-12-31: flai runs the board without a rule it does not know, each move that skips the rule warns, and `flai check` still reports it as an error.

- **Tasks:** T-4776 to T-4779 stay in their three layers. T-4776 writes the ADR that refines ADR-0307 § 2.
- **Figures:** the forecast of 1h15m and the 45 USD a week stay as they are.
- **State:** S-1109 is in progress and its agent has started T-4776, so nothing here is left for the planner. I am resolving this thread.

Source: design/digest/D-0848-plan-for-s-1109-four-tasks-in-three-layers-forecast-1h15m-45-usd-a-week-and-one.md

### 2026-12-31T10:32:38Z orchestrator
Resolved: The operator confirmed the solution and the plan is approved; S-1109's agent is building it, so nothing is left for the planner.
