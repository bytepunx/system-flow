---
id: T-4257
type: task
nature: feature
title: The story agent's prompt renders the hand-off before review from the role's front matter
status: backlog
parent: S-1004
owner: alex
created: 2026-12-17T21:13:49Z
updated: 2027-01-01T00:23:43Z
transitions: []
stream: S-1004
tags: [cli]
touches: [flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/roles/story.go, flai/internal/roles/baseline/story.md, template/root/design/workflows/roles/story.md, design/workflows/roles/story.md]
after: [T-4255]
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
          cache_write: 16131
          cost: 0.0316
---
# T-4257 The story agent's prompt renders the hand-off before review from the role's front matter

## Work

Give the story role's templates the loop and the hand-off before review as fields, so the baseline renders today's text from them and a project's change to the loop reaches what its agent is told. The hand-off is the last commit and sync, the close-out, the review of the diff (`review`, ADR-0405), and the evidence at the branch's head (ADR-0404), each with its container, verifier-off, and formula variants. Leave fixed the steps the ADR keeps fixed. The golden test of S-0998 passes unchanged on the baseline. Waits for T-4255, whose baseline names the steps; it shares no path with T-4256 and runs beside it.

## Done when

- Tests render the hand-off in each variant, and refuse a role that leaves out a fixed step.
- The golden test passes unchanged, and a test changes the loop in a project's `story.md` and finds the change in the prompt.

## Notes

- Planner-S-1004: today the hand-off is in `rules` (the ready clause) and `delegation` (`preReview`), and `closeTasks` lists the steps, each with a host and a container variant. After S-0998 that text is in `story.md`'s templates, so this task changes the three `story.md` copies to use the new fields, and declares them in `flai/internal/roles/story.go`'s field list so `flai check` accepts them.
- Planner (planner-E-0040, 2026-12-29): since the note above, S-1069 moved the verifier's review into a function of its own, `review`, and S-1064 added the evidence at the head to `rules`.
- Planner-S-1004, 2026-12-29: the close text names steps in two more places. It says what to do "when the check stops", which must go when `check` is left out. It leaves `tell` out of its list, and the golden test holds it to that, so render the list from the loop without `tell`.
- Planner-S-1004, 2027-01-01:
  - **ADR-0416 changed the order since the Work was written** (S-1090). The review runs while the close-out runs, and a fix is reviewed beside the next close-out. `review` now gives four pieces of text, `beside`, `fix`, `alone`, and `move`, and `delegation` puts each where the agent acts on it. Render them in those places from the hand-off's steps, not as one list in order.
  - **Work in a task worktree.** T-4256's packages build on `flai/internal/roles` through `check`, and `flai/cmd` on `flai/internal/harness`, so a half-done edit here fails T-4256's tests (D-0470).
  - S-1115 adds a cold read to the steps before review. If it lands first, its step is part of today's text and of the baseline's hand-off.
