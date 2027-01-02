---
id: T-4827
type: task
nature: improvement
title: The go-test tier runs the script, and the documents say what a close-out's Go tests are now
status: backlog
parent: S-1123
owner: agent
created: 2026-12-31T13:02:59Z
updated: 2027-01-02T10:03:19Z
transitions: []
stream: S-1123
tags: [cli]
touches: [system-flow.yaml, scripts/go-test-importers.sh, flai/internal/verify/select_test.go, flai/cmd/suites_e2e_test.go, design/system/project-manifest.md, design/system/workflow.md, design/conventions/tooling.md, flai/internal/verify/story_test.go]
after: [T-4826, T-4849]
---
# T-4827 The go-test tier runs the script, and the documents say what a close-out's Go tests are now

## Work

Criterion 7, and criterion 1 in the manifest. Its place in the plan: last, once the operator has settled the limit and the order.

Set the limit and the order in the script. Point the `go-test` tier's command at it in `system-flow.yaml`, by hand and leaving the other lines as they are (D-0449). Then correct what describes the tier: the section on a close-out's Go tests in `workflow.md`, `project-manifest.md`, and the project additions of `tooling.md`.

Run `flai test` on one path of a package little else imports, one that most packages import, and one of `cmd`, and keep each time and selection in the narrative.

## Done when

- `flai test` and `flai verify` run the tier through the script, and `flai test --all` still leaves `go-test` to `integration`, which covers it.
- A tier run whose script is missing or refuses fails the tier and does not pass it.
- `flai check --strict` and the markdown lint pass.

## Notes

Added by planner-S-1123 on 2026-12-31.

- **It also waits for T-4849,** which makes flai show what the script notes. Check it here on this repository: `flai test` and `flai verify` name what `go-test` left out when it passes.
- **Two test files change with the manifest.** Commit them with it. Both read the tier's command as it stands in `system-flow.yaml`.
  - `flai/internal/verify/select_test.go`: `TestRepositoryManifestRunsChangedGoPackagesShortAndIntegrationWhole` holds the exact command. `TestTheHostsGoTestsRunWithNoGitIdentity` wants it to begin with `no-git-identity.sh`; add `go-test-importers.sh` to the scripts it reads for that. `TestRepositoryRunsIntegrationAndSmokeWholeInTheLaneAlone` looks for `-short` in it.
  - `flai/cmd/suites_e2e_test.go`: `TestRepositoryTestsTheCloseOutLeavesOutFailTheLanesSuite` tells from the command that a real-git test and an importer's test do not run in a close-out. With a script as the command it can tell neither, and its real-git case fails.
- **The tier's `paths`.** Add the script and `scripts/test-times.tsv` to them. Otherwise a new limit or new times between two close-outs leave `go-test` reused, since flai judges that by the paths (ADR-0415). A story that changes only these runs no Go test, because `{packages}` then comes to nothing.
- **By hand is no longer needed.** `flai manifest set tests=` leaves unchanged lines alone since S-0931, as D-0449 now says. Either way does.
- **The other documents are T-4850's:** the conventions, guides, and script comments that also describe the close-out's Go tests.

Added by planner-S-1123 on 2027-01-02:

- **A comment goes stale.** The one above `TestVerifyFailsAGoTestTierAtTheCallerTheBranchBreaks` in `flai/internal/verify/story_test.go` says that this repository's `go-test` runs the changed packages alone.
- **`workflow.md` names three exceptions** to what a close-out tests: `settings-index`, `source-size`, and `operator-text`. Each stands for a test that reads files no import leads to, so keep them, and say so there.
