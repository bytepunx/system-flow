---
id: T-4066
type: task
nature: remediation
title: Judge MD051 link fragments in flai's markdown lint as markdownlint-cli2 does
status: done
parent: S-0960
owner: alex
created: 2026-12-14T20:17:37Z
updated: 2026-12-14T20:56:18Z
transitions:
  - to: ready
    at: 2026-12-14T20:38:55Z
    by: agent-S-0960
  - to: in-progress
    at: 2026-12-14T20:38:55Z
    by: agent-S-0960
  - to: done
    at: 2026-12-14T20:56:18Z
    by: agent-S-0960
stream: S-0960
tags: [flai, mdlint]
touches: [flai/internal/mdlint/mdlint.go, flai/internal/mdlint/fragments.go, flai/internal/mdlint/mdlint_test.go, flai/internal/mdlint/testdata/cases/link-fragments.md, flai/internal/mdlint/testdata/cases/expected.txt, flai/internal/mdlint/inline.go]
usage:
  source: log
  seconds: 1043
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 54
      output: 20748
      cache_read: 3103520
      cache_write: 153001
      cost: 1.9004
---
# T-4066 Judge MD051 link fragments in flai's markdown lint as markdownlint-cli2 does

## Work

Add MD051, `link-fragments`, "Link fragments should be valid", to the rules `flai/internal/mdlint/mdlint.go` registers, in markdownlint's order, with its check in a new `flai/internal/mdlint/fragments.go`. A link or image whose destination is a fragment alone, `[Keys](#keys)` or a reference definition `[k]: #keys`, must name an anchor of the same file. The anchors are each heading's slug as markdownlint computes it (lower case, punctuation but `-` and `_` dropped, spaces to `-`, a repeated slug suffixed `-1`, `-2`, ...), the `id` and `name` of an HTML element, `#top`, and GitHub line fragments such as `#L20` or `#L20C1-L21C2`. Honour the options `ignore_case` and `ignored_pattern`, as `Config` reads other rules' options. A destination with a path before the `#` is not judged, as markdownlint does not. Report on the link's line, with the fragment as the context.

Write the fixture `flai/internal/mdlint/testdata/cases/link-fragments.md` with links that pass and links that fail, the instance of I-0473 among them: `[Keys](#keys)` in a file with no Keys heading. Regenerate `expected.txt` with `scripts/mdlint-fixtures.sh`, which runs the pinned markdownlint-cli2, so the fixture test compares flai's findings with markdownlint's. Where mdlint cannot place a case, report nothing: the project's own lint stays the authority (ADR-0061).

The first layer: the rule is what the other tasks build on.

## Done when

- `go test ./internal/mdlint/` passes with the new fixture, its MD051 findings matching `expected.txt` line for line.
- `mdlint.Guard` refuses an after text that adds `[Keys](#keys)` to a file with no Keys heading, and passes one that adds the heading too.
- `TestRepositoryLintsClean` passes over the monorepo (`go test -run TestRepositoryLintsClean ./internal/mdlint/` without `-short`), so the rule brings no false positive in the design, docs, or wip files markdownlint-cli2 passes.

## Notes

The slug rules above are the planner's reading of markdownlint's MD051; the fixture against markdownlint-cli2 is the authority where they differ.
