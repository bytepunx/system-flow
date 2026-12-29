---
id: T-4474
type: task
nature: improvement
title: The review page, issue stories, and the new ADR form link the issues, stories, and ADRs they name
status: backlog
parent: S-1053
owner: alex
created: 2026-12-23T05:56:25Z
updated: 2026-12-29T21:54:09Z
transitions: []
stream: S-1053
tags: [dashboard]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/components/IssueStories.svelte, flaiover/src/lib/components/IssueStories.svelte.test.ts, flaiover/src/lib/components/NewAdrForm.svelte, flaiover/src/lib/components/NewAdrForm.svelte.test.ts]
after: [T-4473]
---
# T-4474 The review page, issue stories, and the new ADR form link the issues, stories, and ADRs they name

## Work

Criteria 4, 5, 6, and 7. It waits for T-4473, since both change flaiover, whose vitest and svelte-check tiers run over the whole project (D-0732); the story waits for S-1048's `IdLink` and its `/go` route, which issues and ADRs link through.

- `Review.svelte`: the issues in the release plan, the issue a story was made from, and the issues no story could be made for. The reviewed story's own ID stays text, as table F says.
- `IssueStories.svelte`: the issue a story was made from, the issues no story could be made for, each issue recorded on a story's branch, and the story in its notes about a story's branch.
- `NewAdrForm.svelte`: each ADR in the supersedes and refines pickers links and opens in a new tab, so the form keeps what was typed; a click on the link does not toggle the box.

## Done when

- The tests find a link for each of these, and the ADR picker's box keeps its state when its link is clicked.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044.
