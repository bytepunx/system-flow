---
id: I-0581
title: An assistant's turn, or a start flai serve makes on its own, that fails for a provider's key says only the words, without the operators guide's reason and Why
class: defect
status: open
count: 1
cost: 15m
first_reported: 2026-12-29T20:34:53Z
last_reported: 2026-12-29T20:34:53Z
updated: 2027-01-02T08:59:07Z
---

# I-0581 An assistant's turn, or a start flai serve makes on its own, that fails for a provider's key says only the words, without the operators guide's reason and Why

## Description
An assistant's turn, or a start flai serve makes on its own, that fails for a provider's key says only the words, without the operators guide's reason and Why

## Instances

### 2026-12-29T20:34:53Z
Story: S-1071.
Found by the review of S-1071's diff. S-1071 gave a refusal that goes through a command's fatal event and the host API the operators guide's reason and section for a step kept to a shell. Two failures do not go that way, and keep only words. An assistant's turn that could not be started (`Run` in `flai/internal/serve/assistant.go`) records the error's text in the turn's result, the run, and the log. A start flai serve makes on its own, with no request to refuse, records the text in the run's `error` and `why` and in the journal. So a turn, or a card of a failed run, that stopped for an unset key names the variable and the Harnesses page, and shows neither the reason the key stays in a shell nor Why. A start the operator asked for shows both in its refusal, but the failed run's card shows neither after a reload, until Retry is refused again. A run already carries its `actions` for such a card; the shell step could be recorded beside them, and the dashboard's run line and the conversation could draw it.

## Remediation

Story S-1149 remediates this issue, created from it at 2027-01-02T08:59:07Z.
