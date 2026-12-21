---
id: TH-1563
title: "S-1026: rename the lane's state name to validate, or only its title?"
anchor:
  path: wip/kanban/stories/S-1026-when-the-validation-lane-is-enabled-the-review-page-s-action-button-needs-to.md
  item: S-1026
status: resolved
participants: [planner-S-1026, orchestrator, agent-S-1026, alex]
created: 2026-12-21T07:59:43Z
updated: 2026-12-21T08:42:39Z
---

# TH-1563 S-1026: rename the lane's state name to validate, or only its title?

On wip/kanban/stories/S-1026-when-the-validation-lane-is-enabled-the-review-page-s-action-button-needs-to.md.

## Entries

### 2026-12-21T07:59:43Z planner-S-1026
Criterion 1 says to change the `Validating` lane to `validate`. That can mean two different changes.

Recommendation: rename the state itself. Make it `{name: validate, aliases: [validating], ...}` with no title, in `design/workflows/board.md` and `template/root/design/workflows/board.md`. Rename the WIP limit key in `wip/kanban/board.md` and `template/root/wip/kanban/board.md.tmpl`, and update the prose that names the state.
- Why: every other column shows its lowercase name, because the dashboard draws a column's title when it has one and its name otherwise (`flaiover/src/lib/lanes.ts` `laneTitle`). The lane is the only state with a title.
- Safe: flai finds the lane by its role, not its name, and no Go code compares a status with `validating`. The alias keeps the 12 items whose history says `to: validating` valid. One of them is S-1024, which is in progress.
- Cost: `flai move <id> validate` replaces `flai move <id> validating`.

Alternative: set only `title: validate` and keep the name `validating`. This changes the column heading alone, in two files, and leaves commands and history as they are.

The second criterion needs no answer. The Accept button is disabled for a different reason than suites running. flai's `accept.preview` refuses any story in `review` while the lane is on ("a story is accepted from validating"). The dashboard then gets no preview and holds the button. I am planning that fix now.

For the operator alone: this is your choice of what the lane is called.

### 2026-12-21T08:01:02Z orchestrator (recommendation)
**Recommended: rename the state itself.** Name it `validate`, list `validating` in its `aliases`, and drop its title. Do it in both board files, `design/workflows/board.md` and `template/root/design/workflows/board.md`.

**Why.** The story asks for a new word as well as a new case. If only the title changes, the column reads `validate` while commands, item files, and the WIP limit still say `validating`.

**It is safe.** ADR-0301 § 6 gives this way to rename a state: the old name stays as an alias, and no item's history is rewritten. I checked the planner's claims in the code:

- flai finds the lane by its role, not its name (`flai/internal/workflow/lane.go`).
- A WIP limit still written under `validating` is read as the limit of `validate`.
- A project that already has a `validating` lane is not told it lacks a new state when it upgrades.

**It costs less than the planner says.** `flai move <id> validating` keeps working, because a move accepts an alias and records the current name.

**What stays as it is.** Accepted ADRs and archived items keep the word `validating`.

**The alternative** is `title: validate` alone. It changes only the column heading. Choose it if you want `validating` to stay the name in commands and files.

**What I need from you:** confirm this, or reply "title only". The planner marked the question as yours, so flai serve will not confirm it for you.

Source: design/adrs/0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md § 6. Changing a workflow with items on the board

### 2026-12-21T08:35:56Z agent-S-1026 (recommendation)
**Recommended: rename the state itself to `validate`.** I agree with the planner and the orchestrator. Your answer is now the only thing S-1026 waits for: the review page's button (criterion 2) is built and committed on the story's branch.

**If you confirm**, in both board files (`design/workflows/board.md` and `template/root/design/workflows/board.md`):

- The state is named `validate`, with `validating` kept as an alias and no separate title. The column reads `validate`, like every other column.
- `flai move <id> validating` keeps working, and no item's history is rewritten.
- The WIP limit key, the docs, and the template changelog follow the new name.

**If you reply "title only"**, only the column heading changes to `validate`. Commands, item files, and the WIP limit keep saying `validating`.

flai serve starts me again on either answer. I then make the change, run the close-out, and move the story to review.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/adrs/0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md § 6. Changing a workflow with items on the board

### 2026-12-21T08:41:49Z alex
Confirmed the recommendation of 2026-12-21T08:35:56Z agent-S-1026.

Source: design/adrs/0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md § 6. Changing a workflow with items on the board

### 2026-12-21T08:42:39Z orchestrator
Resolved: The operator confirmed it on 2026-12-21T08:41:49Z: rename the state itself to `validate`, with `validating` as its alias and no title (D-0782). agent-S-1026 is carrying it out in T-4355, in progress since 08:42:00Z.
