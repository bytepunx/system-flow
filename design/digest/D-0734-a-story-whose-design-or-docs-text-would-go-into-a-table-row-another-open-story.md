---
id: D-0734
title: A story whose design or docs text would go into a table row another open story also edits writes it in a section of its own, since the trial merge conflicts on a row both change even in different words
kind: decision
sources: [S-0922, S-0917]
topics: [documentation, git, stream-sync]
paths: [design/system/flai-cli.md]
date: 2026-12-09
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0734 A story whose design or docs text would go into a table row another open story also edits writes it in a section of its own, since the trial merge conflicts on a row both change even in different words

S-0922 and S-0917 were open at once, and both changed the same one-line table rows of `design/system/flai-cli.md`: the `flai verify` row and the send-back and acceptance text. Each changed different words, but git merges a row as one line, so the trial merge at `flai stream sync` reported a conflict in that file (MS-0777).

From S-0922's narrative (`wip/archive/agents/S-0922.md`, Decisions):

```text
T-3917: design/system/flai-cli.md's text for S-0922 sits in a section of its
own, The send-back and the pending trial, rather than in the flai verify and
flai accept rows, since S-0917 edits those same rows and the trial merge
conflicted there (MS-0777, closed once the sync merged cleanly).
```

S-0917's agent read the conflict on MS-0777 as "two hunks. In each, both stories edit different words of the same one-line table row, which git cannot merge." Once S-0922 moved its text to a section of its own, the next sync found the two branches merging cleanly and closed the conversation.

So a story's agent whose design or docs text would go into a table row, or another single line, that a sibling open story also edits writes it in a section or paragraph of its own and links it from the row only if needed. Neither story then waits on the other in `after:`. The documentation convention's project additions ask the planner the same for stories of one epic or ADR. D-0644 is the same remedy for Go test files.

Sources: S-0922's narrative, `wip/archive/agents/S-0922.md` § Decisions; S-0917; `wip/messages/MS-0777-t-3917-of-s-0922-changed-paths-s-0917-s-claim-covers.md`.
