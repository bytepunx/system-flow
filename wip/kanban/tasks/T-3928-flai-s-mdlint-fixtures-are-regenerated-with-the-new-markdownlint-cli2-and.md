---
id: T-3928
type: task
nature: remediation
title: flai's mdlint fixtures are regenerated with the new markdownlint-cli2, and mdlint agrees with it
status: backlog
parent: S-0926
owner: alex
created: 2026-12-10T02:36:31Z
updated: 2026-12-10T02:36:31Z
transitions: []
stream: S-0926
tags: [markdownlint, flai, mdlint]
touches: [flai/internal/mdlint/testdata/cases/expected.txt, flai/internal/mdlint/rules.go, flai/internal/mdlint/mdlint_test.go]
after: [T-3925]
---
# T-3928 flai's mdlint fixtures are regenerated with the new markdownlint-cli2, and mdlint agrees with it

## Work

flai lints the markdown it writes in `wip/` with its own implementation of markdownlint's rules, `flai/internal/mdlint`. `TestFixturesMatchMarkdownlint` in `mdlint_test.go` compares it, rule by rule and line by line, with what the pinned markdownlint-cli2 reports on the fixtures in `testdata/cases/`, recorded in `expected.txt` ([ADR-0061](../../../design/adrs/0061-flai-lints-the-markdown-it-writes-in-wip-with-its-own-implementation-of-the.md)). A new pin means a regenerated reference, and possibly a changed rule.

1. Run `scripts/mdlint-fixtures.sh`. It runs `scripts/lint-md.sh --bin` and rewrites `expected.txt` from what the new pin reports.
2. Read the diff of `expected.txt`. For a finding added or removed under a rule that mdlint implements, change that rule in `rules.go` so mdlint reports what markdownlint does. The rule may also live in `inline.go` or `quote.go`. Add a test in `mdlint_test.go` that holds the case, as `TestSpaceInCodeSpanOfI0072` does. Leave out a rule mdlint does not implement: mdlint reports nothing rather than something markdownlint would not.
3. Run the mdlint package's tests with `flai test flai/internal/mdlint`.

When `expected.txt` comes out unchanged, record that in `## Notes` and change no other file.

This task waits for T-3925, since the fixtures are regenerated with the pin that task installs. It shares no path with T-3926, so the two run together.

## Done when

- [ ] `expected.txt` is what `scripts/mdlint-fixtures.sh` writes with the new pin.
- [ ] `TestFixturesMatchMarkdownlint` and the other tests of `flai/internal/mdlint` pass.
- [ ] Each rule change in mdlint has a test, and `## Notes` names the findings that moved, by rule and fixture.

## Notes
