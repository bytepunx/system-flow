---
id: T-5004
type: task
nature: improvement
title: A story's start commits on main each uncommitted issue the story or one of its tasks names, whoever wrote the story
status: backlog
parent: S-1155
owner: alex
created: 2027-01-02T11:07:29Z
updated: 2027-01-02T11:07:29Z
transitions: []
stream: S-1155
tags: [flai, git]
touches: [flai/internal/issues/stories.go, flai/internal/issues/stories_test.go, flai/cmd/stream_open_test.go]
after: [T-5003]
---
# T-5004 A story's start commits on main each uncommitted issue the story or one of its tasks names, whoever wrote the story

## Work

`CommitRemediated` in `flai/internal/issues/stories.go` picks the issues of a story with `StoriesMade`, which reads only the line `LinkStory` writes. Widen it as T-5003's first ADR decides:

- Read the story and its tasks from the main checkout, with `Repo.Get` and `Repo.ChildrenOf`.
- Take an issue when `StoriesMade` names the story, as today. Take an open issue too when the title, the body, or a touch of the story or of one of its tasks names it. `Links` already matches an ID as a whole word, a path to the issue's file included.
- Commit as today, and only when git reports one of those files untracked or changed: the whole issues folder, and nothing else. Use the ADR's subject.
- `BeforeNewBranch` keeps turning a failure into a warning, and the branch is cut all the same. Its warning says what the ADR says to do now: close the issue in the story's worktree, which takes the file from the main checkout.

`flai story start`, `flai stream open`, and `flai serve`'s container launch all call `BeforeNewBranch`, so none of them changes.

It waits for T-5003, whose ADR decides which mention counts and the commit's subject.

## Done when

- A test that runs real git reproduces S-1024: a story written by hand names two untracked issues in its body, and neither issue has a `## Remediation` line. After `flai stream open` the two are committed on main and are in the worktree, and `flai issue close --commit` closes one there.
- Tests cover an issue named only by a task, and one named only by a touch.
- Tests cover when nothing is committed: the story names no issue, the issue it names is closed or already committed, the uncommitted issue is another story's, `I-0051` is named and `I-00510` is uncommitted, and outside git.
- A story or a task that cannot be read, and a commit that fails, each log a warning that names the cause, and the branch is still cut.
- The tests of ADR-0352 pass with the new subject.
- `flai test` passes on the changed paths.

## Notes
