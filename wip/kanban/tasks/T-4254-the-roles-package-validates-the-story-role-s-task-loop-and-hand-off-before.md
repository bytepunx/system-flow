---
id: T-4254
type: task
nature: feature
title: The roles package validates the story role's task loop and hand-off before review
status: backlog
parent: S-1004
owner: alex
created: 2026-12-17T21:13:39Z
updated: 2027-01-02T09:10:21Z
transitions: []
stream: S-1004
tags: [cli]
touches: [flai/internal/roles/story.go, flai/internal/roles/story_test.go, flai/internal/check/roles_test.go, flai/internal/workitem/front-matter-fields.txt]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 3
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 2
          output: 12
          cache_read: 70477
          cache_write: 16132
          cost: 0.0316
---
# T-4254 The roles package validates the story role's task loop and hand-off before review

## Work

Add the story role's loop and hand-off before review in the ADR's format: each step from the vocabulary `taskdone` implements, the fixed steps present and in their order, and the rest free to be left out or reordered as the ADR settles. Report `roles.file` otherwise. Waits for no task.

## Done when

- Tests cover today's loop, a loop missing a fixed step, a fixed step out of order, an unknown step, and a free step left out.

## Notes

- Planner-S-1004: `flai/internal/check/roles_test.go` is in the touches for a test that `flai check` reports `roles.file` on a bad loop; S-0998's `check_roles.go` already reports the roles package's errors.
- Planner-S-1004, 2026-12-29, to test beside the Done when's cases, each as S-0997's ADR settles it:
  - A step named twice is reported.
  - A file with no loop, or an empty one. Assumed: no loop field means the baseline's loop, and an empty list is reported, since the fixed steps are missing.
  - `tell` out of its place. Assumed: `tell` is fixed, after `commit` and before `sync`. It reads the commit just made, and after a sync that stopped on conflicts a second call has no commit to tell of. E-0040's choice 5 names it neither fixed nor free. Confirmed on TH-1536 on 2026-12-31 as what S-0997's ADR recommends.
  - A hand-off missing a fixed step: the close-out, the review of the diff (ADR-0405), or the evidence at the branch's head (ADR-0404).
- Planner-S-1004, 2027-01-01:
  - **Keep the vocabulary in `flai/internal/roles`.** The Work calls it the one `taskdone` implements, but `roles` cannot import `taskdone`: `taskdone` imports `check`, which imports `roles`. Name the steps in `story.go`. T-4256 then has `taskdone` use those names, so that each step is named in one place.
  - **The close-out and the review overlap.** Since ADR-0416 the review of the diff runs while the close-out runs. So the hand-off's order says which step begins first, not that one ends before the next begins. Check that the close-out is named before the review, and the evidence after both.
- Planner (planner-E-0040, 2027-01-02): the loop's and the hand-off's fields go in `flai/internal/workitem/front-matter-fields.txt`, now among the touches, as confirmed on TH-1536 unless S-0997's ADR decides otherwise. A step this flai does not know is passed over with a warning, and the fixed steps still run.
