---
id: T-4811
type: task
nature: improvement
title: A Go test judges every import under flai/ against flai/domains.yaml
status: backlog
parent: S-1118
owner: agent
created: 2026-12-31T12:59:11Z
updated: 2027-01-02T09:29:21Z
transitions: []
stream: S-1118
tags: [cli]
touches: [flai/internal/check/domains_test.go, flai/domains.yaml, design/system/code-domains.md]
---
# T-4811 A Go test judges every import under flai/ against flai/domains.yaml

## Work

Criteria 1, 2, and 3, and the part of criterion 5 on `code-domains.md`. It waits for nothing.

Add `TestDomainsImportOnlyWhatTheyMay` in `flai/internal/check/domains_test.go`, beside `sourcesize_test.go`. Parse `flai/domains.yaml` with the YAML library flai uses, and read each file's imports with `go/parser` in its imports-only mode, so the test compiles nothing and starts no process. Keep the judging in a function that takes a root, so that it can be tested on scratch trees.

Correct `flai/domains.yaml` where the test finds it wrong. Say in `code-domains.md` how to add a package, how to add an exception and what reason it needs, and that an exception goes once nothing uses it.

## Done when

- The test passes on this tree and runs under `-short`.
- Tests on scratch trees cover an allowed import, and each failure with its words: a forbidden import, a package in no domain, one in two, an entry for a package or domain that does not exist, and an unused exception. They also cover a `domains.yaml` that is missing or does not parse, a Go file that does not parse, and a forbidden import in a test file.

## Notes

Added by planner-S-1118 on 2026-12-31:

- **Read every file, whatever its build constraint.** 68 Go files under `flai/` have a `//go:build` line, and others are for one system by their name, such as `proc_windows.go`. `go list` on Linux leaves out the files of other systems, so `flai/domains.yaml` may lack an exception that only such a file needs. Add it there when the test finds it.
- **A package is a folder.** An external test package, such as `check_test`, belongs to the package of its folder. Pass over `testdata`, as `sourcesize_test.go` does. It holds no Go file today.
- **An unknown key fails too.** Decode `flai/domains.yaml` strictly, so that a misspelled key is an error and not a rule nobody reads. Cover it on a scratch tree.
- **The rule for test files is S-1117's.** T-4808 writes it in `code-domains.md`. It names two cases to try the test on: `flai/internal/serve/restart_test.go` and `flai/internal/harness/container_test.go`.

Added by planner-E-0048 on 2027-01-02, now that S-1117 has written the file and the rule:

- **Four more things to hold, each tried on a scratch tree.** `code-domains.md` states them under the rule for imports:
  - An exception with `tests: true` excuses `_test.go` files alone. The same import in another file of that package still fails.
  - A domain names under `may_import` only domains listed before it.
  - An exception for an import that `may_import` allows by now counts as unused.
  - An exception names one package importing one other, each listed in a domain.
- **Eight exceptions stand today,** seven of them for tests. The test passes with those and no more, unless a file of another system needs one.
