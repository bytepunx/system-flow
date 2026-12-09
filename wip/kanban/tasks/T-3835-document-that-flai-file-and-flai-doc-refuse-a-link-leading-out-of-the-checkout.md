---
id: T-3835
type: task
nature: improvement
title: Document that flai file and flai doc refuse a link leading out of the checkout, and close I-0392
status: done
parent: S-0903
owner: alex
created: 2026-12-09T05:05:20Z
updated: 2026-12-09T05:37:15Z
transitions:
  - to: ready
    at: 2026-12-09T05:32:08Z
    by: agent-S-0903
  - to: in-progress
    at: 2026-12-09T05:32:08Z
    by: agent-S-0903
  - to: done
    at: 2026-12-09T05:37:15Z
    by: agent-S-0903
stream: S-0903
tags: [flai, docs]
touches: [flai/cmd/file.go, flai/cmd/doc.go, docs/users/flai-reference.md, design/system/flai-cli.md, design/issues/I-0392-flai-file-show-follows-a-symlink-under-design-or-docs-out-of-the-repository.md, design/issues/summary.md, docs/users/flai.md]
after: [T-3831, T-3833]
usage:
  source: log
  seconds: 307
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 22
      output: 3851
      cache_read: 2869519
      cache_write: 41610
      cost: 0.9839
---
# T-3835 Document that flai file and flai doc refuse a link leading out of the checkout, and close I-0392

## Work

Write down the refusal T-3831 and T-3833 build, and close the issue.

- In `design/system/flai-cli.md`, add the refusal to the rows for `flai doc show` and `flai doc save` and for `flai file show` and `flai file save`: a path whose real location, links resolved, is outside the checkout or the story's worktree. Do the same for a new file whose folder leads out.
- Add the same sentence to the help of `flai file` in `flai/cmd/file.go` and of `flai doc` in `flai/cmd/doc.go`. Then run `make flai-reference` to regenerate `docs/users/flai-reference.md`.
- Close I-0392 with `flai issue close I-0392 --reason "<what fixed it>"`, naming the helper and the two paths it confines. The command updates `design/issues/summary.md`.

This task waits for T-3831 and T-3833, since it describes what they built and closes the issue only once both are done.

## Done when

- `design/system/flai-cli.md` and the help of `flai file` and `flai doc` name the refusal.
- `docs/users/flai-reference.md` is regenerated, and `make flai-reference` leaves it unchanged.
- I-0392 is closed with a reason naming the fix, and `design/issues/summary.md` no longer lists it as open.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by the planner from the design rows at `design/system/flai-cli.md` and the reference's header, which says it is generated from `flai/cmd`.
