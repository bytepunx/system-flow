---
id: T-4783
type: task
nature: improvement
title: An ADR and a sync step take a story's doubled import out after a clean rebase, with a test that reproduces I-0599
status: done
parent: S-1111
owner: alex
created: 2026-12-30T15:40:39Z
updated: 2027-01-01T20:04:54Z
transitions:
  - to: ready
    at: 2027-01-01T19:31:46Z
    by: agent-S-1111
  - to: in-progress
    at: 2027-01-01T19:31:47Z
    by: agent-S-1111
  - to: done
    at: 2027-01-01T19:48:29Z
    by: agent-S-1111
stream: S-1111
tags: [cli, git]
touches: [design/adrs/README.md, flai/internal/storygit/imports.go, flai/internal/storygit/imports_test.go, flai/internal/storygit/sync.go, design/adrs/0437-after-a-clean-rebase-flai-takes-out-the-branch-s-copy-of-an-import-that-main.md, flai/internal/storygit/importlex.go, design/system/flai-cli.md, design/system/workflow.md, docs/users/flai-reference.md, docs/users/flai.md, flai/cmd/stream.go, flai/internal/mergequeue/batch.go, flai/internal/mergequeue/batch_test.go]
usage:
  source: log
  seconds: 1002
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 4359
      output: 23642
      cache_read: 2337859
      cache_write: 148654
      cost: 2.1471
    - model: claude-sonnet-5-6
      input: 26
      output: 18002
      cache_read: 702107
      cache_write: 148131
      cost: 0.6206
  strategic:
    - kind: orchestrator
      seconds: 12
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 4
          output: 23
          cache_read: 141146
          cache_write: 27370
          cost: 0.2158
---
# T-4783 An ADR and a sync step take a story's doubled import out after a clean rebase, with a test that reproduces I-0599

## Work

Waits for no task. The solution is settled: `flai serve` confirmed the orchestrator's recommendation on TH-1792 on 2027-01-01, after 48 hours with no answer from the operator.

S-1053 and S-1082 each added `import IdLink from './IdLink.svelte';` to `Review.svelte`, at different places in one `<script>`. Git replayed both and reported no conflict, so the file held the import twice.

1. Write the ADR with `flai adr new`, beside ADR-0257, which put a step of the same kind after every clean rebase. It decides:
   - **What is doubled:** an import statement, on one line or several, that main and the branch each added since the branch left main, with the same text, and that the rebased file holds twice in one script.
   - **What is done:** the branch's copy is removed, main's stays, and the removal is committed on the branch.
   - **Which files:** `.ts`, `.js`, and `.svelte` files that both sides changed. In a `.svelte` file each `<script>` block is judged by itself.
   - **What is left alone:** two imports from one module whose text differs, an import either side already held twice, and text inside a comment or a template literal.
   - **Review:** a commit that only makes this removal needs no new review. This adds to the list in ADR-0416 §6, so the ADR names ADR-0416 in `refines`. T-4786 writes it in the convention.
   - **Go:** say why it needs no step, once you have checked that git stops, or keeps one copy, when two branches add one import to a `gofmt`-sorted block.
2. Write the failing test first: a real-git test through `Sync` with the two stories' edits to one `.svelte` file.
3. Write the step in a new file, `flai/internal/storygit/imports.go`, since `sync.go` is near the 2,000-line limit. Shape it like `SettleChangelogs`: an exported function that takes the base, the old base, and the old head, and returns the paths it wrote.
4. Call it in `afterClean`, before the lint fix, and add its paths to `SyncResult` as `imports`.

Keep the tests of the text alone free of git, so that they run under `-short` in the close-out. The real-git tests skip there: run them with `flai test --suite integration-changed`.

## Done when

- [ ] The ADR is accepted and in the index, and says the removal needs no new review
- [ ] A real-git test reproduces I-0599: after `Sync` the file holds the import once, at main's place, the removal is one commit on the branch, and the result names the file. It fails without the step
- [ ] A test shows the same after a rebase that stopped and was continued
- [ ] A test shows a second sync over a newer main leaves one import and adds no commit when nothing is doubled
- [ ] Tests show the step changes nothing for: two imports of one module with different text, the same import in a component's two `<script>` blocks, an import already held twice before the rebase, the text inside a comment or a template literal, and a file only one side changed
- [ ] Tests cover the failures: a version git cannot show or a script the step cannot read leaves the file as the rebase made it, logged, and the sync stands. Files written but not committed are an error that says what to commit
- [ ] The tests of `./internal/storygit` pass, the real-git ones included

## Notes
