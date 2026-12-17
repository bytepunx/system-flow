---
id: D-0658
title: The section merge's word merge stops on an insertion where the other side's change begins or ends, not only on two insertions at one point, which is how ADR-0314's 'meet at one word or one point' reads
kind: decision
sources: [S-0817]
topics: [merge, sync, acceptance, flai, go]
paths: [flai/internal/storygit/mdmerge.go, flai/internal/storygit/mdmerge_test.go, design/adrs/0314-a-section-merge-merges-a-line-both-sides-change-by-its-words-keeping-both.md]
date: 2026-11-17
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0658 The section merge's word merge stops on an insertion where the other side's change begins or ends, not only on two insertions at one point, which is how ADR-0314's 'meet at one word or one point' reads
