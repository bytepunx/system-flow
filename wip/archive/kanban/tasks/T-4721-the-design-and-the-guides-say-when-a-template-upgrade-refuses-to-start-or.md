---
id: T-4721
type: task
nature: remediation
title: The design and the guides say when a template upgrade refuses to start or finish, and how to put the main checkout right
status: done
parent: S-1095
owner: alex
created: 2026-12-30T12:57:23Z
updated: 2026-12-30T13:45:37Z
transitions:
  - to: ready
    at: 2026-12-30T13:37:56Z
    by: agent-S-1095
  - to: in-progress
    at: 2026-12-30T13:37:57Z
    by: agent-S-1095
  - to: done
    at: 2026-12-30T13:38:33Z
    by: agent-S-1095
stream: S-1095
tags: [docs]
touches: [design/system/template.md, design/system/flai-cli.md, docs/users/flai.md, docs/operators/runbooks/migrate.md, design/system/flaiover-dashboard.md, docs/operators/index.md]
after: [T-4720]
usage:
  source: log
  seconds: 36
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 11
      output: 365
      cache_read: 52696
      cache_write: 3376
      cost: 0.0446
    - model: claude-sonnet-5-6
      input: 13
      output: 6364
      cache_read: 351412
      cache_write: 80300
      cost: 0.2996
---
# T-4721 The design and the guides say when a template upgrade refuses to start or finish, and how to put the main checkout right

## Work

After T-4720, whose refusals and words these documents describe.

- `design/system/template.md` § The upgrade session: in a paragraph of its own, how flai tells the project's main branch, that `Start` and `Finish` refuse a main checkout off it, and that `Start` refuses a branch in the way. Say why it refuses rather than cuts from main: the lock, the manifest, and the landing all come from the main checkout. Link ADR-0398 §1.
- `design/system/flai-cli.md`: the `flai upgrade start` row says it refuses an open session or a dirty main checkout. Add the two refusals in a few words. If another open story changes that row, write them in a section of their own instead (D-0734).
- `docs/users/flai.md`: the paragraph that opens the session's description lists when start refuses. Add both cases, and finish's.
- `docs/operators/runbooks/migrate.md` § On its own branch, file by file: a short part on putting right a main checkout left on another branch. The order matters:
  1. See what main lacks, with `git log main..HEAD`.
  2. Commit or carry over the uncommitted files, flai's under `wip/` among them.
  3. `git switch main`.
  4. Rename or delete the old branch.

  Warn that renaming the old branch alone is not enough, and that a story branch rebased while the checkout was off main may hold the old branch's commits and would land them with the story.

Change no convention and nothing under `template/`: no agent rule changes.

## Done when

- Each of the four documents states the refusals as T-4720 built them, in the present tense, with `updated` moved.
- The runbook's steps were run in order on a scratch repository in I-0510's state, and start then opens a session.
- The markdown lint and `flai check --strict` are clean for the story.

## Notes
