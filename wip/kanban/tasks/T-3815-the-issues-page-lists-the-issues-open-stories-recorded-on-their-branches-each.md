---
id: T-3815
type: task
nature: remediation
title: The Issues page lists the issues open stories recorded on their branches, each with its story and state, and makes a story from one
status: done
parent: S-0900
owner: alex
created: 2026-12-09T00:36:18Z
updated: 2026-12-09T02:46:47Z
transitions:
  - to: ready
    at: 2026-12-09T02:38:58Z
    by: agent-S-0900
  - to: in-progress
    at: 2026-12-09T02:38:58Z
    by: agent-S-0900
  - to: done
    at: 2026-12-09T02:46:46Z
    by: agent-S-0900
stream: S-0900
tags: [flaiover]
touches: [flaiover/src/routes/api/issues/+server.ts, flaiover/src/routes/api/issues/issues.test.ts, flaiover/src/lib/issues.ts, flaiover/src/lib/issues.test.ts, flaiover/src/lib/components/IssueStories.svelte, flaiover/src/lib/components/IssueStories.svelte.test.ts, "flaiover/src/routes/docs/[...path]/+page.svelte", flaiover/src/routes/docs/docs.svelte.test.ts, design/components/flaiover/src/lib/components/IssueStories.examples.json]
after: [T-3814]
usage:
  source: log
  seconds: 468
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 62
      output: 17474
      cache_read: 3418037
      cache_write: 175621
      cost: 2.0717
---
# T-3815 The Issues page lists the issues open stories recorded on their branches, each with its story and state, and makes a story from one

## Work

The Issues page is the docs page for `design/issues/summary.md`, `flaiover/src/routes/docs/[...path]/+page.svelte`, with `IssueStories.svelte` mounted on it. Its rows come from main's summary table, so a branch issue needs a place of its own.

- `GET /api/issues` (`flaiover/src/routes/api/issues/+server.ts`) takes `?open_stories=1` and passes `open_stories` to `issue.list`.
- `POST /api/issues/:id/story` passes an optional `story` from its body to `issue.story`.
- `Issue` in `flaiover/src/lib/issues.ts` gains the optional `recorded_by` (story and state). The review page reads `issues.ts` too, so the field stays optional and `Review.svelte` is left unchanged ([D-0707](../../../design/digest/D-0707-the-review-page-s-issues-section-is-not-refactored-onto-issuestories-svelte.md)).
- `IssueStories.svelte` asks with `open_stories` and lists, below the summary table, a section of the issues recorded on open stories' branches. Each row shows the issue's ID and title and "recorded by S-nnnn, in progress, on its branch until accepted", with the story linked. Its Create Story checkbox posts with `story`. While T-3814 left `story` out of `issue.story`, the row shows the checkbox disabled, with the reason "make a story once S-nnnn is accepted". With no such issue, the section is not drawn.
- Add an example set with a branch issue to `IssueStories.examples.json`.

It waits on T-3814 because the page calls the host methods that task extends.

## Done when

- `IssueStories.svelte.test.ts` reproduces I-0449's instance: an issue `/api/issues?open_stories=1` returns with `recorded_by` is shown with its story and state, and creating a story from it posts `story`.
- `issues.test.ts` under `routes/api/issues` covers `open_stories` and `story` being passed on. `docs.svelte.test.ts` still passes with the new query.
- The examples file passes `flai check` (`components.examples`).
- `flai test` passes on the changed paths, including svelte-check.

## Notes
