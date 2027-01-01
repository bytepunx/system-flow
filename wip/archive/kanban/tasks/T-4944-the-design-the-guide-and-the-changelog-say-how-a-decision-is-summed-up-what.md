---
id: T-4944
type: task
nature: feature
title: The design, the guide, and the changelog say how a decision is summed up, what flai refuses, and what flai check reports
status: done
parent: S-1142
owner: alex
created: 2027-01-01T02:48:59Z
updated: 2027-01-01T19:03:16Z
transitions:
  - to: ready
    at: 2027-01-01T19:02:32Z
    by: agent-S-1142
  - to: in-progress
    at: 2027-01-01T19:02:32Z
    by: agent-S-1142
  - to: done
    at: 2027-01-01T19:03:16Z
    by: agent-S-1142
stream: S-1142
tags: [cli, template]
touches: [design/system/strategic-agents.md, design/system/conventions.md, design/system/flai-cli.md, docs/users/flai.md, template/CHANGELOG.md]
after: [T-4942, T-4943]
usage:
  source: log
  seconds: 44
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 114
      output: 4526
      cache_read: 555191
      cache_write: 39934
      cost: 0.5215
---
# T-4944 The design, the guide, and the changelog say how a decision is summed up, what flai refuses, and what flai check reports

## Work

Describe what was built, in the present tense. It waits for the other tasks, since it says what the command, the check, and the role file turned out to do.

- **The strategic agents' design.** Write the subsection "The summary rules" in place of the decision that stands there: the rules, which of them stop a decision and which are reported, what counts as a word and as an ID that stands alone, and why a report stops no close-out. Keep to that subsection.
- **The conventions' design.** The row of `communication.md` in the table of topics names the section, and who reads it by its topic.
- **The CLI's design.** The refusals of `flai thread decide`, `threads.decision-summary` among the rules of `flai check`, with its level and what a check scoped to a story does with it, and the new file in the threads package.
- **The guide to flai.** The limits beside `flai thread decide`, with one refusal as it is printed. The new rule goes among the warnings `--strict` passes over, whose number the guide states in words, and among those `--record-issues` does not record.
- **The template's changelog**, under `Unreleased`: the convention's new section, the role file's new text, and the flai release they need.

Link to the convention for the rules' reasons, and to ADR-0433, rather than repeat either. Name no story still to come.

## Done when

- Each document says what flai does, checked against the commands' own output.
- The guide's count of warnings that `--strict` passes over matches its list.
- The numbers 25 and 120 agree in every document that states them.
- `flai check --strict` and the markdown lint pass on the paths.

## Notes
