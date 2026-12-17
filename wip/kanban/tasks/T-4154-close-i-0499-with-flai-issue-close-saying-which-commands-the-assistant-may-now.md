---
id: T-4154
type: task
nature: improvement
title: Close I-0499 with flai issue close, saying which commands the assistant may now run to bring a clone up to date
status: backlog
parent: S-0981
owner: alex
created: 2026-12-17T08:29:40Z
updated: 2026-12-17T08:29:40Z
transitions: []
stream: S-0981
tags: [cli]
touches: [design/issues/I-0499-the-assistant-cannot-fetch-pull-or-check-out-a-branch-in-another-repository-so.md, design/issues/summary.md]
after: [T-4152, T-4153]
---
# T-4154 Close I-0499 with flai issue close, saying which commands the assistant may now run to bring a clone up to date

## Work

Run `flai issue close I-0499 --reason "<reason>"` in the story's worktree. The reason names the commands the assistant may now run in another repository, the setting that opens them, the forms that stay refused, the ADR, and the tests that reproduce the issue. Then tick the story's two criteria with `flai criteria tick`, once T-4152's tests and this close are verified.

It waits for T-4152, whose guard and tests remove the cause, and for T-4153, whose documents the reason may point to.

## Done when

- `design/issues/I-0499-the-assistant-cannot-fetch-pull-or-check-out-a-branch-in-another-repository-so.md` is closed, with a reason that says what fixed it.
- `design/issues/summary.md` no longer lists it as open.
- `flai check --strict` passes.

## Notes
