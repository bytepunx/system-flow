---
id: T-4976
type: task
nature: remediation
title: The operators' and users' guides say that an upgrade waits for the assistant's answer, and what a cut answer says
status: done
parent: S-1148
owner: alex
created: 2027-01-02T10:26:33Z
updated: 2027-01-02T11:49:06Z
transitions:
  - to: ready
    at: 2027-01-02T11:44:43Z
    by: agent-S-1148
  - to: in-progress
    at: 2027-01-02T11:44:43Z
    by: agent-S-1148
  - to: done
    at: 2027-01-02T11:49:06Z
    by: agent-S-1148
stream: S-1148
tags: [docs]
touches: [docs/operators/index.md, docs/users/flai.md, docs/users/flaiover.md, docs/operators/runbooks/update.md]
after: [T-4974]
usage:
  source: log
  seconds: 263
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 184
      output: 7362
      cache_read: 1101184
      cache_write: 64192
      cost: 0.8817
---
# T-4976 The operators' and users' guides say that an upgrade waits for the assistant's answer, and what a cut answer says

## Work

- `docs/operators/index.md`, "Letting flai serve upgrade it": the upgrade waits for an assistant's turn sent from the dashboard too, within the same 45 minutes, and the two log lines it quotes change.
- `docs/users/flai.md`, the `flai assistant send` row and the text below the table: what the conversation says when Ctrl-C stops a turn, and that a turn in your shell runs on through an upgrade.
- `docs/users/flaiover.md`, "Assistant", its **Sending** and **Answering** items: you can send while an upgrade waits; for the short time flai installs the release a message is refused, stays in the box, and is sent again once flai is back; and an answer that a stop of flai serve cut says so in the chat and names the upgrade.

Check in `flaiover/src` that a refused send does keep its text in the box before the guide says so. If it does not, leave that out and file it with `flai issue new`.

It waits for T-4974, whose ADR fixes the words and the rules. It shares no path with the task of its layer.

## Done when

- The three guides describe the behavior as the ADR decides it, in the present tense.
- No guide says that an upgrade waits for jobs alone, or that only the operator can stop a turn.
- `flai check --strict`, the markdown lint, and the `operator-text` and `no-host-commands` tiers pass.

## Notes
