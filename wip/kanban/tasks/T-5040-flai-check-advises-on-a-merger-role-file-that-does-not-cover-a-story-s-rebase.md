---
id: T-5040
type: task
nature: remediation
title: flai check advises on a merger role file that does not cover a story's rebase merge, and this repository's covers one
status: backlog
parent: S-1165
owner: alex
created: 2027-01-02T11:56:28Z
updated: 2027-01-02T11:56:28Z
transitions: []
stream: S-1165
tags: [cli]
touches: [flai/internal/check/check_roles.go, flai/internal/check/roles_test.go, flai/cmd/check.go, docs/users/flai-reference.md, design/workflows/roles/merger.md, flai/internal/metrics/testdata/good/design/workflows/roles/merger.md]
after: [T-5037]
---
# T-5040 flai check advises on a merger role file that does not cover a story's rebase merge, and this repository's covers one

## Work

It waits for T-5037, whose function in `flai/internal/roles` says whether a role file covers a story's rebase merge.

- **The advice.** In `flai/internal/check/check_roles.go`, beside `missingBaselineRoles`, advise `roles.rebase-merge` on the `files` line of the project's merger role file when the file is there, parses, and does not cover one. Say that flai leaves a story's conflicts to the story's agent while it does not, and that `flai upgrade` brings the file that does. A missing file stays `roles.baseline`'s, and one that does not parse `roles.file`'s.
- **The command's help.** Add it to the warnings `--strict` passes over in `flai/cmd/check.go`, and regenerate `docs/users/flai-reference.md` with `make flai-reference`.
- **This repository's own file.** Add `.flai-cache/worktrees/` to `files` in `design/workflows/roles/merger.md`, which makes it the template's copy again. S-1027 left the folder out because a guard older than its own does not narrow it to one story's conflicting paths. Check that the flai this host runs carries S-1027's guard before you add it. Without the folder, T-5037 would keep the merger from this repository's stories.
- **The fixture.** Do the same to the merger role file under `flai/internal/metrics/testdata/good`, which several packages' tests check as a clean project.

## Done when

- [ ] Tests show the advice on a file with template 1.1.90's `files`, on its `files` line, and that `--strict` passes over it.
- [ ] Tests show no such advice on the baseline file, on a project with no merger role file, and on a file that does not parse, which keeps its own finding.
- [ ] `flai check` gives no `roles.rebase-merge` on this repository, whose merger role file equals the template's.
- [ ] The command's help and the generated reference name the code, and `flai test` passes on the changed paths.

## Notes
