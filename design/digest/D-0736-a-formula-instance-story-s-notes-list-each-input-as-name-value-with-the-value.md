---
id: D-0736
title: "A formula instance story's Notes list each input as name=value with the value raw, unquoted, since Notes are descriptive text no shell runs; only a flai or script step's run line quotes a value"
kind: decision
sources: [S-0904, I-0393]
topics: [formulas, flai, cli]
paths: [flai/cmd/formula.go, flai/internal/formulas/formulas.go]
date: 2026-12-10
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0736 A formula instance story's Notes list each input as name=value with the value raw, unquoted, since Notes are descriptive text no shell runs; only a flai or script step's run line quotes a value

S-0904 fixed [I-0393](../issues/I-0393-a-formula-input-s-value-is-substituted-raw-into-a-step-s-command-line-and-only.md): `Formula.Filled` now fills each `{{name}}` in a `flai` or `script` step's run line with `formulas.ShellWord` of its value, as [ADR-0362](../adrs/0362-a-formula-input-s-value-fills-a-flai-or-script-step-s-run-line-as-one-shell.md) records.

The story's agent left the instance story's `## Notes` as they were, written by `flai/cmd/formula.go`: they list each input as `name=value` with the value raw. Its narrative (`wip/archive/agents/S-0904.md`, Decisions) gives the reason: "That is descriptive text, not a command an agent runs." ADR-0362 §2 lists the title, description, step titles, and role prompts as filled with plain text, and does not name the Notes, so a later review of formula quoting need not quote them.
