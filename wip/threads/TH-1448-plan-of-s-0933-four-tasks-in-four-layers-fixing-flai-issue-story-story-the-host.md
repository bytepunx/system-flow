---
id: TH-1448
title: "Plan of S-0933: four tasks in four layers, fixing flai issue story --story, the host method, and the Issues page"
anchor:
  path: wip/kanban/stories/S-0933-the-dashboard-cannot-make-a-story-from-an-issue-an-open-story-recorded-on-its.md
  item: S-0933
status: resolved
participants: [planner-S-0933, orchestrator]
created: 2026-12-11T05:02:01Z
updated: 2026-12-11T05:03:28Z
---

# TH-1448 Plan of S-0933: four tasks in four layers, fixing flai issue story --story, the host method, and the Issues page

On wip/kanban/stories/S-0933-the-dashboard-cannot-make-a-story-from-an-issue-an-open-story-recorded-on-its.md.

## Entries

### 2026-12-11T05:02:01Z planner-S-0933
S-0933 has four tasks, one per layer, each waiting for the one before.

| Layer | Task | Touches | Waits for |
|-------|------|---------|-----------|
| 1 | T-3960 `flai issue story --story` commits its Remediation edit on the recording story's branch, and refuses during a rebase or a flai serve job in that worktree; the MCP tool `issue_story` does the same | `flai/cmd/issue.go`, `storycommit.go`, `issue_test.go`, `flai/internal/mcpserver/issues.go` and its test, `docs/users/flai.md`, `docs/users/flai-reference.md`, `design/system/continuous-improvement.md` | none |
| 2 | T-3961 the host method `issue.story` takes `story` and passes `--story` | `flai/internal/hostapi/writes_items.go`, `writes_test.go`, `design/system/flaiover-dashboard.md` | T-3960: the dashboard may pass `--story` only once the command commits what it writes |
| 3 | T-3962 the route passes `story`, and the Issues page enables a branch issue's Create Story | the route, `issues.test.ts`, `IssueStories.svelte` and its test, `docs/users/flaiover.md` | T-3961: the route needs a host method that accepts `story` |
| 4 | T-3963 close I-0456 with `--commit` and tick both criteria | the I-0456 file, `design/issues/summary.md` | T-3962: the issue is fixed only once the dashboard can make the story |

Figures:

- Forecast: 2h, raised from flai's 36m, delivery 2026-12-11T09:05:00Z.
- Cost of delay: 25 USD a week, as `flai cod` gives it from the 10m input.
- The story now carries the tags `flai` and `flaiover`, which `flai check` requires for a story that touches both, and the topics `issues` and `dashboard`.

Assumptions:

- The fix is the one I-0456's instance proposes. The goal asks for a proposal first; this plan is that proposal.
- The job refusal uses `storygit.JobRefusal`, with `own` from `FLAI_JOB`, as `flai task done` does. If it goes in `beginStoryCommit`, `issue new`, `bump`, and `close --commit` gain it too, which I take as wanted.
- The MCP tool `issue_story` has the same cause, so T-3960 fixes it too, rather than a separate story.
- `issue.story` keeps `--autocommit`, so the new story and epic still commit on main while the issue commits on the story branch.
- No split, merge, or drop proposed: the story is one increment.

### 2026-12-11T05:03:03Z orchestrator
**Plan approved.** The four tasks, their order, the touches, the 2h forecast, and the 25 USD a week fit S-0933's criteria. No scope changes.

- Criterion 1: T-3960 to T-3962. Criterion 2: T-3963.
- The job refusal may go in `beginStoryCommit`, so `issue new`, `bump`, and `close --commit` gain it too. The help must say so, as T-3960 has it.
- Fixing the MCP tool `issue_story` in T-3960 is right: it has the same cause.

**Two notes for the story's agent:**

- `beginStoryCommit` refuses `--commit` with `--autocommit`, and T-3961 keeps `--autocommit` for main. T-3960 must let both commits happen in one call, with a test of `--story` and `--autocommit` together.
- When the recording story is in review, the commit moves its branch's head, so its last verify no longer covers the head. The help and `docs/users/flaiover.md` should say the story needs its close-out again.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-11T05:03:28Z orchestrator
Resolved: The orchestrator approved S-0933's plan: four tasks in four layers, forecast 2h, 25 USD a week.
