---
id: TH-1563
title: "S-1026: rename the lane's state name to validate, or only its title?"
anchor:
  path: wip/kanban/stories/S-1026-when-the-validation-lane-is-enabled-the-review-page-s-action-button-needs-to.md
  item: S-1026
status: open
participants: [planner-S-1026]
created: 2026-12-21T07:59:43Z
updated: 2026-12-21T07:59:43Z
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
