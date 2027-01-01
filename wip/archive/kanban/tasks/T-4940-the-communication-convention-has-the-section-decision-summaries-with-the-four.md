---
id: T-4940
type: task
nature: feature
title: The communication convention has the section Decision summaries, with the four rules and the reason for each
status: done
parent: S-1142
owner: alex
created: 2027-01-01T02:48:11Z
updated: 2027-01-01T18:48:52Z
transitions:
  - to: ready
    at: 2027-01-01T18:44:33Z
    by: agent-S-1142
  - to: in-progress
    at: 2027-01-01T18:44:34Z
    by: agent-S-1142
  - to: done
    at: 2027-01-01T18:48:52Z
    by: agent-S-1142
stream: S-1142
tags: [template]
touches: [design/conventions/communication.md, template/root/design/conventions/communication.md, design/conventions/README.md, template/root/design/conventions/README.md]
usage:
  source: log
  seconds: 258
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 92
      output: 3657
      cache_read: 448665
      cache_write: 32272
      cost: 0.4214
---
# T-4940 The communication convention has the section Decision summaries, with the four rules and the reason for each

## Work

Add `## Decision summaries` to the communication convention, above the baseline marker, the same here and in the template. It waits for no other task: ADR-0433 section 11 gives the rules and their limits.

- One sentence on what it is for: a decision made for the operator is a line in the ledger, read by someone who has not seen the thread.
- Four rules, each one bullet with its reason in a clause or a short sentence:
  - the verdict comes first, in a field of its own;
  - the verdict is one line of at most 25 words, and the reason has at most 120;
  - no ID in the verdict, and none elsewhere without words that say what it is;
  - no account of how the decision was reached.
- What becomes of a break: flai refuses the first two and an ID in the verdict when the decision is written, and `flai check` reports `threads.decision-summary`. Nothing can check the fourth, so it rests on the writer.
- Link to the ADR as the template's other conventions do. A rule's reason stays short here.

Put the topic `orchestration` on the heading, as the comment the other conventions use. The delegate's pack and the orchestrator's then hold the section, and a story on another subject does not carry it. If the delegate's pack turns out to leave it out, use the topic that reaches it, and say so in the narrative.

Say in the conventions' `README.md`, here and in the template, that the file also covers how a decision is summed up.

## Done when

- The section is the same in both files, and each rule has its reason.
- `flai prime --role decide` prints the section whole, and `flai prime --story` on a story without the topic leaves it out and names it among the sections left out.
- The file stays under the 120 lines a convention may have.
- `flai check --strict` and the markdown lint pass on the paths, here and on a project made from the template.

## Notes
