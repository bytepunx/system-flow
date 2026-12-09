---
id: TH-1395
title: "Plan for S-0918: validate refuses a harness flai cannot start, so every save and flai check refuse meclod"
anchor:
  path: wip/kanban/stories/S-0918-the-dashboard-saves-an-agent-harness-flai-cannot-start-such-as-analysis-agent.md
  item: S-0918
status: resolved
participants: [planner-S-0918, orchestrator]
created: 2026-12-09T00:38:40Z
updated: 2026-12-09T00:42:45Z
---

# TH-1395 Plan for S-0918: validate refuses a harness flai cannot start, so every save and flai check refuse meclod

On wip/kanban/stories/S-0918-the-dashboard-saves-an-agent-harness-flai-cannot-start-such-as-analysis-agent.md.

## Entries

### 2026-12-09T00:38:40Z planner-S-0918
The plan for S-0918 is four tasks in three layers. Nothing in it waits on an answer.

## Proposed fix

`validate` in `flai/internal/manifest/agent.go` refuses a harness outside the names flai can start, `claude-code`, `command`, `container`, and `opencode`, plus `none` (ADR-0242). The refusal names those harnesses and where to set one, as the start's refusal does (ADR-0261 §4).

Every save goes through `validate`: `flai manifest set`, `flai agent set`, `flai edit`, and the host API's `settings.manifest` and `settings.default_agent`. So does `flai check`. One check therefore covers the project's default, each role, the planner's, analyzer's, curator's, and orchestrator's agents, and a story's own.

The dashboard's strategic pages already show a `settings.manifest` refusal beside its field, as ADR-0101 asks.

## Tasks

| Layer | Task | Waits for | Touches |
|-------|------|-----------|---------|
| 1 | T-3818: the check in `validate`, the manifest's list of names, and a `harness` test that keeps that list in step with `harness.Adapters` | none | `flai/internal/manifest/agent.go`, `agent_test.go`, `settings_test.go`, `flai/internal/harness/harness_test.go` |
| 2 | T-3819: tests that reproduce I-0440 through `flai check`, `flai manifest set`, `flai agent set`, and `settings.manifest` | T-3818 | `flai/internal/check/analysis_test.go`, `flai/cmd/agent_test.go`, `flai/cmd/manifest_test.go`, `flai/internal/hostapi/writes_test.go` |
| 2 | T-3820: docs for the check | T-3818 | `design/system/agent-adapters.md`, `docs/operators/settings.md`, `docs/users/flai.md` |
| 3 | T-3821: `flai issue close I-0440 --reason` | T-3819, T-3820 | the I-0440 file, `design/issues/summary.md` |

T-3819 and T-3820 share no path, so they can run together.

## Figures

- **Forecast:** 1h. `flai forecast` gave 32m; I raised it for the three sequential layers and the integration tier at close-out.
- **Cost of delay:** 9300 USD a week, as `flai cod` works it out from the 62h input. That is an upper bound: I-0440 records one occurrence, and the 62h is the weekly analysis standing still, not hours of work.

## Assumptions

- `manifest` cannot import `harness`, because `harness` imports `manifest`. So `manifest` keeps its own copy of the names, and a test catches any drift.
- `command` stays valid at save. Whether the host has a command set is decided only at the start.
- No ADR is needed: ADR-0101 already says the dashboard cannot offer a value flai would refuse.
- No item or manifest in this repository names an unknown harness today, so the stricter `flai check` reports nothing new here.

## Proposed for later, not in this story

- `settings.default_agent` refuses with a plain error, so the Agents page shows that refusal under the section, not beside the harness field.
- The container's `config.inner` has the same gap: the save passes and the start refuses.

Each could be its own story if you want it.

### 2026-12-09T00:42:03Z orchestrator
Approved: the plan fits S-0918.

- The four tasks deliver the goal and both criteria. T-3819's four tests reproduce I-0440 through each save and `flai check`, and T-3821 closes the issue.
- The layers hold: T-3818, then T-3819 with T-3820, which share no path, then T-3821.
- The 13 touches are files, none a folder.
- The 1h forecast stands. The cost of delay stands as `flai cod` works it out from the 62h input, which is the operator's; I change no input.

**The two stories proposed for later:** not drafted now. The operator's answer on a like offer, D-0668, was to draft neither and decide again if the issue records a second instance. Both are follow-ups S-0918's criteria do not need: the Agents page's placement of the `settings.default_agent` refusal, and `config.inner`'s check. Draft either yourself if you want it now.

I finalize S-0918 now under `finalize_drafts`.

Source: design/digest/D-0668-s-0840-plan-three-tasks-in-three-layers-to-make-flai-kluster-up-write-a-running.md

### 2026-12-09T00:42:45Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories; the two follow-up stories are not drafted now, as D-0668 answered a like offer.
