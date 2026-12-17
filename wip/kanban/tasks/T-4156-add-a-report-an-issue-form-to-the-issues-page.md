---
id: T-4156
type: task
nature: improvement
title: Add a Report an issue form to the Issues page
status: backlog
parent: S-0982
owner: alex
created: 2026-12-17T08:30:58Z
updated: 2026-12-17T08:30:58Z
transitions: []
stream: S-0982
tags: [dashboard]
touches: [flaiover/src/lib/components/IssueReport.svelte, flaiover/src/lib/components/IssueReport.svelte.test.ts, design/components/flaiover/src/lib/components/IssueReport.examples.json, "flaiover/src/routes/docs/[...path]/+page.svelte", flaiover/src/routes/docs/docs.svelte.test.ts]
after: [T-4155]
---
# T-4156 Add a Report an issue form to the Issues page

## Work

Add `flaiover/src/lib/components/IssueReport.svelte`, a **Report an issue** form on the Issues page, `design/issues/summary.md`. In `flaiover/src/routes/docs/[...path]/+page.svelte`, draw it there only, above `IssueStories`.

The form has these fields:

- the title, required, at most 200 characters, as `issue.new` checks;
- the class, one of the classes T-4155 adds to `flaiover/src/lib/issues.ts`;
- optional: the story the occurrence belongs to, its cost, and a note.

It posts to `POST /api/issues`. Once flai answers, the form names the new issue, linked to its document, and the commit, or `commit_error` when the commit failed. The page then draws the summary again, so the new row shows. On a refusal, the form shows flai's words and keeps what was typed. Read-only, the form says so and posts nothing, as the Create Story bar does.

Write its examples in `design/components/flaiover/src/lib/components/IssueReport.examples.json`, as `IssueStories.examples.json` is written.

It waits for T-4155, whose route and classes it calls.

## Done when

- `flaiover/src/lib/components/IssueReport.svelte.test.ts` fills the form and checks the request it posts, the answer it shows, a refusal shown with flai's words and the fields kept, and the read-only state.
- `flaiover/src/routes/docs/docs.svelte.test.ts` shows the form on `design/issues/summary.md` and on no other document.
- `flai test` passes on the changed paths, `components.examples` included.

## Notes
