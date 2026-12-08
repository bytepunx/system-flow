---
id: D-0718
title: "S-0888: which fix for I-0444, flai's folders out of main's new paths and a tier-by-tier reuse, or part 1 alone: Recommended: option A, both parts, built as ADR-0342 reads now (T-3778, T-3779)"
kind: answer
sources: [TH-1384, I-0444, S-0888]
topics: [verify, testing, conventions, template, flai, cli, go, code, all]
paths: [design/adrs, design/adrs/README.md, flai/internal/verify/story.go, flai/internal/verify/story_test.go, flai/internal/verify/behindmain.go, flai/internal/verify/behindmain_test.go, flai/internal/storygit/committed.go, flai/cmd/verify.go, flai/cmd/verify_test.go, design/system/flai-cli.md, docs/users/flai.md, docs/users/flai-reference.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, template/CHANGELOG.md, design/issues/I-0444-a-close-out-runs-its-slow-tiers-again-whole-each-time-main-moves-under-it-and-a.md, design/issues/summary.md]
date: 2026-12-08
status: absorbed
absorbed_by: "design/adrs/0342-the-close-out-s-sync-step-its-last-check-its-reuse-across-a-clean-rebase-and.md#decision"
asked_again: []
cited: []
---

# D-0718 S-0888: which fix for I-0444, flai's folders out of main's new paths and a tier-by-tier reuse, or part 1 alone: Recommended: option A, both parts, built as ADR-0342 reads now (T-3778, T-3779)

The operator confirmed option A on TH-1384 at 2026-12-08T09:07:45Z, the orchestrator's recommendation of S-0888's proposal for I-0444. A close-out no longer runs its slow tiers again for commits on main that cannot reach them. It has two parts, recorded in ADR-0342, accepted on `story/S-0888`:

- **Part 1.** The sync step and last check (ADR-0135), main's new paths for the reuse (ADR-0156 §2), and the acceptance's `verify_behind_main` (ADR-0291) leave out every folder flai writes, `storygit.FlaiFolders` (ADR-0284): `wip`, `design/digest`, `design/analysis`, and `design/issues`, not `wip` alone. A path the branch changes itself stays in.
- **Part 2.** A round across a clean rebase reuses every tier main's new paths do not select, wherever it stands in the order. Before, every tier after the first one sent back ran again. So a `.md` on main reran `flaiover`, `integration`, and `smoke`, about 17 minutes, though `markdown` alone selected it.

The reason: ADR-0156 §3, that each tier main's change can reach runs again at the head that goes to review, still holds under A. Option B, part 1 alone, kept the 17-minute reruns. Option C, ADR-0303's overlap rule for every close-out, would let a story reach review with main's change to a package it imports untested at its head, which ADR-0338 keeps to the resolve job.

Sources: TH-1384, I-0444, S-0888.
