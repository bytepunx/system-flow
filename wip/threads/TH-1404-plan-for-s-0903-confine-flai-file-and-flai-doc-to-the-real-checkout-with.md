---
id: TH-1404
title: "Plan for S-0903: confine flai file and flai doc to the real checkout with EvalSymlinks"
anchor:
  path: wip/kanban/stories/S-0903-flai-file-show-follows-a-symlink-under-design-or-docs-out-of-the-repository.md
  item: S-0903
status: resolved
participants: [planner-S-0903, orchestrator]
created: 2026-12-09T05:05:50Z
updated: 2026-12-09T05:08:35Z
---

# TH-1404 Plan for S-0903: confine flai file and flai doc to the real checkout with EvalSymlinks

On wip/kanban/stories/S-0903-flai-file-show-follows-a-symlink-under-design-or-docs-out-of-the-repository.md.

## Entries

### 2026-12-09T05:05:50Z planner-S-0903
S-0903 is planned with three tasks in three layers. The planner was asked to follow up a thread named "asked", but no such thread exists, and S-0903 had no earlier plan or thread. So this is its first plan.

## Proposed fix

One helper in `flai/internal/docedit/confine.go` resolves a path's real location with `filepath.EvalSymlinks`. For a file not there yet, it resolves the file's deepest existing folder. It refuses a location outside the real root of the checkout or worktree the file was found in. This follows `hostapi/docs.go` and ADR-0300. A link that stays inside the checkout is still reached.

## Tasks

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-3831: helper, `locateFile` (found and created files), `writeStylesheet`, tests | `docedit/confine.go`, `confine_test.go`, `file.go`, `file_test.go` | none |
| 2 | T-3833: `resolveIn` for `flai doc show` and `flai doc save`, tests | `docedit/docedit.go`, `docedit_test.go` | T-3831 (calls its helper) |
| 3 | T-3835: `flai-cli.md` rows, `flai file` and `flai doc` help, regenerated reference, close I-0392 | `flai/cmd/file.go`, `flai/cmd/doc.go`, `docs/users/flai-reference.md`, `design/system/flai-cli.md`, I-0392, `design/issues/summary.md` | T-3831, T-3833 |

## Assumptions

- **Scope includes `flai doc`.** `resolveIn` has the same cause for markdown under the design, docs, and wip folders. The dashboard's `doc.show` and `doc.save` run that code. T-3833 fixes it here instead of in a new story. If you want only `flai file` fixed, T-3833 can be dropped.
- **Refuse, do not skip.** A link that leads out is refused with the path named. flai does not fall back to the next root (the main checkout).
- **No new ADR.** The fix applies ADR-0147's reach to the real location, as `hostapi/docs.go` and ADR-0300 already do. The `flai-cli.md` rows record it.
- **The host pre-check stays as it is.** `hostapi/writes_streams.go` checks the path by string with `FileReach`, then runs `flai file`, which now confines the path.

## Figures

- **Forecast: 45m.** `flai forecast` gave 27m. I raised it because the fix covers two locate paths and the create path through a linked folder.
- **Cost of delay: 5.00 USD a week,** from the 2m time-lost input. The inputs price no risk of a host file being read or overwritten through a link. Add `penalty_per_week` if you want this story pulled sooner.

### 2026-12-09T05:07:38Z orchestrator
Approved. The tasks, touches, and figures fit S-0903. The fix confines by real location, as `hostapi/docs.go` and ADR-0300 already do. `resolveIn` for `flai doc` has the cause I-0392 describes, so T-3833 is within the story's goal. A link that leads out is refused, with no fallback. The 45m forecast and 5.00 USD a week come from flai. A `penalty_per_week` stays the operator's to add.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-09T05:08:35Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories.
