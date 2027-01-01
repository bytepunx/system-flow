---
id: T-4869
type: task
nature: remediation
title: Document how the assistant edits design and docs in the design and the users' guide, and close I-0624 and I-0585
status: done
parent: S-1131
owner: alex
created: 2026-12-31T23:54:19Z
updated: 2027-01-01T02:39:56Z
transitions:
  - to: ready
    at: 2027-01-01T02:38:48Z
    by: agent-S-1131
  - to: in-progress
    at: 2027-01-01T02:38:48Z
    by: agent-S-1131
  - to: done
    at: 2027-01-01T02:39:55Z
    by: agent-S-1131
stream: S-1131
tags: [flai]
touches: [design/system/strategic-agents.md, design/system/project-manifest.md, design/system/flai-cli.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, docs/users/flai.md, template/CHANGELOG.md, design/issues/I-0624-the-assistant-doesn-t-have-the-ability-to-work-on-any-file-under-design.md, design/issues/I-0585-the-assistant-cannot-record-an-adr-even-when-the-operator-asks-it-to-write-the.md, design/issues/summary.md, docs/operators/settings.md]
after: [T-4868]
usage:
  source: log
  seconds: 67
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 285
      output: 14240
      cache_read: 1268711
      cache_write: 129231
      cost: 1.3742
---
# T-4869 Document how the assistant edits design and docs in the design and the users' guide, and close I-0624 and I-0585

## Work

- `design/system/strategic-agents.md`, the section on the assistant: the permission's row in the table, a list item on what it opens and refuses, the role file's calls, and the lines that say it edits no file or that no permission opens an edit.
- `design/system/project-manifest.md`: the setting in the example of `roles.assistant.permissions`.
- `design/system/flai-cli.md`: what `flai guard` holds the assistant to, and `flai doc save` with no hash.
- `design/workflows/roles/README.md` and its template copy: the condition, the gated calls, and the permission.
- `docs/users/flai.md`: the permission's row and paragraph where the others are, with its risk, how to turn it on or allow it for one message, and what still goes through a story. Its section on `flai doc` says how a new document is made.
- `template/CHANGELOG.md`: the changed role file, and that `flai upgrade` brings the entry.
- Close I-0624 with `flai issue close I-0624 --reason "<what fixed it>"`. Close I-0585 the same way when the ADR of T-4864 opened `flai adr`; when it did not, leave it open.

It waits for T-4868, so that the documents say what the guard does.

## Done when

- Each document says what the code does, names the ADR, and says in no other place that the assistant cannot edit a document.
- I-0624 is closed with a reason naming the permission and the operator's step of turning it on. I-0585 is closed too, or the story's Notes say why not.
- `design/issues/summary.md` agrees with the issue files, and `flai check --strict` and the markdown lint are clean.

## Notes
