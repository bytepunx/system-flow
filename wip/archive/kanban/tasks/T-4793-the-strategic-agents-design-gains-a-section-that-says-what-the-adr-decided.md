---
id: T-4793
type: task
nature: research
title: The strategic agents design gains a section that says what the ADR decided about the delegate and links its table of stories
status: done
parent: S-1113
owner: alex
created: 2026-12-31T01:39:52Z
updated: 2027-01-01T01:46:07Z
transitions:
  - to: ready
    at: 2027-01-01T01:45:09Z
    by: agent-S-1113
  - to: in-progress
    at: 2027-01-01T01:45:09Z
    by: agent-S-1113
  - to: done
    at: 2027-01-01T01:46:07Z
    by: agent-S-1113
stream: S-1113
tags: [cli, dashboard, template]
touches: [design/system/strategic-agents.md]
after: [T-4791]
usage:
  source: log
  seconds: 58
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 88
      output: 3933
      cache_read: 375341
      cache_write: 32871
      cost: 0.4171
---
# T-4793 The strategic agents design gains a section that says what the ADR decided about the delegate and links its table of stories

## Work

Criterion 3. Waits for T-4791, whose ADR it describes. It changes another file than T-4792, so the two can run together.

Add the section `## The delegate (E-0046)` to `design/system/strategic-agents.md`, after the merger's. Say what the ADR decided, with a subsection for each part: how it starts, what it decides, its settings, credentials, the preferences record, the ledger and the overrule, the summary rules, and the overrule rate. Each story of E-0046 then rewrites its own subsection, and two of them do not meet in one paragraph.

- Say in one sentence at the top that the section holds the decision, and link the ADR and its table `The stories that build it` for what builds each part.
- Name no story of E-0046 by ID, and write no "until" or "a later story": `flai check` advises `docs.unstarted-story`, and `documentation.md` asks for neither.
- Link the sections on the orchestrator's threads and on the assistant rather than repeat them. Change neither: they describe what runs today.
- Bump `updated`.

## Done when

- The section covers each part above, agrees with the ADR as answered, and links the ADR and its table.
- Nothing in it reads as built that is not.
- `flai check --strict` and the markdown lint pass, with no `docs.unstarted-story` on the file from this section.

## Notes
