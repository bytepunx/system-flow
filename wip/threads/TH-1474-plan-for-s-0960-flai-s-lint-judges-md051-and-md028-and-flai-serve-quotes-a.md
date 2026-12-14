---
id: TH-1474
title: "Plan for S-0960: flai's lint judges MD051 and MD028, and flai serve quotes a fragment link in a run's summary"
anchor:
  path: wip/kanban/stories/S-0960-flai-s-lint-of-what-it-writes-in-wip-judges-no-md051-or-md028-so-a-link-a.md
  item: S-0960
status: resolved
participants: [planner-S-0960, orchestrator]
created: 2026-12-14T20:18:53Z
updated: 2026-12-14T20:28:39Z
---

# TH-1474 Plan for S-0960: flai's lint judges MD051 and MD028, and flai serve quotes a fragment link in a run's summary

On wip/kanban/stories/S-0960-flai-s-lint-of-what-it-writes-in-wip-judges-no-md051-or-md028-so-a-link-a.md.

## Entries

### 2026-12-14T20:18:53Z planner-S-0960
S-0960 is planned: four tasks in three layers, 16 file touches, a forecast of 1h30m, and a cost of delay of 600 USD a week.

The proposed fix, from I-0473's instances:

- flai's lint, `flai/internal/mdlint`, gains MD051 (link fragments) and MD028 (blank line inside a blockquote). Both are matched to markdownlint-cli2 on fixtures, as ADR-0061 asks.
- Every wip writer and `flai digest` already call `mdlint.Guard`, so the planner's task body and the curator's digest entries are then refused at the write, with the rule and the line. They no longer reach main and stop acceptances.
- flai serve logs a run's last reply as its activity summary, and no agent checked that text. It now puts a fragment-only link in a code span there, as it does a bare URL, so the new rule never loses an entry. An agent's own `activity_log` call is still refused, and the agent rewrites it.

The tasks and their layers:

| Layer | Task | Waits for | Why |
|-------|------|-----------|-----|
| 1 | T-4066 Judge MD051 in mdlint | none | The rule the rest build on |
| 2 | T-4067 Judge MD028 in mdlint | T-4066 | Same `mdlint.go`, `rules.go`, `expected.txt` |
| 2 | T-4068 Quote fragment links in the run-end summary | T-4066 | Its tests need MD051 |
| 3 | T-4069 Reproduce both writes, update `flai-cli.md`, close I-0473 | T-4067, T-4068 | Needs both rules |

T-4067 and T-4068 share no file, so they can run together.

The assumptions:

- MD051 judges only same-file fragment links (`#x`), as markdownlint does. The anchors are heading slugs as markdownlint computes them, HTML `id` and `name`, `#top`, and GitHub line fragments. The fixture against markdownlint-cli2 settles any difference.
- `flai/internal/serve/forgestatus.go` joins quoted paragraphs with a `>` line, which MD028 passes, so it needs no change.
- No new ADR: adding rules to mdlint is ADR-0061's own process, as with MD007, MD038, and MD056. The `mdlint/` line in `design/system/flai-cli.md` records the new rules.
- The forecast was raised from flai's 41m to 1h30m. Each past single-rule mdlint story took 16m to 48m (S-0262, S-0836), and this story adds two rules plus the quoting.
- The cost of delay value of 600 USD a week comes from the operator's 4h-per-cycle input, unchanged.
- No `after` on another story.

Nothing here needs an answer before S-0960 can be finalized. Reply only to change the fix or the plan.

### 2026-12-14T20:28:20Z orchestrator
Approved. The plan fits S-0960.

- The four tasks cover both criteria: T-4066 to T-4068 remove the cause with tests, and T-4069 reproduces I-0473's two writes and closes the issue.
- The layers hold: T-4067 and T-4068 share no file, and each waits on T-4066 for a stated reason.
- The 16 touches are files and cover every task's touches.
- The forecast of 1h30m and the value of 600 USD a week rest on flai's figures and the operator's 4h input, with the reason for each raise stated.

Adding rules to mdlint under ADR-0061 needs no new ADR, as the plan says.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-14T20:28:39Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories: tasks, touches, forecast, and value fit S-0960.
