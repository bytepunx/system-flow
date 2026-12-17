---
id: D-0769
title: "IssueStories.svelte reads the issue list only when it mounts, so a page that adds an issue wraps it in a {#key} block on a count it bumps, to mount it again"
kind: decision
sources: [S-0982, T-4156]
topics: [flaiover, dashboard, sveltekit, issues, code]
paths: [flaiover/src/lib/components/IssueStories.svelte, "flaiover/src/routes/docs/[...path]/+page.svelte", flaiover/src/lib/components/IssueReport.svelte]
date: 2026-12-17
status: absorbed
absorbed_by: "design/system/flaiover-dashboard.md#views"
asked_again: []
cited: []
---

# D-0769 IssueStories.svelte reads the issue list only when it mounts, so a page that adds an issue wraps it in a {#key} block on a count it bumps, to mount it again

S-0982 added a Report an issue form, `IssueReport.svelte`, to the Issues page, `design/issues/summary.md`, which the docs page renders with `IssueStories.svelte` around it. `IssueStories` reads the issue list once, when it mounts, so a newly filed issue would not get its Create Story cell.

Its agent decided, in T-4156: "IssueStories reads the issue list only when it mounts, so the page keys it on a report count and mounts it again after each report; the new row gets its Create Story checkbox at once. Done in the page, inside T-4156's touches, rather than changing IssueStories.svelte." The page, `flaiover/src/routes/docs/[...path]/+page.svelte`, keeps `reports` as state and wraps `IssueStories` in `{#key reports}`.

A later story that changes the issue list from the Issues page bumps that count after its change, or gives `IssueStories` a way to read the list again, rather than expecting it to see the change.

Source: S-0982's narrative, `wip/archive/agents/S-0982.md`, Decisions.
