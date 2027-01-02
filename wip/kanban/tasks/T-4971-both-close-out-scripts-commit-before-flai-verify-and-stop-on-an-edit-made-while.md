---
id: T-4971
type: task
nature: remediation
title: Both close-out scripts commit before flai verify and stop on an edit made while the tiers ran
status: backlog
parent: S-1147
owner: alex
created: 2027-01-02T10:22:33Z
updated: 2027-01-02T10:22:33Z
transitions: []
stream: S-1147
tags: [scripts, tests]
touches: [scripts/close-out.sh, template/root/scripts/close-out.sh, flai/internal/closeout/script_test.go, scripts/README.md, template/root/scripts/README.md, template/CHANGELOG.md]
after: [T-4969]
---
# T-4971 Both close-out scripts commit before flai verify and stop on an edit made while the tiers ran

## Work

In `scripts/close-out.sh` and `template/root/scripts/close-out.sh`:

- Run `commit_outstanding` before the first round's `flai verify`. With something outstanding and no message, stop there, as the commit step does today, before any tier runs.
- After a passing `flai verify`, commit only the issue files `--record-issues` wrote. When anything else is outstanding, or the head moved, commit nothing, list the paths, and stop at a step whose last line says that the worktree changed while the tiers ran, and to commit and ask again. flai verify already prints a line `recorded <rule> outside <story> in <issue>` for each issue it recorded. Use it, or what T-4969 settled.
- Stage those files by their paths, not with `git add -A`.

A round that stops at sync commits before its sync today. Keep that commit to the same rule: what is outstanding there came after the first commit. Keep the last line's shape, which flai serve and `flai/internal/closeout/closeout.go` read. Bring the header comments and both `README.md` rows in line, and add the template's changelog line.

`script_test.go` runs both scripts with a stub of git that answers nothing outstanding. Give the stub a state the tests can set, and have it log the order of the calls.

It waits for T-4969, which settles how the recorded files are told from an edit. It shares no path with the other tasks of its layer.

## Done when

- A test of both scripts edits a file while the stubbed verify runs. It fails on the scripts before the fix, and then shows that the close-out commits nothing after the verify, names the file, and exits non-zero.
- Tests of both scripts show that outstanding work is committed before the first verify, and that recorded issue files are committed after it.
- Tests cover the failure cases: outstanding work with no message stops before the verify, a commit that fails stops the close-out, and a head that moved during the verify stops it.
- A close-out behind main, one that main outran, and a rebase and resolve still run their rounds as the tests before this story say.
- ShellCheck, the template's tests, and `flai test` on the changed paths pass.

## Notes
