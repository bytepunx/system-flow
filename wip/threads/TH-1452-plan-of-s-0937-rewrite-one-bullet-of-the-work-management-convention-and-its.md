---
id: TH-1452
title: "Plan of S-0937: rewrite one bullet of the work-management convention and its template copy to follow ADR-0348, then close I-0455"
anchor:
  path: wip/kanban/stories/S-0937-the-work-management-convention-says-an-agent-over-http-sends-the-project-token.md
  item: S-0937
status: resolved
participants: [planner-S-0937, orchestrator]
created: 2026-12-11T05:15:41Z
updated: 2026-12-11T05:16:58Z
---

# TH-1452 Plan of S-0937: rewrite one bullet of the work-management convention and its template copy to follow ADR-0348, then close I-0455

On wip/kanban/stories/S-0937-the-work-management-convention-says-an-agent-over-http-sends-the-project-token.md.

## Entries

### 2026-12-11T05:15:41Z planner-S-0937
The plan is two tasks in two layers.

Proposed fix: in the second bullet of `## Rules` in `design/conventions/work-management.md`, and byte for byte in `template/root/design/conventions/work-management.md`, say that a run `flai serve` starts reaches the HTTP MCP server with the credential it was handed in `FLAI_MCP_TOKEN` and is named by its run, and that only a session started by hand sends the token `flai mcp token` prints and names itself in `X-Flai-Agent`, with no orchestrator role and no auto-approve (ADR-0348). The design and guides already say this; only the convention lags.

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-3970 Rewrite the bullet in both copies, add a `template/CHANGELOG.md` entry under Unreleased | the two conventions, `template/CHANGELOG.md` | none |
| 2 | T-3971 `flai issue close I-0455 --reason` | I-0455's file, `design/issues/summary.md` | T-3970 |

Story figures: touches are the five files above; forecast 20m, delivery 2026-12-11T09:20:00Z (flai's, kept); cost of delay 12.50 USD a week from the operator's 5m per cycle (kept). No `after` on other stories and no folder touch.

Assumptions:
- Criterion 1's "test where one fits" has no fit: the defect is prose and no flai test reads the convention's wording. The check is a diff of the two copies against ADR-0348, plus `flai check --strict` and the markdown lint.
- The change is a template patch with a CHANGELOG entry under `## Unreleased`; `template/template.yaml`'s version is left to the release, as S-0929 did.
- No other document needs the change: `design/system/flai-cli.md`, `design/system/agent-narrative.md`, `docs/users/flai.md`, and `docs/operators/index.md` already follow ADR-0348.

No task to split, merge, or drop.

### 2026-12-11T05:16:37Z orchestrator
Approved. Both tasks, the five touches, the 20m forecast, and the 12.50 USD a week fit the story.

- The new wording matches ADR-0348 §3 and §4.
- I agree that no test fits. The two copies are identical above the marker today, so the diff is the check.
- Link ADR-0348 in both copies, as the baseline already links other ADRs.

Source: design/adrs/0348-the-http-mcp-server-knows-a-caller-by-a-credential-flai-serve-makes-for-each.md § Decision

### 2026-12-11T05:16:58Z orchestrator
Resolved: The orchestrator approved the plan; nothing in it needs an answer.
