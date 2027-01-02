---
id: T-4794
type: task
nature: improvement
title: The design says who reads agent prose, and that a writing rule carries its reason
status: done
parent: S-1114
owner: alex
created: 2026-12-31T05:04:05Z
updated: 2027-01-02T10:45:42Z
transitions:
  - to: ready
    at: 2027-01-02T10:45:34Z
    by: system-flow
  - to: in-progress
    at: 2027-01-02T10:45:34Z
    by: system-flow
  - to: done
    at: 2027-01-02T10:45:42Z
    by: agent-S-1114
stream: S-1114
tags: [template]
touches: [design/system/conventions.md, design/system/documentation-standard.md]
usage:
  source: log
  seconds: 8
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 2
      output: 1124
      cache_read: 261627
      cache_write: 15465
      cost: 0.1985
---
# T-4794 The design says who reads agent prose, and that a writing rule carries its reason

## Work

This comes first because a change to a convention lands in the design before the template (`CLAUDE.md`, "About this repository"). Two design documents state today's style, and would contradict the rewrite if they stayed as they are.

- `design/system/conventions.md`, "File format": the sample says "no rationale beyond a clause", and sends any longer reason to a link. Say instead that a rule gives its reason in a few words, because an agent applies a bare rule literally and judges with one that says why. A link stays the place for a longer reason.
- `design/system/conventions.md`, "Baseline topics": the row for `communication.md` lists "one idea per sentence". Replace that with what the rewritten convention covers: who the reader is, what goes beside an ID, full sentences that say how they relate, and a few lines for the operator above the record for agents. Keep what the row says of the section `Decision summaries`, which S-1142, the story that set the rules for summing up a decision, added after this task was first written.
- `design/system/documentation-standard.md`, "Language": it says "Keep sentences short." Bring it in line with the new rules, and link the communication convention for them rather than repeat them.

Leave `design/system/agent-prose.md` alone. Its table of today's rules is a finding dated 2026-10-16, and S-1116, the research story of this epic, extends that document.

## Done when

- Neither document asks for short sentences or one idea per sentence, and neither says a rule goes without its reason.
- The limit of 120 lines per convention, and the rule that a longer reason is a link, still stand.
- `flai check --strict` and the markdown lint are clean for the story.

## Notes
