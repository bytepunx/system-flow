---
id: T-3816
type: task
nature: remediation
title: Describe the Issues page's branch issues and the host methods' new options in the dashboard's design and user docs
status: done
parent: S-0900
owner: alex
created: 2026-12-09T00:36:25Z
updated: 2026-12-09T02:47:15Z
transitions:
  - to: ready
    at: 2026-12-09T02:38:58Z
    by: agent-S-0900
  - to: in-progress
    at: 2026-12-09T02:38:59Z
    by: agent-S-0900
  - to: done
    at: 2026-12-09T02:47:15Z
    by: agent-S-0900
stream: S-0900
tags: [docs, flaiover]
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-3814]
usage:
  source: log
  seconds: 496
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 27
      output: 7593
      cache_read: 1485154
      cache_write: 76308
      cost: 0.9002
---
# T-3816 Describe the Issues page's branch issues and the host methods' new options in the dashboard's design and user docs

## Work

Write what T-3814 and T-3815 change, in the present tense:

- `design/system/flaiover-dashboard.md`:
  - § Views: the Documentation row's Issues page.
  - § API (S-0011): the `GET /api/issues` row gains `?open_stories=1`, and the `POST /api/issues/:id/story` row gains `story`.
  - § Writes (S-0075, ADR-0029): the bullet that names `issue.list` and `issue.story` gives their new options.
- `docs/users/flaiover.md` § Docs: the Issues page paragraph says that issues an open story recorded on its branch are listed below the table with the story and its state, and how a story is made from one.

It waits on T-3814 because it documents the options that task settles. It runs beside T-3815, since they share no file. If T-3815 changes what the page shows, bring this text into line before closing.

## Done when

- Both documents describe the branch issues and the new options, with `updated` bumped.
- The markdown lint passes on both files.
- `design-routes.test.ts` passes, since `flaiover-dashboard.md` changed.

## Notes
