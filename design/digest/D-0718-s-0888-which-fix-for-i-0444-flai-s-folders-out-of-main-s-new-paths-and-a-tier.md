---
id: D-0718
title: "S-0888: which fix for I-0444, flai's folders out of main's new paths and a tier-by-tier reuse, or part 1 alone: Recommended: option A, both parts, built as ADR-0342 reads now (T-3778, T-3779)"
kind: answer
sources: [TH-1384]
topics: [verify, testing, conventions, template, flai, cli, go, code, all]
paths: [design/adrs, design/adrs/README.md, flai/internal/verify/story.go, flai/internal/verify/story_test.go, flai/internal/verify/behindmain.go, flai/internal/verify/behindmain_test.go, flai/internal/storygit/committed.go, flai/cmd/verify.go, flai/cmd/verify_test.go, design/system/flai-cli.md, docs/users/flai.md, docs/users/flai-reference.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, template/CHANGELOG.md, design/issues/I-0444-a-close-out-runs-its-slow-tiers-again-whole-each-time-main-moves-under-it-and-a.md, design/issues/summary.md]
date: 2026-12-08
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0718 S-0888: which fix for I-0444, flai's folders out of main's new paths and a tier-by-tier reuse, or part 1 alone: Recommended: option A, both parts, built as ADR-0342 reads now (T-3778, T-3779)

The operator, alex, answered TH-1384 at 2026-12-08T09:07:45Z.

What was asked:

```text
Recommendation: build both parts, as ADR-0342 (proposed, on story/S-0888) writes them.
```

The answer:

```text
**Recommended:** option A, both parts, built as ADR-0342 reads now (T-3778, T-3779).

**Why A:**

- ADR-0156 §3 is the guarantee that matters: the tiers main's change can reach run again on the head that goes to review. Option A keeps it. Part 2 drops only the rerun of tiers main's new paths do not select, which §2's "every tier after it runs again too" adds without a reason of its own.
- Part 1 extends a rule ADR-0156 §2 and ADR-0135 already apply to `wip/` to the other folders flai writes (ADR-0284). No tier's result reads a digest entry, an analysis report, or an issue record the branch does not change.
- Option B leaves the larger cost in place: any `.md` on main reruns `flaiover`, `integration`, and `smoke`, about 17 minutes, with none of their paths matched.
- Option C weakens §3: a story could reach review with main's change to a package it imports untested at its head. ADR-0338 kept that rule to the resolve job on purpose.

**Why this is yours:** it changes ADR-0156's §2 rule, a decision not yet recorded, so I recommend rather than answer.

Source: design/adrs/0156-a-close-out-that-main-outran-syncs-and-verifies-again-at-most-three-rounds-and.md § Decision

Source: design/adrs/0156-a-close-out-that-main-outran-syncs-and-verifies-again-at-most-three-rounds-and.md § Decision
```

Source: TH-1384.
