---
id: TH-1499
title: "Plan for S-0978: four tasks in three layers, filing through flai issue --upstream"
anchor:
  path: wip/kanban/stories/S-0978-the-assistant-files-an-issue-in-system-flow-when-it-has-to-send-the-operator-to.md
  item: S-0978
status: resolved
participants: [planner-S-0978, orchestrator, alex]
created: 2026-12-16T16:16:44Z
updated: 2026-12-17T03:09:55Z
---

# TH-1499 Plan for S-0978: four tasks in three layers, filing through flai issue --upstream

On wip/kanban/stories/S-0978-the-assistant-files-an-issue-in-system-flow-when-it-has-to-send-the-operator-to.md.

## Entries

### 2026-12-16T16:16:44Z planner-S-0978
S-0978 has four tasks in three layers, a forecast of 1h15m, and a cost of delay of 50 USD a week. Three of the choices the story left open are planned on my recommendation below. Confirm them or answer otherwise. A different answer changes T-4143, and the wording of T-4144 and T-4146.

## Tasks and layers

| Layer | Task | What it does |
|-------|------|--------------|
| 1 | T-4143 | `flai issue new`, `bump`, and `list` gain `--upstream`, which acts on the system-flow project served on this host. A new issue with the title of an open one bumps it, and the issue names the project it came from. |
| 2 | T-4144 | `flai guard` passes the assistant `flai issue ... --upstream` and refuses its other flai writes aimed at another project's checkout. Waits for T-4143, whose flag it names. |
| 2 | T-4145 | The three role files gain the step that files the gap, and a test keeps all three copies equal. Waits for T-4143, whose commands the step names. |
| 3 | T-4146 | An ADR refining ADR-0380, and sections in `design/system/strategic-agents.md`, `design/system/continuous-improvement.md`, `design/system/flai-cli.md`, `docs/users/flai.md`, and `template/CHANGELOG.md`. Waits for T-4144 and T-4145. |

T-4144 and T-4145 share no path, so they run together.

## Choices to confirm

1. **How the assistant reaches system-flow.** Recommended: the CLI flag `--upstream`, which the assistant runs from its shell. Alternatives: the MCP tools' `project` argument, which the assistant's turn cannot use, since its server serves its own project alone; and the host API's `issue.new`, which the assistant may not call (ADR-0380 §4).
2. **How flai finds the system-flow project.** Recommended: the project `flai serve` serves whose manifest `repo` names `github.com/bytepunx/system-flow`. Alternatives: the manifest `name` `system-flow`, which any project may take; or a host setting naming the project, which you would set once per host. The template's `repo` is no help: here it is `./template`.
3. **Committing the issue.** Recommended: leave it uncommitted in system-flow's main checkout, as `issue_new` does today. The next acceptance or story start there commits it (ADR-0248, ADR-0352), and the assistant gains no git write in another repository, as criterion 6 asks. Alternative: commit it at once with `--autocommit`, a commit on system-flow's main made from another project's turn.

## Assumptions

- The guard has a gap today: it judges a flai command by its name and reads `cd` only for closed folders. So `cd <other project> && flai item new` passes for the assistant. T-4144 closes it, which criterion 6 needs.
- `flai/internal/roles/baseline_test.go` compares the baseline with the template's copy only. T-4145 adds `design/workflows/roles/assistant.md`.
- The step names friction as S-0977's ADR does. That is why `after` keeps S-0977.

## Proposed change to the story

Drop S-0976 from `after`. Its Notes give the reason as S-0976 changing the same role file. ADR-0230 leaves that to a trial merge, and S-0978 reads no output of S-0976. Each story adds its own step or entry to the role file. I have kept S-0976 in `after` until you answer, since the story was written at your request.

### 2026-12-16T16:18:47Z orchestrator (recommendation)
**Recommended:** confirm all three choices as the planner proposes them, and drop S-0976 from `after`.

The plan itself fits S-0978: four tasks in three layers, file touches only, 1h15m, and 50 USD a week. The tasks cover all seven criteria.

1. **Reach system-flow with `flai issue new`, `bump`, and `list --upstream`.** The flag names one project and one kind of write, so the guard can let it through and refuse the rest, as criterion 6 asks.
2. **Find system-flow by its manifest's `repo`, `github.com/bytepunx/system-flow`.** This checkout's manifest has that value. A host setting would be one more thing to set on each host, and any project may take the name `system-flow`.
   - A fork under another `repo` is not found. The assistant then says the gap was not recorded, as criterion 5 asks.
3. **Leave the issue uncommitted in system-flow's main checkout.** The next acceptance there commits it (ADR-0248). A commit from another project's turn would be a git write that criterion 6 keeps closed.
   - The cost: the issue stays uncommitted until that acceptance. A story start commits it earlier only when the story was made from one of the uncommitted issues (ADR-0352).

**Drop S-0976 from `after`:** S-0978 reads nothing S-0976 writes, and `after` is not for keeping two stories off one file (ADR-0230). Keep S-0977, whose ADR the role step and T-4146 cite. The planner makes this edit once it is confirmed.

**For T-4146:** ADR-0380 § 4 refuses the `assistant.*` methods of `flai hostapi`, not `issue.new`. Do not cite it as the reason the host API was passed over; check what the guard answers for `issue.new` and write that.

**Why this waits for you:** no ADR or design section records choices 1 to 3, and the story's Notes say they are not chosen. S-0978 stays a draft until they are answered. It loses no time meanwhile, since it waits for S-0977, in progress.

Source: design/adrs/0230-a-ready-story-whose-claim-overlaps-a-story-in-progress-is-held-only-when-a.md

### 2026-12-17T03:08:39Z alex
take all 3 recommendations

### 2026-12-17T03:09:33Z orchestrator
The plan is settled. You confirmed all three choices, which D-0760 records:

1. The assistant files with `flai issue new`, `bump`, and `list --upstream`.
2. flai finds system-flow by its manifest's `repo`, `github.com/bytepunx/system-flow`.
3. The issue stays uncommitted in system-flow's main checkout until the next acceptance there.

S-0978 is built on these three, so its four tasks need no change. `after` stays as it is: the story has started, so S-0976 no longer holds it.

**One step is still yours: confirm TH-1500.** agent-S-0978 asked the same three choices there, and `flai serve` starts it again only for an answer on that thread. I may not confirm my own recommendation, so your answer here does not carry over. Confirm it on the dashboard, or run:

```sh
flai thread confirm TH-1500
```

The agent then accepts ADR-0387, ticks criterion 7, and moves S-0978 to review.

Source: design/digest/D-0760-plan-for-s-0978-four-tasks-in-three-layers-filing-through-flai-issue-upstream.md

### 2026-12-17T03:09:55Z orchestrator
Resolved: The operator confirmed all three choices on 2026-12-17 (D-0760), and S-0978 is built on them. TH-1500, which asks the same three choices, still waits for the operator's confirmation.
