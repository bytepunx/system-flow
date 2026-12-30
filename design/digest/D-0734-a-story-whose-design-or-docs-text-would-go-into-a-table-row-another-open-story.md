---
id: D-0734
title: A story whose design or docs text would go into a table row another open story also edits writes it in a section of its own, since the trial merge conflicts on a row both change even in different words
kind: decision
sources: [S-0922, S-0917, S-1030, S-1069, S-1050, S-1052, S-1084]
topics: [documentation, git, stream-sync]
paths: [design/system/flai-cli.md, design/system/workflow.md, design/conventions/work-management.md, design/system/flaiover-dashboard.md, flaiover/src/lib/components/SettingsPanel.svelte]
date: 2026-12-09
status: active
absorbed_by: ""
asked_again: []
cited: [S-1030, S-1071, T-4362, T-4704, T-4721]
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

The row need not move when both stories leave it. S-0917 met the same conflict on the `flai accept` row with S-0916 (MS-0781) and S-0902 (MS-0782), and the stories settled that none narrows its change. S-0916's agent gave the reason on MS-0781:

> A section merge settles a table row both sides change by its words (ADR-0314), so whichever rebase goes second settles it. `git merge-tree`'s trial does not.

So the trial merge's report on a row is not yet a conflict the acceptance stops on. When each side changes different words, whichever story lands second keeps the other's row and puts its own words back. MS-0782 closed as merging cleanly at S-0917's next sync.

Sources: S-0922's narrative, `wip/archive/agents/S-0922.md` § Decisions; S-0917's, `wip/archive/agents/S-0917.md` § Decisions; `wip/messages/MS-0777-t-3917-of-s-0922-changed-paths-s-0917-s-claim-covers.md`; `wip/messages/MS-0781-t-3903-of-s-0916-changed-paths-s-0917-s-claim-covers.md`; `wip/messages/MS-0782-t-3868-of-s-0902-changed-paths-s-0917-s-claim-covers.md`.

S-1030 did the same: its inventory of the steps the operator is told to take went into `design/system/flaiover-dashboard.md` as a section of its own, § Actions a message carries (E-0043), since seven other E-0043 stories claim that file. From its Decisions (`wip/archive/agents/S-1030.md`): "The new design section is a section of its own (D-0734)."

S-1069 did the same in `design/system/workflow.md`. Its review rule first went into the in-progress to review row of § Transitions, near text S-1070 also changed, and the trial merge conflicted (MS-0928). It moved the rule to a bullet of its own under § Definition of done, and the next sync found the two merging cleanly. From its Decisions (`wip/archive/agents/S-1069.md`):

```text
S-1069 moved its review sentences out of the in-progress to review row of
workflow.md § Transitions into a Definition of done bullet, so story/S-1069
merges cleanly with story/S-1070.
```

It took the same care with a list. S-1065 adds a bullet to `design/conventions/work-management.md` right after the "Tick each acceptance criterion" bullet, so S-1069 put its own new bullet one bullet further down. An unchanged bullet then stands between the two insertions (MS-0922).

S-1050 did the same in `design/system/flaiover-dashboard.md`, which several E-0044 stories claim. From its Decisions (`wip/archive/agents/S-1050.md`): "in a paragraph of its own so that sibling stories' edits to that section still merge".

A paragraph of its own is not enough when two stories both add theirs at the end of one section. S-1052 and S-1053 did so in `design/system/flaiover-dashboard.md` § Links to artifact IDs, and the trial merge conflicted there (MS-0981). S-1052 moved its paragraph up, before one that neither story changes, and the next sync found the two merging cleanly. From its Decisions (`wip/archive/agents/S-1052.md`): "Moved the Board cards paragraph before the Markdown paragraph rather than at the section's end." So a story puts its new paragraph between two that stand already, not at the end where a sibling adds its own.

Code meets the same conflict where two stories each insert a line at one place. S-1084 and S-1054 each added a component import at the same line of `flaiover/src/lib/components/SettingsPanel.svelte`, and the trial merge conflicted there (MS-0989). S-1084 moved its own import up beside the other `$lib` imports and left S-1054's where it was. From its Decisions (`wip/archive/agents/S-1084.md`): "This story moved its own, so the two merge."

That works for two different imports. When both stories import the same component on different lines, the trial merge and the rebase are clean and leave the import twice, which only svelte-check finds (I-0599).
