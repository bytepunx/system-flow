---
id: T-4812
type: task
nature: improvement
title: A static tier runs the domain check for any changed Go file, and the documents that list the tiers name it
status: backlog
parent: S-1118
owner: agent
created: 2026-12-31T12:59:58Z
updated: 2026-12-31T13:18:37Z
transitions: []
stream: S-1118
tags: [cli]
touches: [system-flow.yaml, flai/internal/verify/select_test.go, flai/internal/verify/newcommits_test.go, flai/cmd/suites_e2e_test.go, design/system/project-manifest.md, design/system/workflow.md, design/system/devex.md, design/conventions/tooling.md, design/workflows/board.md, docs/operators/index.md]
after: [T-4811]
---
# T-4812 A static tier runs the domain check for any changed Go file, and the documents that list the tiers name it

## Work

Criterion 4, and the part of criterion 5 on the documents. It waits for T-4811, whose test the tier runs by name.

Add the tier `domains` to `system-flow.yaml` beside `source-size`, in the suite `static`, with the same bounds. Its paths are the Go files under `flai/`, test files among them, leaving out `testdata`, and `flai/domains.yaml`. Add it to `integration`'s `covers`. Edit the `tests` block by hand and leave the other lines as they are (D-0449).

Name the tier where `source-size` is named: `design/system/project-manifest.md`, the section on a close-out's Go tests in `design/system/workflow.md`, and the project additions of `design/conventions/tooling.md`.

## Done when

- `flai test` on one Go file of any package runs the tier, and so does a change to `flai/domains.yaml` alone. A change to a markdown file does not.
- A forbidden import added by hand in a scratch copy fails the tier with the test's words, and the narrative holds the output.
- The tier's time with a warm build cache is in the narrative.
- `flai check --strict` and the markdown lint pass.

## Notes

Added by planner-S-1118 on 2026-12-31. S-1106 added `source-size` and is the model: commits a47d5b6ec, cee9350b0, and 07ea8856d.

- **Three test files change with the manifest.** Commit them with the tier.
  - `flai/cmd/suites_e2e_test.go` and `flai/internal/verify/newcommits_test.go` list the exact tiers a change to a Go file runs, so they fail once the tier exists. The close-out does not run `./cmd` or `./internal/verify` unless the branch changes them, so the validating lane would find it after the review.
  - `flai/internal/verify/select_test.go` holds what each small tier selects. Add the same for `domains`: a source file, a test file, and `flai/domains.yaml` select it, and a document does not. Check too that its `-run` pattern names exactly one test, since `go test` passes when the pattern matches none.
- **More documents name `source-size` than the Work lists.** Name `domains` in these too: `design/system/devex.md`, the table in `design/system/workflow.md` on what this repository runs before the lane, `design/workflows/board.md`, and `docs/operators/index.md`. Some of them count the tiers, as in "Two tiers" and "All three run", so correct the counts.
- **`design/system/flai-cli.md` stays as it is.** It names `source-size` where it states the 2,000-line limit, and `code-domains.md` is where the domains are described.
- **Time both cases.** `source-size` took 2 to 4 s with `./internal/check` compiled, and 64 s when it had to be compiled first.
- **A deleted file selects no tier.** flai leaves deleted files out of a branch's changed paths (`ChangedPaths` in `flai/internal/verify/paths.go`). So a branch that only deletes Go files can leave an unused exception that the lane finds. Say so in `design/system/workflow.md`, beside the tier.
