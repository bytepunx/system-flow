---
id: T-4293
type: task
nature: feature
title: workflow.md and flai-cli.md describe the validating lane's pass, and an ADR records the lane's landing where S-1008's does not
status: backlog
parent: S-1012
owner: alex
created: 2026-12-18T00:20:34Z
updated: 2026-12-18T00:23:03Z
transitions: []
stream: S-1012
tags: [cli]
touches: [design/system/workflow.md, design/system/flai-cli.md, design/adrs/README.md]
after: [T-4289, T-4291]
---
# T-4293 workflow.md and flai-cli.md describe the validating lane's pass, and an ADR records the lane's landing where S-1008's does not

## Work

- In `design/system/workflow.md`, under S-1008's `### The validating lane (E-0041)`, write a subsection `#### How flai serve runs the lane`: the pull within the limit and its order, the approver who accepts, the state job's pass and landing, the send-back by cause and the room it frees, which moves of main restart the job and which do not, and what a project with no lane keeps. Describe the pass as built, and leave the map of which story builds what to the ADR. Change no other section: S-1008 writes the lane's section and S-1011 its paragraph in § What waits on an acceptance (S-0296).
- In `design/system/flai-cli.md`, add `### The validating lane pass` after § The merge queue pass: the functions, the `flai accept` option the landing runs, the journal's `lane.*` entries, and how the merge queue is held off or run as the lane. S-1010 writes only the **The request.** item in § The close-out job.
- When S-1008's ADR does not say what the landing takes in place of `--verified` and why it waits for no `verify_behind_main`, write an ADR refining ADR-0176 and ADR-0291 with `flai adr new`, and accept it. Its file is the one `design/adrs` touch the story keeps.
- Describe each behaviour in its own sentence, in the present tense, naming no story in backlog or ready (`docs.unstarted-story`).

This task waits for T-4289 and T-4291, the last tasks that change the behaviour it describes.

## Done when

- `flai test` on the two documents passes the markdown lint.
- `flai check --strict` reports nothing on them.

## Notes
