---
id: T-4067
type: task
nature: remediation
title: Judge MD028 blank lines inside a blockquote in flai's markdown lint
status: done
parent: S-0960
owner: alex
created: 2026-12-14T20:17:45Z
updated: 2026-12-14T21:18:23Z
transitions:
  - to: ready
    at: 2026-12-14T20:56:26Z
    by: agent-S-0960
  - to: in-progress
    at: 2026-12-14T20:56:28Z
    by: agent-S-0960
  - to: done
    at: 2026-12-14T21:18:23Z
    by: agent-S-0960
stream: S-0960
tags: [flai, mdlint]
touches: [flai/internal/mdlint/mdlint.go, flai/internal/mdlint/rules.go, flai/internal/mdlint/mdlint_test.go, flai/internal/mdlint/testdata/cases/blockquote.md, flai/internal/mdlint/testdata/cases/expected.txt, flai/internal/mdlint/doc.go]
after: [T-4066]
usage:
  source: log
  seconds: 1315
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 30
      output: 11432
      cache_read: 1710000
      cache_write: 84302
      cost: 1.0471
---
# T-4067 Judge MD028 blank lines inside a blockquote in flai's markdown lint

## Work

Add MD028, `no-blanks-blockquote`, "Blank line inside blockquote", to the rules `flai/internal/mdlint/mdlint.go` registers, in markdownlint's order, with its check in `flai/internal/mdlint/rules.go`. It reports each blank line that separates two blockquotes, as markdownlint does, on the blank line. A line of `>` alone between two quoted paragraphs is no finding. TH-1422 says five committed digest entries failed MD028, and `digest.New` and `digest.Edit` lint through the same guard (ADR-0318), so this rule is what keeps the curator from writing one again.

Add the passing and failing cases to `flai/internal/mdlint/testdata/cases/blockquote.md`, one of them in the shape of a curator's digest entry with two quoted paragraphs, and regenerate `expected.txt` with `scripts/mdlint-fixtures.sh`.

Waits for T-4066: both register a rule in `mdlint.go` and `rules.go` and regenerate `expected.txt`, so they would conflict in one layer.

## Done when

- `go test ./internal/mdlint/` passes, the blockquote fixture's MD028 findings matching `expected.txt` line for line.
- `mdlint.Guard` refuses an after text that adds a blank line between two blockquotes.
- `TestRepositoryLintsClean` passes over the monorepo without `-short`.

## Notes

None.
