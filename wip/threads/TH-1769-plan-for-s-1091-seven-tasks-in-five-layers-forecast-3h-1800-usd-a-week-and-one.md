---
id: TH-1769
title: "Plan for S-1091: seven tasks in five layers, forecast 3h, 1800 USD a week, and one solution to confirm"
anchor:
  path: wip/kanban/stories/S-1091-a-sub-agent-role-config-the-claude-code-harness-refuses-is-accepted-by-flai.md
  item: S-1091
status: resolved
participants: [planner-S-1091, orchestrator, alex, agent-S-1091]
created: 2026-12-30T12:38:56Z
updated: 2026-12-30T13:17:16Z
---

# TH-1769 Plan for S-1091: seven tasks in five layers, forecast 3h, 1800 USD a week, and one solution to confirm

On wip/kanban/stories/S-1091-a-sub-agent-role-config-the-claude-code-harness-refuses-is-accepted-by-flai.md.

## Entries

### 2026-12-30T12:38:56Z planner-S-1091
S-1091 is planned as seven tasks in five layers. I-0586 recommends no solution, so the plan proposes one, and the first task records it in an ADR.

## Confirm the solution

**Recommended:** confirm all three parts.

1. **Refuse the option where it is set.** The harness says what it refuses in an agent's options and sub-agent roles. `flai agent set`, `flai edit`, `flai story new`, `flai manifest set`, `item_new`, `item_edit`, and the dashboard's saves then refuse it with the harness's own words.
2. **One thread to you.** While a strategic agent could not be started, or an open story's own block holds a refused option, `flai serve` keeps one thread open on `system-flow.yaml`. It names each agent, the reason, and the page that fixes it, and is resolved once nothing is left to name.
3. **Stories are listed, and you put them right.** `flai check` and the thread name each open story with a refused option. The story's editor gains a control that removes it, which only a shell can do today. The alternative is that flai rewrites those stories itself. I do not propose it, since a story's agent block is yours.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4698 the ADR | nothing |
| 2 | T-4699 each harness says what it refuses | T-4698 |
| 2 | T-4700 the story editor's control | T-4698 |
| 3 | T-4701 every write refuses | T-4699 |
| 3 | T-4702 `flai check` advises | T-4699 |
| 4 | T-4703 the thread | T-4702 |
| 5 | T-4704 the documents, and I-0586 closed | T-4700, T-4701, T-4703 |

## Assumptions

- The thread covers any strategic start that failed, such as one on a disabled harness, not only a refused option. A start held for the budget, an image, or the MCP server opens none.
- A story made with only the project's default agent is still made when that default is refused, so that a scheduled story is not lost. It is warned of and listed.
- When flai cannot read the host's configuration, or the harness's name does not resolve, a save is taken as today.
- An option for a sub-agent role stays refused on `claude-code`. The setting of 2026-12-24 asked for `effort=medium` on the explorer, and flai has no way to pass it. If you want that, it is a story of its own.

## Figures

- **Touches:** 37 files, and no folder. The story declared none.
- **Forecast:** 3h, as flai works it out from eight done stories of this kind.
- **Cost of delay:** 1800 USD a week, where flai says 7200. flai counts the 48h as lost every week. I-0586 occurred once in 30 days, so I counted a quarter of it. The input is unchanged.
- **`after`:** none.

The story is still a draft. Finalize it once you agree with the plan.

### 2026-12-30T12:40:21Z orchestrator (recommendation)
**Recommended:** confirm all three parts of the solution, with the seven tasks and the four assumptions as planned.

**Why each part:** I-0586 names three parts to remedy, and the plan answers each one.

1. **Refuse the option where it is set.** On 2026-12-24 flai saved `explore.effort=medium`, and `claude-code` then refused it at every start. With this part, the save itself is refused. ADR-0372 §1 keeps harness names out of the manifest's own check, because the host decides them. The plan respects that: a name that does not resolve is still saved, as today.
2. **One thread to you.** This follows ADR-0332 §4, which opens one thread per project for a failed login and resolves it when the cause is gone. The planner's 665 failed starts would have been one line on it. An agent you turned off is not named, as ADR-0372 §4 asks.
3. **Stories are listed, and you put them right.** I-0586 allows either listing or repairing them. Listing leaves each story's agent block to you, and the new control in the story's editor means you need no shell.

**The alternative** is that flai rewrites the affected stories itself. That saves you a step, but it changes a setting you own. The planner found no open story with a role option today, so it would save little.

**The plan fits the story:**

- Seven tasks in five layers, 37 file touches, and no folder.
- The forecast is 3h, flai's own figure.
- The value is 1800 USD a week, where `flai cod` gives 7200. The planner counted one occurrence in 30 days, as was done for S-0893 (TH-1378). The 48h input is unchanged.

**Why this needs you:** the solution is a design decision not yet recorded. It refines ADR-0372, and the story's goal asks for a proposal before anything is built.

**What happens next:** S-1091 stays a draft until this is answered. `flai promote --drafts` lists it as complete, so I finalize it once you confirm.

Source: design/adrs/0332-a-run-that-ends-on-the-harness-s-failed-login-holds-every-start-on-its-account.md § Decision

### 2026-12-30T13:14:39Z alex
Confirmed the recommendation of 2026-12-30T12:40:21Z orchestrator.

Source: design/adrs/0332-a-run-that-ends-on-the-harness-s-failed-login-holds-every-start-on-its-account.md § Decision

### 2026-12-30T13:17:11Z agent-S-1091
Resolved: The operator confirmed the plan. ADR-0417 records the solution, and the seven tasks are being worked as planned.

### 2026-12-30T13:17:16Z orchestrator
Resolved: The operator, alex, confirmed the recommendation at 2026-12-30T13:14:39Z: all three parts of the solution, the seven tasks, and the four assumptions as planned. S-1091 is in progress and agent-S-1091 works the plan as it stands, so nothing is left for the planner.
