---
id: T-4145
type: task
nature: feature
title: Tell the assistant in its three role files to file in system-flow each time it sends the operator to a shell
status: done
parent: S-0978
owner: alex
created: 2026-12-16T16:16:07Z
updated: 2026-12-16T22:13:18Z
transitions:
  - to: ready
    at: 2026-12-16T21:48:14Z
    by: agent-S-0978
  - to: in-progress
    at: 2026-12-16T21:48:14Z
    by: agent-S-0978
  - to: done
    at: 2026-12-16T22:13:18Z
    by: agent-S-0978
stream: S-0978
tags: [cli]
touches: [flai/internal/roles/baseline/assistant.md, design/workflows/roles/assistant.md, template/root/design/workflows/roles/assistant.md, flai/internal/roles/baseline_test.go]
after: [T-4143]
usage:
  source: log
  seconds: 1504
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1739
      output: 6628
      cache_read: 1053032
      cache_write: 64808
      cost: 0.8682
---
# T-4145 Tell the assistant in its three role files to file in system-flow each time it sends the operator to a shell

## Work

Add one numbered step to the body of `flai/internal/roles/baseline/assistant.md` and copy the file unchanged to `design/workflows/roles/assistant.md` and `template/root/design/workflows/roles/assistant.md`. The step says:

- When the assistant has to tell the operator to do by hand something flai or flaiover could do, it files that gap in the same turn. It runs `flai issue list --upstream` first, bumps the open issue for the same gap with `flai issue bump --upstream I-nnnn`, and otherwise runs `flai issue new --upstream`. Its answer names the issue by its ID and the project system-flow (criteria 1 and 2).
- The issue says what the operator asked for, what the assistant could not do and why, and what the operator did instead. It holds no secret, no customer data, and nothing copied from the other project's files (criterion 3).
- It files nothing for a permission that is only off, which it asks for as step 6 says, for a step a document keeps in a shell for a reason, or for a gap that is the other project's own to fix. It names friction as S-0977's ADR does (criterion 4).
- When the command says no system-flow project is served, the answer says the gap was not recorded and gives the issue's text. It files it nowhere else (criterion 5).

Keep step 5, which writes issues in the assistant's own project with `issue_new` and `issue_bump`, as it is. Keep the description in front matter true to the new step. The guard already grants `flai issue new` and `bump`, and T-4144 passes `--upstream`.

`flai/internal/roles/baseline_test.go` compares the baseline with the template's copy only. Make it compare `design/workflows/roles/assistant.md` too, unless another test already does (criterion 7).

Waits for T-4143, whose commands the step names. Runs beside T-4144, which changes other files.

## Done when

- [ ] The three copies of the assistant's role file carry the step, word for word.
- [ ] A test fails when any of the three copies differs from the others.
- [ ] `flai check --strict` reports no `roles.*` finding, and `flai test` passes on the changed paths.

## Notes

S-0976 changes the same three files under its own permissions. Each story adds its own step or entry, so a trial merge should settle them.
