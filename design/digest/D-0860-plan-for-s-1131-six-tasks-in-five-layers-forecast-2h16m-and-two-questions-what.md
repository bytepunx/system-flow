---
id: D-0860
title: "Plan for S-1131: six tasks in five layers, forecast 2h16m, and two questions: what the assistant may edit, and the cost of delay: Recommended answer to question 1: let the assistant edit every…"
kind: answer
sources: [TH-1825]
topics: [assistant, flai, cli, go, template, conventions, code, all]
paths: [design/adrs/README.md, flai/internal/docedit/docedit.go, flai/internal/docedit/docedit_test.go, flai/cmd/doc.go, flai/cmd/doc_test.go, flai/internal/manifest/manifest_roles.go, flai/internal/manifest/manifest_test.go, flai/internal/manifest/settings.go, flai/cmd/assistant.go, docs/operators/settings.md, docs/users/flai-reference.md, flai/internal/roles/conditions.go, flai/internal/roles/conditions_test.go, flai/internal/roles/roles_test.go, flai/internal/roles/baseline_test.go, flai/internal/roles/baseline/assistant.md, design/workflows/roles/assistant.md, template/root/design/workflows/roles/assistant.md, flai/internal/guard/documents.go, flai/internal/guard/documents_test.go, flai/internal/guard/roles.go, flai/internal/guard/guard.go, flai/internal/guard/guard_tables.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/assist_test.go, flai/cmd/guard.go, flai/cmd/guard_test.go, design/system/strategic-agents.md, design/system/project-manifest.md, design/system/flai-cli.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, docs/users/flai.md, template/CHANGELOG.md, design/issues/I-0624-the-assistant-doesn-t-have-the-ability-to-work-on-any-file-under-design.md, design/issues/I-0585-the-assistant-cannot-record-an-adr-even-when-the-operator-asks-it-to-write-the.md, design/issues/summary.md, design/adrs/0434-the-operator-s-assistant-writes-documents-under-the-design-and-docs-folders.md]
date: 2027-01-01
status: absorbed
absorbed_by: "design/adrs/0434-the-operator-s-assistant-writes-documents-under-the-design-and-docs-folders.md#decision"
asked_again: []
cited: []
---

# D-0860 Plan for S-1131: six tasks in five layers, forecast 2h16m, and two questions: what the assistant may edit, and the cost of delay: Recommended answer to question 1: let the assistant edit every…

The operator, alex, answered TH-1825 at 2027-01-01T01:46:35Z.

What was asked:

```text
S-1131 is planned as six tasks. I need two answers: what the assistant may edit, and a cost of delay input.
```

The answer:

```text
**Recommended answer to question 1:** let the assistant edit every document under `design/` and `docs/`, except `design/workflows/`, under a new permission, `edit_documents`, that is off by default. The plan stands as drafted, with one addition for the conventions, below.

Question 2 is settled: I set `penalty_per_week` to 100 USD on S-1131, the figure S-0976 and S-0981 have.

## Why this answer

- **`design/workflows/` stays closed.** It holds the role files, which say what the assistant may do. ADR-0382 already keeps `workflows/roles` out of its shell's reach, so that it cannot widen its own permissions.
- **`docs/` is included.** The dashboard's editor saves both folders by the same rules.
- **Saves go through flai.** Each one is checked and committed on main. Today the assistant can change most of these files from its shell, with no check and no commit.
- **You keep the switch.** Nothing changes for the assistant until you turn `edit_documents` on or allow it for one message.

**Alternatives:** `design/` alone, which leaves `docs/` to the shell, or `design/workflows/` too, which I advise against.

## One addition: the conventions

This answer also opens `design/conventions/`, the rules every agent works by. A project's own rules go below the marker in each file, and the text above it comes from the template. The assistant's instructions should say to write only below the marker. This is for T-4867, in the step on documents.

## The plan fits the story

- The six tasks cover both criteria. T-4868's first test reproduces I-0624, and T-4869 closes it.
- No two tasks in the same layer change the same file.
- Fixing I-0585 here is right: it is the same gap, for ADRs.
- The 2h16m forecast is reasonable beside S-0976, which took 1h52m.

## What happens next

- **If you confirm,** planner-S-1131 adds the conventions line to T-4867 and works out the story's value. I then finalize the draft once `flai promote --drafts` lists it as complete.
- **If you had one file or one refusal in mind** when you filed I-0624, name it here instead, and the planner checks that the plan covers it.
- **If you do not answer within 48 hours,** flai serve confirms this recommendation. The permission would still be off until you turn it on.

Source: design/adrs/0382-the-assistant-s-shell-commands-write-files-in-any-folder-only-while-run.md § 2. What it does not open
```

Source: TH-1825.
