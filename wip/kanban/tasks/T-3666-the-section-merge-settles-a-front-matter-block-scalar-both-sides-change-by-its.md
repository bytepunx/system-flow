---
id: T-3666
type: task
nature: remediation
title: The section merge settles a front matter block scalar both sides change, by its lines, sentences, and words
status: done
parent: S-0859
owner: alex
created: 2026-11-29T07:41:50Z
updated: 2026-11-29T08:23:45Z
transitions:
  - to: ready
    at: 2026-11-29T08:09:49Z
    by: agent-S-0859
  - to: in-progress
    at: 2026-11-29T08:09:50Z
    by: agent-S-0859
  - to: done
    at: 2026-11-29T08:23:45Z
    by: agent-S-0859
stream: S-0859
tags: [flai, sync, merge]
touches: [flai/internal/storygit/mdmerge.go, flai/internal/storygit/mdmerge_test.go]
after: [T-3665]
usage:
  source: log
  seconds: 835
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 46
      output: 288
      cache_read: 1811164
      cache_write: 179634
      cost: 0.7733
---
# T-3666 The section merge settles a front matter block scalar both sides change, by its lines, sentences, and words

## Work

Build the front matter part of T-3665's ADR in `flai/internal/storygit/mdmerge.go`.

- Today `frontEntries` keeps a multi-line key as one unit, and `mergeFrontKey` fails a key both sides change differently, `updated` aside. A role file's `start: |` holds its whole start prompt, so two stories that each add a sentence to one of its paragraphs stop the rebase.
- When both sides change one key whose value is a YAML block scalar (`|` or `>`, with or without a chomping sign), and the key line itself is unchanged, merge the indented lines of its value as body text, with the same `mergeLines` the body's sections use: lines, then sentences, then words. Keep the key line and the indentation as they are.
- A block scalar whose key line both sides change, or any other multi-line key, such as a list or a map, still fails as before, unless T-3665's ADR says otherwise.
- Add cases to `flai/internal/storygit/mdmerge_test.go`, in `TestMergeMarkdownSettles`: one built from the orchestrator role file's `start:` block as S-0852 met it (main adds the resolve sentence and drops the publish formula's; the branch adds its keep_removals sentences in the same paragraphs), and a smaller one with two sentences added at the end of one indented line. In `TestMergeMarkdownLeavesWhatItCannotSettle`, add one where both sides change the same sentence of a block scalar.

It waits for T-3665, whose ADR decides the rule and whose notes give the reproduced texts.

## Done when

- The new cases pass, and the role file's case fails on the code before this change.
- `flai test flai/internal/storygit/mdmerge.go flai/internal/storygit/mdmerge_test.go` passes.

## Notes
