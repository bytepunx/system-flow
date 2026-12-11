---
id: T-4018
type: task
nature: feature
title: Describe the story agent's, the explorer's, and the verifier's pages in the dashboard design and the user guide
status: backlog
parent: S-0950
owner: alex
created: 2026-12-11T19:14:46Z
updated: 2026-12-11T19:14:46Z
transitions: []
stream: S-0950
tags: [dashboard]
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4017]
---
# T-4018 Describe the story agent's, the explorer's, and the verifier's pages in the dashboard design and the user guide

## Work

Give each of the three pages a section of its own in `docs/users/flaiover.md` and its paragraph in `design/system/flaiover-dashboard.md`, with the `/agents/[agent]` route the design-routes test reads. Waits for T-4017, whose pages it describes.

## Done when

The `design-routes` and markdown tiers pass under `flai test` on the two documents, and the story's last criterion is met.

## Notes
