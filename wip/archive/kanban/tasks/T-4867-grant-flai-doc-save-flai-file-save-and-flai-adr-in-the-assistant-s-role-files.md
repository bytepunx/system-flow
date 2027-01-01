---
id: T-4867
type: task
nature: remediation
title: Grant flai doc save, flai file save, and flai adr in the assistant's role files under edit_documents, with how to edit a document
status: done
parent: S-1131
owner: alex
created: 2026-12-31T23:53:53Z
updated: 2027-01-01T02:05:13Z
transitions:
  - to: ready
    at: 2027-01-01T02:02:49Z
    by: agent-S-1131
  - to: in-progress
    at: 2027-01-01T02:02:49Z
    by: agent-S-1131
  - to: done
    at: 2027-01-01T02:05:13Z
    by: agent-S-1131
stream: S-1131
tags: [flai]
touches: [flai/internal/roles/conditions.go, flai/internal/roles/conditions_test.go, flai/internal/roles/baseline_test.go, flai/internal/roles/baseline/assistant.md, design/workflows/roles/assistant.md, template/root/design/workflows/roles/assistant.md, flai/internal/roles/documents_test.go, flai/internal/roles/roles.go]
after: [T-4865, T-4866]
usage:
  source: log
  seconds: 144
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 249
      output: 12411
      cache_read: 1105708
      cache_write: 112628
      cost: 1.1977
---
# T-4867 Grant flai doc save, flai file save, and flai adr in the assistant's role files under edit_documents, with how to edit a document

## Work

Let the role file grant the calls T-4864's ADR opens, and tell the assistant how to use them.

- In `flai/internal/roles/conditions.go`: the condition the ADR names, such as `under-documents`, with what it allows in one line. Then the `Gated` and `PlainGated` rows of `flai doc save`, `flai file save`, `flai adr new`, `flai adr accept`, and `flai adr topics` under the permission, as D-0689 says. A role the project defines may name these calls today: check what the new rows change for one, and keep it working.
- In the three copies of the assistant's role file, above the marker: a `permissions` entry for the setting, the description, step 6's list, and step 14, which says it edits no file.
- Add a step on documents. Read the file and its hash with `flai doc show --json`, or `flai file show`. Write the new content to a file under the temporary folder. Save it with `flai doc save <path> --hash <hash> --message "<what>"`, or `flai file save`, reading that file. Record a decision with `flai adr new --autocommit`. On a conflict, load the file again and redo the edit. On a refusal by the check, fix what it names.
- Say there that a document is saved so and not written from the shell under `run_commands`, and that a role file, a formula, and the board change through a story, which it offers to draft.
- Say there that in a file under `design/conventions/` it writes only below the marker, `<!-- system-flow:end-of-baseline -->`. The text above it comes from the template. The orchestrator asked for this line on TH-1825.

It waits for T-4866, whose permission the entry names, and for T-4865, whose way of making a new document the step describes.

## Done when

- `flai check --strict` passes with the new role files, and `flai/internal/roles/baseline_test.go` finds the three copies equal and an entry for every permission of the assistant's.
- The step on documents names the conventions' marker and what goes through a story.
- Tests cover the entry as valid for the assistant.
- Tests cover the `roles.grant` findings: the entry in another role's file, a call named plainly where it needs the condition, and the condition on a call it does not qualify.
- `flai test` on the changed paths passes.

## Notes
