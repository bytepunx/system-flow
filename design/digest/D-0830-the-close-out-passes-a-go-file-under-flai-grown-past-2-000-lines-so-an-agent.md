---
id: D-0830
title: The close-out passes a Go file under flai grown past 2,000 lines, so an agent that grows a large one counts its lines before review, since TestNoSourceFileIsOver2000Lines runs only when flai/internal/check changes
kind: cause
sources: [S-1089, I-0598, TH-1767, I-0298]
topics: [flai, go, code, testing, verify]
paths: [flai/internal/check/sourcesize_test.go, flai/internal/verify/story.go, flai/internal/verify/reuse.go, scripts/close-out.sh]
date: 2026-12-30
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0830 The close-out passes a Go file under flai grown past 2,000 lines, so an agent that grows a large one counts its lines before review, since TestNoSourceFileIsOver2000Lines runs only when flai/internal/check changes

No non-test Go file under `flai/` may be over 2,000 lines (`design/system/flai-cli.md` § Internal structure, [I-0298](../issues/I-0298-five-source-files-under-flai-are-over-2-000-lines.md)). `TestNoSourceFileIsOver2000Lines` holds the limit. It reads every Go file under `flai/`, but it sits in the package `flai/internal/check`, and the close-out's `go-test` tier runs only the packages the branch changed. So a close-out passes over a file that is too long unless the branch also changes that package.

S-1089 met this. Its branch took `flai/internal/verify/story.go` to 2,032 lines, and every close-out after that passed. The validating lane's `integration` suite failed on it after 7m30s and sent the story back (TH-1767), at the cost of a fix, a close-out, a review, and a second lane run, 25 minutes by [I-0598](../issues/I-0598-the-close-out-runs-testnosourcefileisover2000lines-only-when-the-branch-changes.md).

So an agent that adds to a Go file near the limit counts its lines before the close-out. When the file is over, it moves one responsibility unchanged to a new file of the same package, as S-1089 moved what a run reuses of the last report to `flai/internal/verify/reuse.go`. D-0796 is the same limit met in `flai/cmd/accept.go`.

I-0598 is open, and proposes to run the guard for any change to a Go file under `flai/`. This entry no longer holds once that is done.

Sources: S-1089 (`wip/archive/agents/S-1089.md`, Decisions), I-0598, TH-1767, I-0298.
