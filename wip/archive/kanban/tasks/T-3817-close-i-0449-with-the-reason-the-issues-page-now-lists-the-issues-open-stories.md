---
id: T-3817
type: task
nature: remediation
title: Close I-0449 with the reason the Issues page now lists the issues open stories recorded on their branches
status: done
parent: S-0900
owner: alex
created: 2026-12-09T00:36:31Z
updated: 2026-12-09T03:49:16Z
transitions:
  - to: ready
    at: 2026-12-09T03:49:01Z
    by: agent-S-0900
  - to: in-progress
    at: 2026-12-09T03:49:01Z
    by: agent-S-0900
  - to: done
    at: 2026-12-09T03:49:16Z
    by: agent-S-0900
stream: S-0900
tags: [issues]
touches: [design/issues/I-0449-the-dashboard-s-issues-page-lists-only-main-s-issues-so-an-issue-a-story-in.md, design/issues/summary.md]
after: [T-3815, T-3816]
usage:
  source: log
  seconds: 15
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 8
      output: 2094
      cache_read: 626840
      cache_write: 20378
      cost: 0.2892
---
# T-3817 Close I-0449 with the reason the Issues page now lists the issues open stories recorded on their branches

## Work

In the story's worktree, run `flai issue close I-0449 --reason "<reason>"`. The reason names `flai issue list --open-stories` and the host method's `open_stories`. It says the Issues page lists each branch issue with its recording story and state, and whether a story can be made from one before that story is accepted. It names the tests that reproduce the instance.

It waits on T-3815 and T-3816 because the reason names what they built, and the issue closes only once the fix and its documentation are in.

## Done when

- I-0449's status is closed with that reason, and `design/issues/summary.md` no longer lists it.
- `flai check --strict` passes.

## Notes
