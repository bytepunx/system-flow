---
id: ADR-0337
title: "A one-line YAML or JSON flow list of main's that a rebased branch removes is not undone when a line the branch adds has the same text before its [ and every element of main's"
status: accepted
date: 2026-12-02
supersedes: []
superseded_by: [ADR-0339]
refines: [ADR-0297, ADR-0309]
---

# ADR-0337 A one-line YAML or JSON flow list of main's that a rebased branch removes is not undone when a line the branch adds has the same text before its [ and every element of main's

## Context

[ADR-0155](0155-a-rebased-story-branch-that-undoes-main-s-change-to-a-path-is-recorded-at-sync.md) has `flai stream sync` record each path where the rebased branch removes lines main added since the branch's old base. [ADR-0309](0309-a-line-main-added-is-undone-only-when-the-rebased-branch-removes-it-at-the-line.md) counts a line of main's as undone only when the branch removes it at the position main added it. [ADR-0297](0297-a-markdown-line-of-main-s-that-a-rebased-branch-removes-is-not-undone-when-a.md) keeps a markdown line of main's when a line the branch adds holds every word of it, and leaves every other path to the position compare, because in code a line commented out keeps every word and still undoes main's change.

[I-0437](../issues/I-0437-flai-stream-sync-reports-a-rebased-branch-undoes-main-s-line-when-both-extend.md) records the cost in the authstar project. Its manifest, `system-flow.yaml`, writes a test tier's paths, `tests[0].paths`, as a YAML flow list on one line. S-0064 was accepted into main and added three entries to that list. S-0065 had left main before that, and its own commit appends two scripts to the same line. After the sync, the branch's line held every entry of main's, in the same order, plus its own two. The branch does replace the line main added, at the position main added it, and `system-flow.yaml` is not markdown, so the sync recorded the path and `flai accept S-0065 --dry-run` blocked on it. `flai stream restore` would commit main's whole file and drop the story's two entries. `--keep-removal` needs the operator to give a reason for a removal that removes nothing. A rebase cannot clear it, since the branch is already on main.

## Decision

In a YAML or JSON file, a line of main's that the rebased branch removes where main added it, and that is a flow sequence on one line, is kept, not undone, when a line the branch adds is a flow sequence on one line with the same text before its `[` and every element of main's.

- **Files.** A path is YAML or JSON when its extension is `.yaml`, `.yml`, or `.json`, in any case.
- **A flow list on one line.** The line is the text before its first `[`, then the elements, then the `]` that closes it, and at most a comma after it, with white space around the comma allowed. Anything else after the `]`, such as a YAML comment, makes the line no flow list.
- **Elements.** The text between the brackets is split on commas at the top level only, outside quotes and nested brackets or braces. Each element is trimmed of white space and of one pair of matching quotes, single or double, so `a.sh` and `"a.sh"` are one element. An empty element, as after a trailing comma, is none. A line whose quotes, brackets, or braces do not balance is no flow list. A nested sequence or mapping is compared as its text.
- **Same prefix.** The text before the `[` must be exactly the same, indent included. A line commented out, or a list under another key or at another indent, keeps nothing.
- **Every element.** The branch's list holds main's elements as a multiset: each element at least as often as main's list has it, in any order. A list appended to, extended in the middle, or reordered keeps main's line. An element dropped or changed does not. Main's empty list is kept by any flow list with the same prefix.
- **Once.** Each line the branch adds keeps at most one of main's lines, by this rule, ADR-0297's word rule, or [ADR-0336](0336-an-issue-merge-takes-the-earlier-first-reported-when-both-sides-moved-it-and.md)'s tally rule.
- **Not a revert.** A line the branch adds that is one of the lines main removed since the branch's old base keeps none, so ADR-0155's revert replayed over main's change is still caught.
- **Everything else.** Every other line of a file that is not markdown is judged by the position compare, as before.
- **The record.** `RecordedUndone` applies the same rule. A path recorded before the rule, such as S-0065's, drops out of the record at its next read once the branch's list holds main's elements.

It applies wherever `FindUndone` and `RecordedUndone` are read: `flai stream sync`, `flai task done`'s sync, `flai accept`'s rebase and its preview, and the merge queue's eligibility. ADR-0155's record, blocker, restore, keep, and send back are unchanged.

## Consequences

- Two stories that each add entries to one test tier's paths in `system-flow.yaml` no longer stop the second's acceptance, and the merge queue batches it.
- A branch that reorders main's list, or extends it anywhere, is not reported. A branch that drops or renames an element main added is still reported.
- A sequence written as a block, one `- item` per line, is not covered. Each of its lines is judged by the position compare, which already keeps an entry the branch adds on a line of its own.
- A flow list with a YAML comment after its `]` is no flow list to the rule, and is reported as before.
- A nested element is compared as its text, so a branch that extends a list inside an element changes that element and is reported.
- A branch that moves main's elements into a list under another key, or reindents the line, is reported, though the parsed value may hold them.

## Alternatives considered

- **Judge the manifest by its parsed value** (the issue's first recommendation). It needs a YAML parse of both sides of each path, a `git show` per side, and covers only `system-flow.yaml`. The `-U0` hunks the check reads are lines, so mapping a removed line to a node of the parsed value is lost. Lost on cost and scope.
- **Extend ADR-0297's word rule to YAML and JSON.** A line commented out with `#` keeps every word of main's line and undoes it, which is why ADR-0297 left files that are not markdown out. Words also split a quoted element at its spaces and count `a.sh` and `"a.sh"` apart. Elements with the same prefix keep a commented line out, keep a quoted comma whole, and treat quoting as no change. Lost on correctness.
- **Leave it to `--keep-removal` or `flai stream restore`.** Restore commits main's whole file and drops the story's own entries. The keep needs the operator, at every acceptance of a story that extends a list main extended, for a removal that removes nothing. Lost.
