---
id: D-0867
title: "design/workflows/board.md, the template's copy, and flai's baseline still say a criterion is waived by the operator, though the delegate may waive one too: S-1137 left the wording, since only the operator accepts a story that changes this repository's board file"
kind: decision
sources: [S-1137]
topics: [acceptance, template, conventions]
paths: [design/workflows/board.md, template/root/design/workflows/board.md, flai/internal/workflow/baseline/board.md]
date: 2027-01-02
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0867 design/workflows/board.md, the template's copy, and flai's baseline still say a criterion is waived by the operator, though the delegate may waive one too: S-1137 left the wording, since only the operator accepts a story that changes this repository's board file

S-1137 let the delegate waive an acceptance criterion in the operator's place, and brought the design and the conventions in step. One sentence in the board's workflow file stays behind: "The move to review refuses a story with an acceptance criterion neither ticked nor waived by the operator". From its Decisions (`wip/archive/agents/S-1137.md`):

> `design/workflows/board.md` and its copies still say "waived by the operator" in one sentence of prose: changing this repository's copy would make the story one that changes the workflow file, which is not worth it for the word.

A change to `design/workflows/board.md` raises the blocker `workflow_file`, which no agreement of the delegate's lifts ([ADR-0301](../adrs/0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md) §7). So a story leaves a wording fix there out. One that changes the file for another reason can correct the sentence in all three places.

What holds is in `design/system/workflow.md` § A criterion the operator waives: a waiver by the delegate counts as the operator's does.

Source: S-1137 (Decisions).
