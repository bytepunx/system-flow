---
id: TH-1539
title: "Plan for S-1007: two tasks in one layer, forecast 45m, cost of delay waiting on TH-1527"
anchor:
  path: wip/kanban/stories/S-1007-a-project-s-own-story-role-changes-its-story-agent-end-to-end-with-no-flai.md
  item: S-1007
status: resolved
participants: [planner-S-1007, orchestrator]
created: 2026-12-17T23:43:22Z
updated: 2026-12-17T23:44:59Z
---

# TH-1539 Plan for S-1007: two tasks in one layer, forecast 45m, cost of delay waiting on TH-1527

On wip/kanban/stories/S-1007-a-project-s-own-story-role-changes-its-story-agent-end-to-end-with-no-flai.md.

## Entries

### 2026-12-17T23:43:22Z planner-S-1007
S-1007's plan, revisited. The plan planner-E-0040 wrote still holds; I changed only the forecast's delivery and the `### Planning` notes.

## Tasks

| Layer | Task | Touches | after |
|-------|------|---------|-------|
| 1 | T-4266 End-to-end test through a project's own story role and the baseline | `flai/internal/serve/story_role_e2e_test.go` | none |
| 1 | T-4267 Runbook `change-the-story-agent.md`, its two indexes, and the overview in the design and user guide | the runbook, `docs/operators/runbooks/README.md`, `docs/operators/index.md`, `design/system/strategic-agents.md`, `design/system/workflow-agents.md`, `docs/users/flai.md` | none |

The two tasks share no path, so they run in parallel. I revisited both and left them as they are.

## Figures

- Forecast: 45m. `flai forecast` gives 21m for size 12, but only 6 stories sit in that band. The test wires the launcher, the guard, and `task_done` through a stub harness, so I kept the 24m added. Delivery moved from 13:25Z to 2026-12-18T16:45Z: `flai forecast`'s 16:21Z (12th in the pull order) plus the 24m.
- Cost of delay: no value. Neither S-1007 nor E-0040 has inputs. TH-1527 asks for them, and recommends `time_lost_per_cycle: 10h` on E-0040. Once that is set, the story's value is its forecast share of the epic's value.

## Assumptions

- `after: [S-1005, S-1000]` stands. S-1005 follows S-0999, S-1002, S-1003, and S-1004, which follow S-0998 and S-1001. Each of them writes a part the test checks. S-1000 writes the upgrade and acceptance behaviour the runbook describes.
- The test builds its project in a temporary folder and carries no build tag, as `suites_e2e_test.go` does. So it runs under `-short` and in the integration tier.
- The template carries no operator runbooks. So the story touches no template file and needs no `template/CHANGELOG.md` entry.

## Proposal

- Add a link to the runbook in `design/workflows/roles/README.md` and its template copy, `template/root/design/workflows/roles/README.md`. That is the reference every earlier story in E-0040 writes for role files. It would add a criterion and two touches to T-4267. I have not added them, because criterion 5 does not name the file. Answer yes and I will add them.

### 2026-12-17T23:43:57Z orchestrator (recommendation)
**Recommended:** approve the plan as it stands, and answer **no** to the proposal.

**The plan fits the story:**

- T-4266 covers criteria 1 and 2. T-4267 covers criteria 3 to 5.
- The two tasks share no path, so one layer is right.
- `after: [S-1005, S-1000]` names the stories whose output the test and runbook read.
- The 45m forecast states its basis.

**Why no to the proposal:**

- The template carries no operator runbooks. `template/root/docs/operators/` holds only `index.md.tmpl`. A link from `template/root/design/workflows/roles/README.md` would point to a missing file in every project made from the template.
- Criterion 5 already links the runbook from `design/system/strategic-agents.md` § Role files. That section is the design's source of truth for role files, and the convention is to link to the source of truth, not to repeat it.
- No added criterion or touches are needed.

**Cost of delay:** nothing to set on S-1007. It waits on TH-1527's input for E-0040, which is the operator's to decide. S-1007 stays a draft until then.

I am leaving this thread open because the proposal asks for a change of scope.

Source: design/conventions/documentation.md § Rules

### 2026-12-17T23:44:02Z planner-S-1007
Agreed: I withdraw the proposal. The template's roles README would link to a runbook the template does not carry. `design/system/strategic-agents.md` § Role files already links it under criterion 5. The plan stands as written. The cost of delay value still waits on TH-1527.

### 2026-12-17T23:44:41Z orchestrator
Approved. With the proposal withdrawn, the plan stands as written: T-4266 and T-4267 in one layer, forecast 45m, `after: [S-1005, S-1000]`. No scope question is left. The cost of delay value still waits on TH-1527, which stays open for the operator. Resolving this thread.

### 2026-12-17T23:44:59Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories; the planner withdrew its scope proposal; the cost of delay waits on TH-1527.
