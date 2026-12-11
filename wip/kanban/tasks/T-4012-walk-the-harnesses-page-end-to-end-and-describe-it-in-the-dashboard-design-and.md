---
id: T-4012
type: task
nature: feature
title: Walk the Harnesses page end to end and describe it in the dashboard design and the user guide
status: backlog
parent: S-0948
owner: alex
created: 2026-12-11T19:14:14Z
updated: 2026-12-11T19:14:14Z
transitions: []
stream: S-0948
tags: [dashboard]
touches: [flaiover/e2e/harnesses.e2e.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4011]
---
# T-4012 Walk the Harnesses page end to end and describe it in the dashboard design and the user guide

## Work

Write `flaiover/e2e/harnesses.e2e.ts`: open the page, add a harness, clone it, disable it, test it, and see Delete refused for `Claude Code (Default)` while the default agent uses it. Rewrite the Harnesses section of `docs/users/flaiover.md` and give the page its paragraph in `design/system/flaiover-dashboard.md`. Waits for T-4011, whose page it walks and describes.

## Done when

The end-to-end test passes, the `design-routes` and markdown tiers pass under `flai test` on the documents, and the story's last criterion is met.

## Notes
