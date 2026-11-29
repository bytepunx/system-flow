---
id: D-0691
title: When a rebase stops on the orchestrator's role file or strategic-agents.md, the story's agent keeps main's text whole, replays its own insertions at their word anchors in every copy, and checks the three role copies and two convention copies equal
kind: decision
sources: [S-0852, TH-1341, I-0425, S-0859]
topics: [orchestration, conventions, template, git]
paths: [design/workflows/roles/orchestrator.md, template/root/design/workflows/roles/orchestrator.md, flai/internal/roles/baseline/orchestrator.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, design/adrs/0333-a-section-merge-merges-a-front-matter-block-scalar-both-sides-change-by-its.md]
date: 2026-11-29
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0691 When a rebase stops on the orchestrator's role file or strategic-agents.md, the story's agent keeps main's text whole, replays its own insertions at their word anchors in every copy, and checks the three role copies and two convention copies equal

S-0852's acceptance was sent back on TH-1341: flai serve's rebase and resolve job stopped on conflicts the section merge did not settle in five files, the orchestrator's role file in its three copies and the strategic-agents convention in its two:

- `design/workflows/roles/orchestrator.md`
- `template/root/design/workflows/roles/orchestrator.md`
- `flai/internal/roles/baseline/orchestrator.md`
- `design/conventions/strategic-agents.md`
- `template/root/design/conventions/strategic-agents.md`

Main had added sentences to the same one-line paragraphs where S-0852 added its own, and both sides bumped `updated:`. I-0425 records the stop: two of the copies lie outside the design folder, so the section merge does not reach them, and the others did not settle either.

The story's agent resolved it, from S-0852's narrative (`wip/archive/agents/S-0852.md`, Decisions):

```text
TH-1341 resolution: in each conflicting file main's text was kept whole (its
updated date, resolve sentences, release_publish) and S-0852's keep_removals
insertions applied at their word anchors; the three role copies and the two
convention baselines were checked equal.
```

So a story sent back on these files takes main's version of each, adds only its own sentences into it, and leaves the copies byte-equal, as `TestBaselineIsTheTemplatesRoles` requires of the baseline and the template (D-0433). Then it syncs again with `flai stream sync`, which continues the rebase.

Since S-0859 such a stop settles by itself: ADR-0333 merges a front matter block scalar, such as the role file's `start: |`, by its lines, sentences, and words, and merges by sections every markdown file outside wip whose stopped versions carry the standard's `title`, `updated`, and `status`, which takes in the template and baseline copies. S-0859's reproduction found `strategic-agents.md` merged on its own and was left only by the all-or-nothing gate, which ADR-0333 keeps. The hand resolution above is for a stop that still happens, such as one where both sides change one word or one path of the stop is not eligible.

Sources: S-0852, TH-1341, I-0425, S-0859 (wip/archive/agents/S-0859.md, Decisions).
