---
id: T-4795
type: task
nature: improvement
title: The communication convention describes the reader and gives each writing rule its reason, in the template and here
status: done
parent: S-1114
owner: alex
created: 2026-12-31T05:04:15Z
updated: 2027-01-02T10:47:00Z
transitions:
  - to: ready
    at: 2027-01-02T10:46:48Z
    by: system-flow
  - to: in-progress
    at: 2027-01-02T10:46:48Z
    by: system-flow
  - to: done
    at: 2027-01-02T10:47:00Z
    by: agent-S-1114
stream: S-1114
tags: [template]
touches: [template/root/design/conventions/communication.md, design/conventions/communication.md, template/root/design/conventions/README.md, design/conventions/README.md]
after: [T-4794]
usage:
  source: log
  seconds: 12
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 2
      output: 1198
      cache_read: 278746
      cache_write: 16477
      cost: 0.2115
---
# T-4795 The communication convention describes the reader and gives each writing rule its reason, in the template and here

## Work

It waits for T-4794, which sets in the design how a rule and its reason are written.

Rewrite the template's copy first, then put the same words above the marker in this repository's copy.

- **The reader.** Open `## Rules` with who reads: the operator, arriving cold after hours away, between other work, who has not seen what the agent did and does not remember what an ID stands for.
- **Reasons.** Give each writing rule why it exists, in a few words.
- **IDs.** Replace "Refer to things via item ID, the file path, or the person". An ID is a link for the reader who wants to dig in, and where it first appears a parenthetical or an aside recalls what the thing is. Give one example that does this and one that does not, each short, and say they are one case, because models copy examples closely. The dashboard links a bare ID by itself, so the words beside it are what the writer adds.
- **Sentences.** Replace "one idea per sentence" and "short sentences with verbs" with full sentences that say how they relate, with "because" and "so" kept. Keep "leave things out rather than compressing them in", and reword the "Shorter." before it, which on its own asks for compression.
- **The top of a report.** Add that a report or a thread entry for the operator opens with a few lines that stand alone, with the detailed record for agents below them.
- **The section `Decision summaries`.** Leave it as it is, heading and topic included. S-1142, the story that set the rules for summing up a decision, added it after this task was first written. It already gives each rule its reason, `flai thread decide` enforces its limits, and the delegate's role file and a test name its heading. The pack leaves the section out for this story, so read it in the file, and see that the new rule on IDs says nothing against its rule that a verdict holds no ID.
- **What must survive.** List every rule of the old file in the narrative with where it went. The rules on failures and partial work, on questions and recommendations, on decisions and their reasons, and on when to ask or proceed all stay.
- **This repository's additions.** The rule that a report names story IDs and file paths asks for IDs alone. Word it to agree with the new rule on IDs, and keep what it asks for: the IDs, the paths, and what the operator does next.
- **The conventions' `README.md`, both copies.** It says "Rationale, when it exists, is a link". Say that a rule gives its reason in a few words, and that a longer one is a link.

Add no word budget: the story's Notes leave them out because a budget rewards compression. The limits in `Decision summaries` stay, since they are for one line in a list and not for prose.

## Done when

- Criteria 1 to 5 of the story hold in both copies, and the two are the same above the marker.
- The narrative lists each old rule with the new one that carries it, and none about failures, questions, or decisions is missing.
- The section `Decision summaries` is unchanged in both copies, and no new rule contradicts it.
- The file reads as its own rules ask: full sentences, and no ID without words beside it.
- The file is under 120 lines, and `flai check --strict` and the markdown lint are clean for the story.

## Notes
