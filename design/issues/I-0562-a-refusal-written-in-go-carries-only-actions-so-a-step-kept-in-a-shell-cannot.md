---
id: I-0562
title: A refusal written in Go carries only actions, so a step kept in a shell cannot carry the operators guide's reason and section
class: defect
status: closed
count: 1
cost: 20m
first_reported: 2026-12-28T23:33:40Z
last_reported: 2026-12-28T23:33:40Z
updated: 2026-12-29T10:49:01Z
---

# I-0562 A refusal written in Go carries only actions, so a step kept in a shell cannot carry the operators guide's reason and section

## Description
A refusal written in Go carries only actions, so a step kept in a shell cannot carry the operators guide's reason and section

## Instances

### 2026-12-28T23:33:40Z
Story: S-1056.
S-1056's criterion 2 asked that the key refusals (`providerKeys`, B43; `spendOf`, B75) and the auto-approve part of `startAllowed` (B45) carry the operators guide's reason in place of an action, as a shell-only step's refusal does (ADR-0402 § 3). The dashboard's Refusal reads `data.reason` and `data.guide`. But a refusal flai serve gives reaches the host API through a command's fatal event, and `cmd/root.go`'s fatal names only `actions`. The host API's `outcome` copies only those, and sets `reason` and `guide` only for a host action that is off (`offerTurnOn` in `writes_outcome.go`). So these refusals carry no action and no guide link. Their words point at the Harnesses page, and the operator waived the part.

## Remediation

Let a Go error carry a shell-only step beside its words: a reason, the operators guide's words for why the step stays in a shell, and the guide's section, through a constructor in `flai/internal/actions` next to `WithActions`. Then `cmd/root.go`'s fatal event names them as it names `actions`, and the host API's `outcome` (`writes_outcome.go`) copies them into the refusal's `data.reason` and `data.guide`, as `offerTurnOn` does for a host action that is off. Hold the reasons to the shell list as `shellReasons` is held. Then `providerKeys` (B43) and `spendOf` (B75) carry the key row's reason, and `startAllowed` (B45) carries auto-approve's, and the dashboard's Refusal shows them with the guide's link.

Story S-1071 remediates this issue, created from it at 2026-12-28T23:35:23Z.
Closed 2026-12-29T10:49:01Z: Fixed by S-1071. A Go error carries a step kept to a shell with actions.WithShellStep, the operators guide's reason and section; the fatal event names both as reason and guide, and the host API's outcome copies them into the refusal's data. providerKeys (B43) and spendOf (B75) carry the key row's reason, and startAllowed (B45), which only a story's agent goes through, carries auto-approve's beside its button. A start that failed keeps the step its error carried, for a story's agent, the planner, the analyzer, the curator, the orchestrator, the merger, or a project's role. The dashboard's ShellStep draws the reason and Why, alone or under the buttons, where the operator starts, retries, plans, runs a role, or commits with an agent, from a page, the board's card menu, or an action's button.
