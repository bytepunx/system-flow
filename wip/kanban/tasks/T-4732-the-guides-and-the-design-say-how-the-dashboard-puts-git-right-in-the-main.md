---
id: T-4732
type: task
nature: improvement
title: The guides and the design say how the dashboard puts git right in the main checkout, and the steps still left to a shell have an issue of their own
status: done
parent: S-1096
owner: alex
created: 2026-12-30T13:05:07Z
updated: 2026-12-31T14:49:39Z
transitions:
  - to: ready
    at: 2026-12-31T14:39:29Z
    by: system-flow
  - to: in-progress
    at: 2026-12-31T14:39:30Z
    by: system-flow
  - to: done
    at: 2026-12-31T14:49:38Z
    by: system-flow
stream: S-1096
tags: [cli, dashboard]
touches: [design/system/flaiover-dashboard.md, design/system/flai-cli.md, docs/operators/index.md, docs/users/flai.md, docs/users/flaiover.md, docs/users/flai-reference.md, flai/cmd/release.go, flai/cmd/push.go, design/issues/summary.md, design/system/workflow.md, docs/operators/runbooks/migrate.md]
after: [T-4729, T-4731]
usage:
  source: log
  seconds: 608
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 1966
      output: 18552
      cache_read: 2036493
      cache_write: 104395
      cost: 1.6214
---
# T-4732 The guides and the design say how the dashboard puts git right in the main checkout, and the steps still left to a shell have an issue of their own

## Work

After T-4729 and T-4731, since it describes what they built. The operators guide's row goes last: the guards on commands shown read it, so it may drop a command only once no text for the operator names it.

- **The issue for what is left.** File one with `flai issue new`, naming:
  - a merge of the remote's commits that conflicts;
  - pushing main outside a publish: the first push to an empty remote, and `git push origin main` before a change to pull-request acceptance, which I-0490's first instance names and `docs/operators/index.md` asks for;
  - the inventory's rows B7, B119, B144, B145, B150, B157, B158, and B166, each of which is git clean-up after flai could not finish a step of its own.
- **`docs/operators/index.md`**: narrow the I-0490 row of "What you still do in a shell" to those steps and that issue. Say in the publishing, forge, and merge queue sections which button does what.
- **`design/system/flaiover-dashboard.md`**: the page, its route, the notice, and the methods; and the inventory's rows A18, A24, A25, B6, B14, B87, B89, B92, B94, B117, B160, C36, and C43 as settled, with the rows left naming the new issue.
- **`design/system/flai-cli.md`**: the methods, what each refuses, and its host action, with the ADR.
- **`docs/users/flai.md` and `docs/users/flaiover.md`**: publishing over a moved remote, the page, and restoring a stash.
- **The help** of `flai release --pending` and `flai push --pending` names the button beside the git commands. Write the reference again with `make flai-reference`.

## Done when

- No document says that a step this story gives a button is done only in a shell, and none names I-0490 as an open gap.
- The new issue is in `design/issues/summary.md`, names every step listed above, and each inventory row left names it.
- The guards pass: `no-host-commands.test.ts`, `operator_text_test.go`, `design-routes.test.ts`, and `TestReferenceIsCurrent`.
- `flai check --strict` and the markdown lint pass.

## Notes
