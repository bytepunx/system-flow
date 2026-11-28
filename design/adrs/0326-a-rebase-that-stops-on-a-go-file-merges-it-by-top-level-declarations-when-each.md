---
id: ADR-0326
title: "A rebase that stops on a Go file merges it by top-level declarations when each side only adds whole declarations, keeping ours then theirs, and the trial merge still reports the file"
status: accepted
date: 2026-11-28
supersedes: []
superseded_by: []
refines: [ADR-0175, ADR-0276]
---

# ADR-0326 A rebase that stops on a Go file merges it by top-level declarations when each side only adds whole declarations, keeping ours then theirs, and the trial merge still reports the file

## Context

[ADR-0175](0175-a-rebase-that-stops-on-a-markdown-file-inside-the-manifest-s-shared-paths.md) and [ADR-0276](0276-a-rebase-that-stops-on-a-markdown-file-under-the-manifest-s-design-or-docs.md) merge by sections a markdown file a rebase stops on, in every rebase flai runs. ADR-0175 says a path that is not markdown is never merged.

[I-0409](../issues/I-0409-a-rebase-stops-on-a-go-test-file-where-two-stories-each-appended-a-test-at-the.md) records the cost for Go. S-0809 and S-0812 each appended test functions after the same function in `flai/internal/verify/select_test.go`. The trial merge flagged it, and the two agents agreed in MS-0628 that the story rebased second would keep both. The acceptance's rebase and resolve job could not settle a Go file, so it sent S-0812 back. Its agent kept both sides by hand, adding the closing brace that git's hunk had split between them. That cost a round of close-out and review. D-0644 records the same conflict worked around earlier by moving a test into a file of its own.

Git's markers are the wrong input for such a stop: the hunk boundary falls inside a declaration, so neither side's text in the markers is a whole function. The three index stages are whole files, and each parses.

## Decision

A rebase that stops on a `.go` file merges it from the stop's three stages by top-level declarations, in `flai stream sync`, `flai task done`'s sync, `flai accept`, the rebase and resolve job, and the merge queue's batch alike.

1. Each of base, ours, and theirs is parsed with `go/parser`. A version that does not parse leaves the stop waiting.
2. Each file is cut into its head, the text before its first declaration that is not an import, and its top-level declarations, each from its doc comment to its end. The text between two declarations, and after the last, must be blank.
3. Each side must be base with whole declarations added: its head is base's, and base's declarations appear in it in order, each with its text unchanged. A side that changes the head, the package clause and the imports included, or that changes, moves, or removes a declaration of base's, leaves the stop waiting.
4. The merge keeps base's declarations and, at each place, the declarations ours added there, then those theirs added, as the section merge orders two added sections. A declaration both sides added with the same text at the same place is kept once.
5. When the two sides add declarations of the same name, such as two functions `TestX` or two methods `(T) M`, the stop waits. So does a merged file that does not parse or that `go/format` would change.
6. The gate is the matcher in `issues.FilesIn`, which takes every `.go` path no other merge step takes. It is one of the merges that can fail, beside the section merge, so the trial merge still reports a `.go` path two open stories both change, as ADR-0175 has it for the shared markdown files.

A Go file the merge does not settle leaves the stop as it is today: `flai stream sync` hands it to the agent, an acceptance or the rebase and resolve job sends the story back, and the merge queue's batch treats it as any path outside `claims.shared`.

## Consequences

- Two stories that each append tests, or any other whole declarations, to one Go file no longer stop at sync or acceptance, and are not sent back for it.
- Declarations both stories added at one place land in acceptance order, the base branch's first. The story's own tests and the close-out's tiers, gofmt and vet among them, are the check.
- A change to the imports on either side still stops the rebase, even when the other side only appended. Such a stop needs the agent, as before.
- The trial merge still tells two open stories of a conflict the rebase would settle, so they may exchange a message they did not need.

## Alternatives considered

- Merge git's conflict hunks by keeping both sides: the hunk split the closing brace between the sides in I-0409, so the union is not Go. Rejected.
- Merge the lines of the three stages with `merge3`, as the section merge does, and check the result parses: a line diff may place the two sides' insertions on either side of a closing brace, and the check would then refuse a merge the declarations settle. Rejected for the declaration cut, which no diff alignment moves.
- Settle `_test.go` files only: the rule is the same for any Go file, and a refusal leaves the stop as before. Rejected.
- Merge the imports too, as a union of the import specs: an import both sides add or one side removes needs a judgment the merge cannot make safely. Deferred.
- Make the trial merge run the Go merge, so that two open stories are not told of a conflict the rebase settles: it changes what holds a ready story and what the stories are messaged, as ADR-0276 found for the section merge. Deferred to a story of its own.
