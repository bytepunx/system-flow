---
id: T-4309
type: task
nature: feature
title: work-management.md's rule on the overlapped notice names a story in progress, and a story waiting for the lane does nothing with it
status: done
parent: S-1013
owner: alex
created: 2026-12-19T01:39:00Z
updated: 2026-12-19T02:59:21Z
transitions:
  - to: ready
    at: 2026-12-19T02:45:42Z
    by: agent-S-1013
  - to: in-progress
    at: 2026-12-19T02:45:42Z
    by: agent-S-1013
  - to: done
    at: 2026-12-19T02:59:21Z
    by: agent-S-1013
stream: S-1013
tags: []
touches: [template/root/design/conventions/work-management.md, design/conventions/work-management.md, template/CHANGELOG.md]
after: [T-4294]
usage:
  source: log
  seconds: 819
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 57
      output: 2952
      cache_read: 513879
      cache_write: 21897
      cost: 0.2859
---
# T-4309 work-management.md's rule on the overlapped notice names a story in progress, and a story waiting for the lane does nothing with it

## Work

ADR-0394 choice 8 and its table of stories give S-1013 the notice rule in `work-management.md`: the `overlapped` change an acceptance records still reaches a story in review, whose agent does nothing with it while the story waits and runs no `flai stream sync`, since the lane rebases the story at its turn and a send-back brings the agent back. Change the baseline rule in the template's `work-management.md` first, then copy it above the marker in this repository's (decisions.md, Project additions), and add a line under `## Unreleased` in `template/CHANGELOG.md`. It waits for T-4294, which writes the template's changelog entry for the lane, so the two lines do not collide.

## Done when

- The rule on an `overlapped` change names a story in progress, and says that a story in review waiting for its acceptance does nothing with it where the workflow has the lane.
- The two copies agree above the marker, and the markdown lint passes on both.

## Notes
