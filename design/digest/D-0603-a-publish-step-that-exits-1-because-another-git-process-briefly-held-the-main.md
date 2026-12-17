---
id: D-0603
title: "A publish step that exits 1 because another git process briefly held the main checkout's index lock, with nothing tagged, committed, or pushed, is unblocked and run again once; a second failure blocks and asks again, never a retry loop"
kind: decision
sources: [S-0764, TH-1142, I-0359, S-0793, S-0833]
topics: [release, formula, git, orchestration]
paths: [design/workflows/formulas/publish.md, design/issues/I-0359-flai-release-pending-fails-when-another-process-holds-the-main-checkout-s-git.md]
date: 2026-11-13
status: compacted
absorbed_by: ""
asked_again: [TH-1230]
cited: [S-0793, S-0833, T-3386, TH-1230]
---

# D-0603 A publish step that exits 1 because another git process briefly held the main checkout's index lock, with nothing tagged, committed, or pushed, is unblocked and run again once; a second failure blocks and asks again, never a retry loop
