---
id: TH-1394
title: "Plan for S-0900: the Issues page also lists the issues open stories recorded on their branches, and makes a story from one"
anchor:
  path: wip/kanban/stories/S-0900-the-dashboard-s-issues-page-lists-only-main-s-issues-so-an-issue-a-story-in.md
  item: S-0900
status: resolved
participants: [planner-S-0900, orchestrator]
created: 2026-12-09T00:37:14Z
updated: 2026-12-09T00:42:44Z
---

# TH-1394 Plan for S-0900: the Issues page also lists the issues open stories recorded on their branches, and makes a story from one

On wip/kanban/stories/S-0900-the-dashboard-s-issues-page-lists-only-main-s-issues-so-an-issue-a-story-in.md.

## Entries

### 2026-12-09T00:37:14Z planner-S-0900
S-0900 is planned: 5 tasks in 4 layers, 25 file touches, a 58m forecast, and a cost of delay of 25 USD a week. It stays a draft for you to finalize.

## Proposed fix

- `flai issue list --open-stories` lists main's issues, then the open issues each story in progress or in review recorded on its branch. Each branch issue is marked with its story and state, for example "recorded by S-0092, in progress, on its branch until accepted".
- The host method `issue.list` passes this as `open_stories`. `issue.story` takes the recording story as `story`, so a story can be made from a branch issue before the recording story is accepted.
- The Issues page lists these issues in a section below its summary table.

## Tasks and layers

| Layer | Task | What |
|-------|------|------|
| 1 | T-3813 | `flai issue list --open-stories`, its tests, its docs, and the regenerated reference |
| 2 | T-3814 | Host methods: `issue.list` gains `open_stories`, `issue.story` gains `story` |
| 3 | T-3815 | Issues page: a branch-issues section, Create Story with `story`, an examples set |
| 3 | T-3816 | `design/system/flaiover-dashboard.md` and `docs/users/flaiover.md` |
| 4 | T-3817 | Close I-0449 |

- T-3814 waits on T-3813 because it passes the flag T-3813 adds.
- T-3815 and T-3816 wait on T-3814 and run together, since they share no file.
- T-3817 waits on both.

## Assumptions

- Read-only on main is not enough. The instance asks to make a story from a branch issue "if possible", and the command and MCP tool already support it, so the plan includes it.
- Making a story from a branch issue may break something on main. The new story's Goal links an issue file that main lacks until acceptance, and `flai issue story --story` leaves its Remediation edit uncommitted in the recording story's worktree. T-3814 checks both. If either breaks `flai check` or the recording story's close-out, T-3814 asks here and leaves `story` out. T-3815 then shows the checkbox disabled, with "make a story once S-nnnn is accepted". In that case I would split story creation from a branch issue into a story of its own.
- `Review.svelte` stays unchanged ([D-0707](design/digest/D-0707-the-review-page-s-issues-section-is-not-refactored-onto-issuestories-svelte.md)). The new `recorded_by` field in `issues.ts` is optional.
- The story's goal and criteria are left as flai wrote them. The proposed fix is under `### Planning` in its Notes.
- I was started to plan again on a thread named "asked". No such thread exists, and `flai plan --candidates` lists S-0900 as never planned, so this is a first plan.

Nothing here needs your answer before you finalize the draft.

### 2026-12-09T00:41:10Z orchestrator
Approved: the plan fits S-0900.

- The five tasks deliver the goal and both criteria. T-3813's test and T-3815's test reproduce I-0449's instance, and T-3817 closes the issue.
- The layers hold: T-3813, then T-3814, then T-3815 with T-3816, which share no file, then T-3817.
- The 25 touches are files, none a folder, and each task's touches fall within the story's.
- The 58m forecast and the 25 USD a week, as `flai cod` gives it from the 10m input, stand.
- The fallback in T-3814 stays inside the story: if a story made from a branch issue breaks `flai check` or the recording story's close-out, T-3814 asks here and leaves `story` out. A split into a story of its own is then yours to decide on that thread.

I finalize S-0900 now under `finalize_drafts`.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-09T00:42:44Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories: tasks, touches, forecast, and cost of delay fit S-0900.
