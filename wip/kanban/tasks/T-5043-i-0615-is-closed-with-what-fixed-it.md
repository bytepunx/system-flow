---
id: T-5043
type: task
nature: remediation
title: I-0615 is closed with what fixed it
status: backlog
parent: S-1166
owner: alex
created: 2027-01-02T11:58:49Z
updated: 2027-01-02T11:58:49Z
transitions: []
stream: S-1166
tags: [cli]
touches: [design/issues/I-0615-flai-s-markdown-lint-passes-over-enabled-false-in-a-rule-s-options-so-it.md, design/issues/summary.md]
after: [T-5042]
---
# T-5043 I-0615 is closed with what fixed it

## Work

It waits for T-5042, whose fix and test the reason names.

Close the issue from the worktree with `flai issue close I-0615 --reason`, naming the change to `build` in `flai/internal/mdlint/config.go` and the test that reproduces the cause. Say that flai still passes over `severity`, which I-0615 mentions beside `enabled`, and why: markdownlint reports such a rule too.

## Done when

- [ ] I-0615 is closed with a reason that names the fix, the test, and what is said of `severity`, and `design/issues/summary.md` no longer lists it as open.
- [ ] `flai check --strict` passes.

## Notes
