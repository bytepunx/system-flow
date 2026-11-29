---
id: D-0697
title: "A sync that warns a story's branch undoes main's updated: line in an issue the story closes is kept: the close's later date is the true one"
kind: decision
sources: [S-0859, I-0428]
topics: [git, issues]
paths: [design/issues]
date: 2026-11-29
status: absorbed
absorbed_by: "design/adrs/0336-an-issue-merge-takes-the-earlier-first-reported-when-both-sides-moved-it-and.md#decision"
asked_again: []
cited: []
---

# D-0697 A sync that warns a story's branch undoes main's updated: line in an issue the story closes is kept: the close's later date is the true one

When a story closes an issue that main bumped after the story's branch was cut, `flai stream sync` warns that the branch undoes main's change to the issue file: the line removed is main's `updated:`, which the close replaces with its own later date. I-0428 records the false warning.

S-0859 met it on I-0425, from its narrative (`wip/archive/agents/S-0859.md`, Decisions): "The removed line is main's updated: 2026-11-29T07:35:39Z, which the close of I-0425 deliberately replaces with its later updated: 2026-11-29T08:25:13Z. Keep the removal: the issue is closed, and the later date is the one that is true (I-0428's case)."

So the story's agent keeps the removal and names the issue path under `## Decisions` in its narrative, as the orchestrator's `keep_removals` and the operator's `flai accept --keep-removal` need. It does not restore main's line with `flai stream restore`.

Sources: S-0859, I-0428.
