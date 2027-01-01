---
id: D-0861
title: flai guard's elsewhere takes a story's worktree for this project's own folder, so a rule that holds a command to the main checkout compares the folder with the root itself, as offMain does
kind: decision
sources: [S-1131]
topics: [flai, assistant, code]
paths: [flai/internal/guard/documents.go, flai/internal/guard/elsewhere.go, flai/internal/guard/documents_test.go]
date: 2027-01-01
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0861 flai guard's elsewhere takes a story's worktree for this project's own folder, so a rule that holds a command to the main checkout compares the folder with the root itself, as offMain does

`elsewhere` in `flai/internal/guard/elsewhere.go` tells whether a shell line runs in the assistant's project. It counts a folder as the project's when it lies below the root or in a worktree of its repository. A story's worktree therefore passes, and so does a folder below the root with a manifest of its own, such as `template`. flai acts on the project of the folder it runs in, so a command there writes on a story's branch or in another project.

S-1131 had to hold the assistant's document saves to the main checkout ([ADR-0434](../adrs/0434-the-operator-s-assistant-writes-documents-under-the-design-and-docs-folders.md) § 3). From its Decisions (`wip/archive/agents/S-1131.md`):

> A save must run at the root of the main checkout, on a line of its own. `elsewhere` in `flai/internal/guard` takes a story's worktree for this project's own folder, so the document rule checks the folder itself (`held.offMain`).

`offMain` in `documents.go` refuses a line when any folder it may run in is not the root, or when the session's own project is a worktree. A later guard rule for a command that must run on the main checkout uses it, and does not rely on `elsewhere` alone. `documents_test.go` has the cases of a `cd` into a worktree and into `template`.

Source: S-1131.
