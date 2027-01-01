---
id: ADR-0437
title: "After a clean rebase flai takes out the branch's copy of an import that main and the branch both added with the same text, in one commit that needs no new review"
status: accepted
date: 2027-01-01
supersedes: []
superseded_by: []
refines: [ADR-0257, ADR-0416]
topics: [flai, cli, stream-sync, git]
---

# ADR-0437 After a clean rebase flai takes out the branch's copy of an import that main and the branch both added with the same text, in one commit that needs no new review

## Context

Two stories that add the same import to one file, on different lines, do not conflict. git keeps both lines, so the second story's rebase ends clean and its file imports one name twice. [I-0599](../issues/I-0599-a-rebase-that-applies-cleanly-can-still-leave-two-stories-identical-imports.md) records it: S-1053 and S-1082 each added `import IdLink from './IdLink.svelte'` to `Review.svelte`. The sync reported a clean rebase, and only the close-out's svelte-check found the duplicate. The fix was to delete S-1053's line by hand, then run the close-out and the review again.

The edit is mechanical: main has the import, so the branch's copy adds nothing. [ADR-0257](0257-a-rebase-of-a-story-branch-puts-the-branch-s-own-changelog-lines-back-under-the.md) already has the rebase settle one such file, `CHANGELOG.md`, in a commit of its own.

[ADR-0416](0416-a-story-s-agent-has-its-verifier-review-the-diff-while-the-first-close-out-runs.md) §6 lists the differences at the head that need no new review. A commit that takes an import out is not among them.

## Decision

**After a clean rebase flai takes out the branch's copy of an import that main and the branch both added with the same text, in one commit that needs no new review.** This refines ADR-0257 §3 and ADR-0416 §6.

1. **Which import.** A file is read when its name ends in `.ts`, `.js`, or `.svelte` and both main and the branch changed it since their merge base before the rebase. In one script of it, an import statement is doubled when the merge base holds its text no times, main once, the branch's head before the rebase once, and the rebased file twice. A Svelte component's instance script and its `module` script are each judged by itself. A script is read when its tag starts a line.
2. **Which copy.** The branch's copy goes and main's stays. The branch's is the one whose removal keeps more of main's lines in main's order. When neither does, the second goes. A blank line that the copy alone kept apart from another blank line, or from an edge of the script, goes with it, since the merge queue's batch runs no lint fix.
3. **What is left alone.**
   - Two imports whose text differs, even from one module. Which names the file needs is the author's to say.
   - An import either side held more than once, or that the merge base had.
   - A copy that shares its line with other text, or stands under a comment the branch wrote for it. flai logs it, and still settles the file's other imports.
   - A file whose script flai cannot read to its end, or of which git cannot show a version. flai logs it.
4. **Where.** The step runs after every rebase that ends clean, after the changelog step of ADR-0257 and before the fold ([ADR-0126](0126-a-rebase-of-a-story-branch-merges-an-issue-file-both-sides-changed-by-its.md)). It runs in `storygit.Rebase`, which `flai stream sync`, the sync of `flai task done`, and `flai accept` share, in the sync that continues a stopped rebase, and in the merge queue's batch after each story's rebase onto it. In the batch, "main" is the batch's head, so a story ahead in the batch counts as main does.
5. **The commit.** The step commits the files it changed on the branch, or on the batch's copy, as `fix: [S-nnnn] take out the import main added too`. The sync's report names each file, and its `--json` lists them as `imports`. A file written and not committed stops the sync with an error that says what to commit.
6. **The review.** That commit counts as one that changes only what flai writes itself, as the branch's changelog lines do in ADR-0416 §6. It needs no new review.

## Consequences

- I-0599's case costs no failed close-out, no fix by hand, and no second review.
- The sync changes source files, which it did not do before. It deletes the whole lines of an import statement, with at most one blank line beside them, and nothing else, and the close-out's type check, lint, and tests still run over the result.
- When the two copies stood in an order that mattered, as with an import for its side effects, main's order holds.
- flai reads the whole of each script it checks, since a test file imports after `vi.mock`. It holds a small reader of JavaScript's strings, templates, comments, and regular expressions for that. Text the reader takes wrongly nearly always ends in an open bracket or string, which leaves the file as it was. An import is taken out only when four versions of the file read alike.
- Other doubled lines stay. Two stories that add the same function, export, or CSS rule are found by the close-out, as before.
- Go gets no step. Two stories that add one import to the same sorted group merge to one line or conflict. Added to different groups of one import block, it stays twice, and the compiler finds it. Which group is right is the author's choice.

## Alternatives considered

- **Report the doubled import and leave it.** The agent would learn of it at the sync and not at the close-out, but would still make an edit that has one answer, and have it reviewed.
- **Run svelte-check in the sync.** It finds more than imports, but takes far longer than a sync should, needs the packages installed, and fixes nothing.
- **Run ESLint's `--fix` or `organizeImports`.** Both rewrite imports neither side touched, depend on the sub-project's tools, and merge imports whose text differs.
- **Compare lines instead of reading the script.** An import over several lines, or the same words in a template or a comment, would be taken wrongly.
- **Have the move to review accept the commit only after a review.** The commit holds no choice a reviewer could judge: main has the same statement in the same script.
