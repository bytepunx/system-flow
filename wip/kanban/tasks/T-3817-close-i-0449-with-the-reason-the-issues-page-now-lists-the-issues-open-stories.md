---
id: T-3817
type: task
nature: remediation
title: Close I-0449 with the reason the Issues page now lists the issues open stories recorded on their branches
status: backlog
parent: S-0900
owner: alex
created: 2026-12-09T00:36:31Z
updated: 2026-12-09T00:36:31Z
transitions: []
stream: S-0900
tags: [issues]
touches: [design/issues/I-0449-the-dashboard-s-issues-page-lists-only-main-s-issues-so-an-issue-a-story-in.md, design/issues/summary.md]
after: [T-3815, T-3816]
---
# T-3817 Close I-0449 with the reason the Issues page now lists the issues open stories recorded on their branches

## Work

In the story's worktree, run `flai issue close I-0449 --reason "<reason>"`. The reason names `flai issue list --open-stories` and the host method's `open_stories`. It says the Issues page lists each branch issue with its recording story and state, and whether a story can be made from one before that story is accepted. It names the tests that reproduce the instance.

It waits on T-3815 and T-3816 because the reason names what they built, and the issue closes only once the fix and its documentation are in.

## Done when

- I-0449's status is closed with that reason, and `design/issues/summary.md` no longer lists it.
- `flai check --strict` passes.

## Notes
