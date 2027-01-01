---
id: T-4809
type: task
nature: research
title: The figures before any split and the proposed seams for serve, cmd, and hostapi go into code-domains.md
status: done
parent: S-1117
owner: agent
created: 2026-12-31T12:59:08Z
updated: 2026-12-31T23:57:52Z
transitions:
  - to: ready
    at: 2026-12-31T23:57:30Z
    by: agent-S-1117
  - to: in-progress
    at: 2026-12-31T23:57:30Z
    by: agent-S-1117
  - to: done
    at: 2026-12-31T23:57:52Z
    by: agent-S-1117
stream: S-1117
tags: [cli]
touches: [design/system/code-domains.md]
after: [T-4807, T-4808]
usage:
  source: log
  seconds: 22
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 373
      output: 5245
      cache_read: 781932
      cache_write: 26867
      cost: 0.4777
---
# T-4809 The figures before any split and the proposed seams for serve, cmd, and hostapi go into code-domains.md

## Work

Criteria 4 and 5. It waits for T-4807, whose times and replay the table and the savings rest on, and for T-4808, whose document it adds to.

Add the epic's table of measures with today's figures: the close-out's duration and its `go-test` tier, the packages a change to `serve` causes to be tested, the hours ready stories were held on overlap, and the send-backs on conflicts and on suites. Give each its command and its window.

Then propose the seams. For each, list the files that move, the symbols that cross in both directions, the methods on a type of another part that must become functions, the test helpers both sides use, the test that covers the boundary, the saving expected on the landed stories the script replays, and the target measure. Weigh each seam the epic's draft stories plan. Read them with `item_get` on E-0048, and say of each whether it stands, changes, or should be dropped. Name the seams and not the story IDs: `flai check` advises `docs.unstarted-story` on those.

Open one thread on E-0048 that lists what the drafts should change, so that they are planned again from the findings.

## Done when

- Each measure has a figure, or says why it cannot be measured.
- Every seam planned under the epic is judged, and each new one the figures suggest is there with its expected saving.
- A seam whose expected saving is under the noise of the runs is proposed as dropped.
- The thread on E-0048 names each draft to change, or says that none needs it.

## Notes
