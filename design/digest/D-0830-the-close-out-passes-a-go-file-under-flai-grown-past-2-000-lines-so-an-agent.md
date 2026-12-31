---
id: D-0830
title: The close-out passes a Go file under flai grown past 2,000 lines, so an agent that grows a large one counts its lines before review, since TestNoSourceFileIsOver2000Lines runs only when flai/internal/check changes
kind: cause
sources: [S-1089, I-0598, TH-1767, I-0298, S-1101, TH-1797, S-1106]
topics: [flai, go, code, testing, verify]
paths: [flai/internal/check/sourcesize_test.go, flai/internal/verify/story.go, flai/internal/verify/reuse.go, scripts/close-out.sh, flai/internal/serve/kluster.go, flai/internal/serve/kluster_tried.go, system-flow.yaml]
date: 2026-12-30
status: absorbed
absorbed_by: "design/system/flai-cli.md#internal-structure"
asked_again: []
cited: [S-1106]
---

# D-0830 The close-out passes a Go file under flai grown past 2,000 lines, so an agent that grows a large one counts its lines before review, since TestNoSourceFileIsOver2000Lines runs only when flai/internal/check changes

This entry's title no longer holds. Since S-1106 (2026-12-31) a close-out runs `TestNoSourceFileIsOver2000Lines` by name, in the `source-size` tier of `system-flow.yaml`, for any changed Go file under `flai/` that is neither a test nor under `testdata`. A file grown past 2,000 lines now stops the close-out, before `go-test`, and is named there. I-0598 is closed. The limit and the way to split a file over it still stand. What follows is how it was before.

No non-test Go file under `flai/` may be over 2,000 lines (`design/system/flai-cli.md` § Internal structure, [I-0298](../issues/I-0298-five-source-files-under-flai-are-over-2-000-lines.md)). `TestNoSourceFileIsOver2000Lines` holds the limit. It reads every Go file under `flai/`, but it sits in the package `flai/internal/check`, and the close-out's `go-test` tier runs only the packages the branch changed. So a close-out passes over a file that is too long unless the branch also changes that package.

S-1089 met this. Its branch took `flai/internal/verify/story.go` to 2,032 lines, and every close-out after that passed. The validating lane's `integration` suite failed on it after 7m30s and sent the story back (TH-1767), at the cost of a fix, a close-out, a review, and a second lane run, 25 minutes by [I-0598](../issues/I-0598-the-close-out-runs-testnosourcefileisover2000lines-only-when-the-branch-changes.md).

S-1101 met it again a day later. Its branch took `flai/internal/serve/kluster.go` to 2,007 lines, and three close-outs passed. The lane's `integration` suite failed on it after 4m32s and sent the story back (TH-1797). The agent moved what the kluster pass last tried to `flai/internal/serve/kluster_tried.go`, "by responsibility, as the size test asks, rather than trimming comments", which left 1,847 lines.

So an agent that adds to a Go file near the limit counts its lines before the close-out. When the file is over, it moves one responsibility unchanged to a new file of the same package, as S-1089 moved what a run reuses of the last report to `flai/internal/verify/reuse.go`. D-0796 is the same limit met in `flai/cmd/accept.go`.

S-1106 closed I-0598 with the `source-size` tier, which the operator confirmed on TH-1787 (D-0842).

Sources: S-1106 (`wip/archive/agents/S-1106.md`, Decisions), S-1089 (`wip/archive/agents/S-1089.md`, Decisions), S-1101 (`wip/archive/agents/S-1101.md`, Decisions), TH-1797, I-0598, TH-1767, I-0298.
