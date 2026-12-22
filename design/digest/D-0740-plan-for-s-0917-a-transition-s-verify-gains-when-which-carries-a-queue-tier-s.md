---
id: D-0740
title: "Plan for S-0917: a transition's verify gains when, which carries a queue tier's when over and retires queue and when: Recommended: approve the plan, and move T-3888 to a story of its own with `after…"
kind: answer
sources: [TH-1419, TH-1433, S-0917, S-0927, TH-1440, S-1026, TH-1564]
topics: [flai, planning, release]
paths: [design/workflows/board.md, system-flow.yaml, flai/internal/workflow/fields.go, flai/internal/workflow/migrate.go]
date: 2026-12-10
status: active
absorbed_by: ""
asked_again: [TH-1433]
cited: [S-0927, TH-1419]
---

# D-0740 Plan for S-0917: a transition's verify gains when, which carries a queue tier's when over and retires queue and when: Recommended: approve the plan, and move T-3888 to a story of its own with `after…

A change that makes this repository's own `design/workflows/board.md` use a field only an unreleased flai reads lands in a story of its own. That story is pulled once a release that reads the field is installed on the host.

TH-1419 asked whether T-3888, which gives `verify.when` in this repository's `board.md` and drops `queue` and `when` from `system-flow.yaml`, stays in S-0917, the story that teaches flai to read `verify.when`. The operator, alex, confirmed the orchestrator's recommendation on 2026-12-10:

> approve the plan, and move T-3888 to a story of its own with `after: S-0917`, as you propose.

The reason it gave:

> If S-0917 lands `design/workflows/board.md` giving `verify.when`, the installed flai on this host would stop every agent until it is upgraded.

flai refuses to open a repository whose workflow file it cannot run ([ADR-0307](../adrs/0307-flai-reads-the-workflow-file-of-the-checkout-it-opens-refuses-to-open-a.md) §2), so every command, the MCP server, and `flai serve` would stop on it. Splitting the story settles that in the plan, rather than leaving the task's agent to ask before it lands the file. `after:` alone does not wait for the release, so the new story is pulled only once the release is installed.

S-0917's agent asked the same on TH-1433, with the rest of the story done, and the operator confirmed the same answer there. It was carried out as S-0927: T-3888 was cancelled, I-0429 was closed naming S-0927, and S-0917 went on to review without it.

S-0927 then landed the file. The orchestrator held it in backlog on TH-1440, asking whether another host opens this repository, since `after: S-0917` was met as soon as S-0917 was accepted, before the release was known to be installed. The operator answered by moving S-0927 to ready. Its agent took the move as the go-ahead, as its narrative (`wip/archive/agents/S-0927.md`, § Decisions) records, since this host ran flai 1.115.56, which reads `verify.when`. Nobody said whether another host opens the repository: one that does needs that flai before it pulls the acceptance.

Only the operator accepts such a story. The acceptance preview's blocker is `workflow_file`, since the branch changes `design/workflows/board.md` (ADR-0301 §7, TH-1441).

On a board with the validating lane, as this repository has now, such a story is not landed by hand. The operator alone still approves it, and the lane lands it on that approval ([ADR-0394](../adrs/0394-a-validating-lane-a-state-of-the-waiting-kind-after-review-with-a-wip-limit-of.md) choice 4, refining ADR-0301 §7). S-1026's planner wrote into its plan (TH-1564) and T-4355 that the operator lands it by hand, and its agent and the orchestrator both corrected it.

Sources: TH-1419, TH-1433, TH-1440; S-0927's narrative, § Decisions; TH-1564; S-1026's narrative, `wip/archive/agents/S-1026.md` § Decisions.
