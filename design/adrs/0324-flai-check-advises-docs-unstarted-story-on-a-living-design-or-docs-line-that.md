---
id: ADR-0324
title: flai check advises docs.unstarted-story on a living design or docs line that names a story in backlog or ready
status: accepted
date: 2026-11-28
supersedes: []
superseded_by: []
---

# ADR-0324 flai check advises docs.unstarted-story on a living design or docs line that names a story in backlog or ready

## Context

[I-0414](../issues/I-0414-sibling-stories-of-one-adr-each-rewrite-the-same-nothing-else-reads-the-keys.md) and [I-0387](../issues/I-0387-stories-of-one-epic-rewrite-the-same-section-of-one-design-document-so.md) are one shape. The stories of one ADR or one epic each rewrote one sentence of a hub design document, and its twin in a runbook. The sentence listed which stories had landed and which were still to come. ADR-0312's S-0807, S-0809, S-0810, S-0811, and S-0812 each rewrote the line in `design/system/workflow.md` that said which steps read the suite keys yet. Each acceptance stopped the next sibling's rebase on that line, and S-0811 was sent back from review three times.

The section merge of [ADR-0287](0287-a-section-merge-merges-a-paragraph-both-sides-change-by-its-sentences-keeping.md) merges a paragraph by its sentences, and [ADR-0314](0314-a-section-merge-merges-a-line-both-sides-change-by-its-words-keeping-both.md) a line by its words. Neither can settle two sides that rewrite the same words. The line was also wrong between acceptances: a living document says what is, and a list of stories still to come says what the board says, in a place each later sibling must edit.

A story's ID in such a line is the mark of it. A story in progress names itself on its own branch, and a done story names what it changed. A story in backlog or ready has changed nothing yet.

## Decision

`flai check` gives the advisory warning `docs.unstarted-story` on each line of a markdown file under the design or docs folder that names a story in backlog or ready, one warning per line and story.

- The files are those whose front matter `flai check` already reads: ADRs, `README.md` indexes, and the folders it checks by their own rules, conventions, issues, experiments, analysis, and the digest, are left out.
- A story is named by its ID as a word, `S-` and its digits in capitals, outside fenced code and inline code spans. A lowercase anchor such as `s-0810` names none.
- The status is read by the workflow's kinds: a story in a state of the `queue` kind, `backlog` or `ready` on the baseline, not archived. A story in progress, in review, done, cancelled, or one that does not exist gives none.
- The message names the story and its status, and says to describe what is true now and leave a story's plan to the board.
- It is advisory, as `wip.after-reason` is ([ADR-0230](0230-a-ready-story-whose-claim-overlaps-a-story-in-progress-is-held-only-when-a.md)): `--strict` passes over it.
- A check scoped to a story leaves it out when its file is outside the story, as it leaves out `item.archive`: the close-out records no issue for another story's document. On a file the story changes it stays, advisory.

## Consequences

- The first sibling to write a line of stories still to come sees the warning at its close-out, on a file it changes, before the line reaches main.
- A document says what each step does now, in a line of its own, so siblings change different lines and the section merge settles them.
- A document that names a backlog story for good reason, such as a design that points at the story filed to measure it, keeps a warning on that line; writing the ID in a code span, or leaving the plan to the board, silences it.
- A story that moves to in-progress clears every warning that names it, without an edit.

## Alternatives considered

- An error: too strong. A backlog story can be named for good reason, and an error would stop close-outs on lines another story owns.
- Matching words such as "still to come" or "not yet": brittle, and the words vary from story to story.
- Nothing beyond the conventions: a rule only an agent reads did not stop I-0387 from recurring as I-0414, and the first sibling's close-out would not have seen the line.
