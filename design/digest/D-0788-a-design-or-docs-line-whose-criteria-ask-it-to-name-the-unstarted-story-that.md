---
id: D-0788
title: "A design or docs line whose criteria ask it to name the unstarted story that removes a gap writes 'Gap. S-nnnn adds…', never 'Gap until S-nnnn'; a story's criteria do not override the documentation convention's ban on forward references"
kind: decision
sources: [TH-1606, TH-1615, I-0525, I-0526, S-1030, S-1059]
topics: [documentation, conventions]
paths: [docs/operators/index.md, design/conventions/documentation.md]
date: 2026-12-24
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0788 A design or docs line whose criteria ask it to name the unstarted story that removes a gap writes 'Gap. S-nnnn adds…', never 'Gap until S-nnnn'; a story's criteria do not override the documentation convention's ban on forward references

S-1030's criteria asked the operators guide's shell list to name, for each gap, the E-0043 story that removes it. Its agent wrote rows in `docs/operators/index.md` such as "Gap until S-1043 adds…". It recorded in its Decisions (`wip/archive/agents/S-1030.md`) that "the story's criteria win there", and expected advisory `docs.unstarted-story` notes.

The orchestrator's review on TH-1606 made this a blocking finding:

> The project additions in `design/conventions/documentation.md` ban "until S-nnnn" forward references (I-0387, I-0414). Use the form the neighbouring rows use: "Gap. S-nnnn adds…" still names the story, as criterion 6 requires. Also word "adds a method" so it does not read as if the method is built already.

At the operator's send-back (TH-1615), S-1030's agent filed the finding as I-0525 and drafted S-1059 from it to reword the rows, rather than leaving them as written.

So the criteria and the convention both hold. A line that must name an unstarted story states the gap in the present tense and names the story as the one that adds the fix: "Gap. S-nnnn adds a method …". It never says "until S-nnnn", and never words the fix as if it were built. The same review found that `design/system/flai-cli.md` described `flai/internal/actions` and `run.status` as if they existed (I-0526): `design/system` describes what is built, and a decided but unbuilt part is worded as what its ADR decides.

S-1059 made that rewording, and closed I-0525. From its Decisions (`wip/archive/agents/S-1059.md`):

> Rows S-1030 wrote now read 'Gap. [S-nnnn] adds a method and a button for it'; the worktree-repair row names S-1057. … Line 123's 'Until S-0837' names a done story in the past tense and stays.

So the ban is on a forward reference to a story not yet done. A line that names a done story in the past tense, such as "Until S-0837, …", records history and may stay.

Sources: TH-1606, TH-1615, I-0525, I-0526, S-1059, and the Decisions of `wip/archive/agents/S-1030.md` and `wip/archive/agents/S-1059.md`.
