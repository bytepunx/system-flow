---
id: T-4305
type: task
nature: experiment
title: Recommend adopt, adapt, or drop, file each change it recommends as an issue or a draft story under E-0041, and index the document
status: backlog
parent: S-1014
owner: alex
created: 2026-12-18T00:46:11Z
updated: 2026-12-18T00:46:11Z
transitions: []
stream: S-1014
tags: [cli]
touches: [design/experiments/S-1014-compare-rework-lead-time-and-throughput-in-the-weeks-before-and-after-the-validating-lane.md, design/experiments/README.md]
after: [T-4304]
---
# T-4305 Recommend adopt, adapt, or drop, file each change it recommends as an issue or a draft story under E-0041, and index the document

## Work

Write `## Recommendation` from the success measure's lines and T-4304's judgements: one of adopt (keep the lane as it is), adapt (saying what to change, such as a limit of 2, different `runs`, or which moves of main restart a validation), or drop (take the lane out, as the change-the-board runbook says), and why.

File each change it recommends, so that it is carried on (criterion 4):

- a change of flai's code or of the board, as a draft story under E-0041 with `item_new`, type story, parent E-0041, and draft true, every section of the template written;
- a defect or friction the figures show, as an issue with `flai issue new`, or `flai issue bump` on the issue that records it already.

Name each one by its ID in `## Recommendation`.

Add the document's row to the table in `design/experiments/README.md`: the story, a link to the document, and the recommendation in a few words.

Waits for T-4304: the recommendation reads its judgements.

## Done when

- `## Recommendation` says adopt, adapt, or drop, why, and names each story or issue that carries it on.
- `design/experiments/README.md` lists the document.
- `flai check --strict` passes on the document.

## Notes
