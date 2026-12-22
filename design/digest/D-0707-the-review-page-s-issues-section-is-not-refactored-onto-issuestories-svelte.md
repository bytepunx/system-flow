---
id: D-0707
title: "The review page's Issues section is not refactored onto IssueStories.svelte, since it differs: its issues are checked by default and its stories are made on Accept"
kind: decision
sources: [S-0879, S-1026]
topics: [flaiover, dashboard, sveltekit, code]
paths: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/IssueStories.svelte, flaiover/src/lib/issues.ts]
date: 2026-12-07
status: active
absorbed_by: ""
asked_again: []
cited: [S-0900, T-3815, TH-1394]
---

# D-0707 The review page's Issues section is not refactored onto IssueStories.svelte, since it differs: its issues are checked by default and its stories are made on Accept

S-0879 added an issue picker to the Issues page, `design/issues/summary.md`, as a new component, `IssueStories.svelte`, which the docs page mounts for that path alone. Its agent decided not to refactor `Review.svelte` to share it: "it is a 1,792-line hub file, and its Issues section differs (checked by default, tied to Accept)." The two share what lies under them instead: `flaiover/src/lib/issues.ts` and the host API's `POST /api/issues/:id/story`, so no flai or host API change was needed.

A later story that changes how either section makes stories from issues changes `issues.ts`, which both use, and leaves the two components apart unless it also changes the review page's defaults.

Since S-1026 the two differ more on a board with the validating lane. There the review page's button approves the story and makes no story from the issues, so its Issues section has no checkboxes. Its narrative gives the reason: the recorded issues are on the story's branch until it lands, and making a story from one "commits to that branch, which would move the head its verify passed at". The Issues page still makes them. `design/system/flaiover-dashboard.md` § Views records it.

Sources: S-0879's narrative, `wip/archive/agents/S-0879.md`, Decisions; S-1026's, `wip/archive/agents/S-1026.md`, Decisions.
