---
id: T-4166
type: task
nature: improvement
title: Document filing, bumping, and closing an issue from the dashboard, and take the step off the shell list
status: done
parent: S-0982
owner: alex
created: 2026-12-17T08:31:18Z
updated: 2026-12-17T14:54:26Z
transitions:
  - to: ready
    at: 2026-12-17T14:53:00Z
    by: agent-S-0982
  - to: in-progress
    at: 2026-12-17T14:53:01Z
    by: agent-S-0982
  - to: done
    at: 2026-12-17T14:54:26Z
    by: agent-S-0982
stream: S-0982
tags: [dashboard, docs]
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md, docs/users/index.md, docs/operators/index.md]
after: [T-4156, T-4158]
usage:
  source: log
  seconds: 85
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 28
      output: 7658
      cache_read: 1857365
      cache_write: 57243
      cost: 0.9007
---
# T-4166 Document filing, bumping, and closing an issue from the dashboard, and take the step off the shell list

## Work

Describe what T-4155, T-4156, and T-4158 built, in the present tense:

- `design/system/flaiover-dashboard.md`: in the `/docs/<path>` row, the Report an issue form on `design/issues/summary.md` and the issue actions on an issue's own document. In the API table, a row each for `POST /api/issues`, `POST /api/issues/:id/bump`, and `POST /api/issues/:id/close`, beside the `GET /api/issues` and `POST /api/issues/:id/story` rows. Add the three routes to the page row's list of routes.
- `docs/users/flaiover.md`: in the Docs section's Issues page paragraphs, how to report an issue from the page, and how to record another occurrence of one or close it from its document.
- `docs/users/index.md`: the sentence that says to report a shell step that is not listed with `flai issue new` says to report it from the Issues page.
- `docs/operators/index.md` § What you still do in a shell: remove the row "Record an issue, or another occurrence of one", which names I-0496. The sentence above the table that says to record a missing step with `flai issue new` says to record it from the Issues page. Change that row and that sentence only: other stories each remove their own row from this table.

It waits for T-4156 and T-4158, whose pages it describes.

## Done when

- The four documents describe the form, the actions, and the three routes as they were built. The shell list no longer names I-0496.
- `flai check --strict` and the markdown lint pass on the four documents.

## Notes
