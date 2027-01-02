---
id: T-4850
type: task
nature: improvement
title: The conventions, guides, and script comments that describe a close-out's Go tests say what it runs now
status: backlog
parent: S-1123
owner: alex
created: 2026-12-31T14:03:08Z
updated: 2027-01-02T10:00:35Z
transitions: []
stream: S-1123
tags: [cli]
touches: [design/conventions/code-quality.md, design/workflows/board.md, design/system/devex.md, design/system/flai-cli.md, design/tech/go.md, docs/contributors/index.md, docs/operators/index.md, docs/users/flai.md, scripts/README.md, scripts/close-out.sh, scripts/integration.sh, scripts/test.sh, scripts/flai-test.sh, design/system/code-domains.md]
after: [T-4826, T-4849]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 26
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 8
          output: 47
          cache_read: 328870
          cache_write: 60649
          cost: 0.5
---
# T-4850 The conventions, guides, and script comments that describe a close-out's Go tests say what it runs now

## Work

The part of criterion 7 that T-4827 does not name. It waits for T-4826, whose ADR gives the rule and the limit these documents state, and for T-4849, which settles where a reader finds what a run left out. It shares no file with T-4827, so the two can run together.

Many places say that a close-out runs the short Go tests of the changed packages alone, and that a test in an importing package or a real-git test first fails in the validating lane. Correct each one:

- `design/conventions/code-quality.md`, three items of the project additions, among them the advice on what to gate under `-short`
- `design/workflows/board.md`, the table of what each step runs, and the paragraph on the two kinds of broken test
- `design/system/devex.md`, the rows on the tiers and on the close-out
- `design/system/flai-cli.md`, the row of `flai test`, and why `source-size` is a tier of its own
- `design/tech/go.md`, the row of `go test`
- `docs/contributors/index.md` and `docs/operators/index.md`
- `docs/users/flai.md`, where it says what this repository runs
- `scripts/README.md`, and the comments of `scripts/close-out.sh`, `scripts/integration.sh`, `scripts/test.sh`, and `scripts/flai-test.sh`
- `design/system/code-domains.md`, where the rule for imports says that a close-out tests the changed packages alone, and the last of the seams, which says that this selection is still to be built

Say in each what the reader does with it: where to read what a run left out, and when to run `flai test --suite integration-changed <paths>` by hand. Give the rule in full once, in `design/system/workflow.md`, which T-4827 writes, and link to it from the others.

## Done when

- A search of `design/`, `docs/`, and `scripts/` for the changed packages alone, the short Go tests, and ADR-0411 finds no line that describes the old rule as today's. ADRs, issues, the digest, and analysis reports keep theirs.
- Only comments change in the scripts, and `scripts/shellcheck.sh` passes on them.
- `flai check --strict` and the markdown lint pass.

## Notes

Written by planner-S-1123 on 2026-12-31. It added `code-domains.md` on 2027-01-02.

- **`design/conventions/` below the marker only.** The items of `code-quality.md` named here are in its project additions.
- **The front matter of `board.md` stays as it is.** `go-test` stays in the suite `behavior`, which both moves before the lane name already.
- **It shares two documents with T-4849,** `docs/users/flai.md` and `design/system/flai-cli.md`, which is the other reason to wait for it.
- **Left as it is:** `design/system/workflow-agents.md` cites ADR-0411 only to say that no close-out runs an integration tier, which stays true.
