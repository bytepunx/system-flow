---
id: T-4806
type: task
nature: research
title: "Revise the document's recommendation: which of the nine earlier steps stand, which change, and what is proposed instead"
status: backlog
parent: S-1116
owner: alex
created: 2026-12-31T05:17:37Z
updated: 2026-12-31T05:17:37Z
transitions: []
stream: S-1116
tags: [template]
touches: [design/system/agent-prose.md, design/system/README.md]
after: [T-4805]
---
# T-4806 Revise the document's recommendation: which of the nine earlier steps stand, which change, and what is proposed instead

## Work

It comes last because it draws on all the findings before it.

Revise the Recommendation that closes `design/system/agent-prose.md`. It lists nine steps from October, aimed at making prose shorter. The complaint now is that the prose is hard to follow, which a shorter text can make worse.

- **Give each of the nine steps a verdict:** it stands, it changes, or it falls, with the reason in a sentence. Name each step in words every time. The operator asked for that when these same steps were put to them by number (D-0435, their answer of 2026-10-31).
- **Look hardest at the word budgets**, the second and third steps. The epic holds that a budget rewards compression, which is the fault itself. Say whether the sources and the trial bear that out.
- **Check what has been built since.** The epic says none of the nine was, but ADR-0179 already limits the inbox in a tool's answer to the threads on the agent's own story, which was part of the step to read less. Say what is left of each such step.
- **Say what is proposed instead,** in order, each with what it needs and what would show it worked. The count of bare IDs from T-4802 can be taken again later, so it can serve as a measure.
- **Say what the findings correct in this epic's other two stories:** S-1114, which rewrites the conventions around the reader, and S-1115, which adds the cold read before review. Neither waits for this one. If either is still open, tell its agent or its planner's thread what to correct; if it has landed, put the correction among the proposals.

Create no follow-up story. The document proposes, and the operator chooses at review.

Then bring the rest of the document in line: the introduction says what the document now covers, the front matter's topics gain `communication` so that a story about writing is given this document, and its row in `design/system/README.md` names the new finding. The document is itself agent prose for a cold reader, so read the new text through once as one, or have a fresh sub-agent do it, and fix what is lost on them.

## Done when

- Each of the nine steps, named in words, has a verdict and a reason.
- The recommendation says what is proposed instead, in order, and says that no story was created.
- It says what, if anything, the findings correct in the other two stories, and an open one has been told.
- The introduction, the topics, and the row in `design/system/README.md` match what the document holds.
- `flai check --strict` and the markdown lint are clean for the story.

## Notes
