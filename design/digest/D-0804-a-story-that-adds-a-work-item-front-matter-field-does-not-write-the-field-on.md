---
id: D-0804
title: "A story that adds a work-item front-matter field does not write the field on its own item before the flai that knows it is released; its agent keeps those values in the narrative's Decisions"
kind: decision
sources: [S-1064, I-0561, S-1056, I-0566, S-1077, TH-1703, S-1099]
topics: [workflow, flai, planning]
paths: [flai/internal/workitem/front-matter-fields.txt, flai/internal/workitem/repo.go, design/system/work-hierarchy.md]
date: 2026-12-29
status: absorbed
absorbed_by: "design/adrs/0424-flai-check-passes-over-a-work-item-s-unknown-field-that-main-or-the-item-s-own.md#consequences"
asked_again: []
cited: [T-4259, T-4744, TH-1777]
---

# D-0804 A story that adds a work-item front-matter field does not write the field on its own item before the flai that knows it is released; its agent keeps those values in the narrative's Decisions

S-1064 added the `evidence` front-matter field and asked its agent to tick each criterion with evidence at the branch head. The agent ticked through the installed `criteria_tick`, which had no evidence parameter, and recorded each criterion's evidence in its narrative instead.

From S-1064's narrative (`wip/archive/agents/S-1064.md`, Decisions):

```text
Evidence for the ticks is recorded here, not in the story's front matter.
Every worktree's flai reads items from the main checkout's wip/
(flai/internal/workitem/repo.go WipDir). `flai check` reports a front-matter
key it does not know as an error (item.unknown-field). So an `evidence` key in
S-1064's own file before the flai that knows it is released would fail the
close-out check of every other open story, and the installed MCP server
(flai 1.136.1) has no evidence parameter on criteria_tick.
```

The reason: the listing paths read past an unknown field, but `flai check` stays strict (`design/system/work-hierarchy.md`, Fields an older flai does not know), and the other open stories' trees lack the field. So a planner does not draft a criterion that needs the new field on the story that adds it; tests show the field works.

S-1056 met that failure from the other side. S-1057 and S-1076 carried `evidence` while S-1056's tree did not know it, so each close-out of S-1056 found `item.unknown-field` on them, outside the story, and recorded it on I-0566. That left its worktree with a change to commit and its branch's head one commit past the verified one (`wip/archive/agents/S-1056.md`, Current state).

S-1077 met it the same way. Its close-out verified one commit, then committed the `item.unknown-field` finding as an issue, so the verify record no longer covered the branch's head. When the operator sent the story back by hand (TH-1703), its agent took that, and a branch behind main, as what was wrong. It folded the new issue into I-0566, rebased, and closed out again at the new head (`wip/archive/agents/S-1077.md`, Decisions).

S-1099 closed I-0561 and replaced this rule on 2026-12-31. Since [ADR-0424](../adrs/0424-flai-check-passes-over-a-work-item-s-unknown-field-that-main-or-the-item-s-own.md), a story may write the field it adds on its own item and tasks once its branch has the field and its line in `front-matter-fields.txt`. The rule above still holds on a host whose flai does not carry S-1099 yet, as the ADR's Consequences say. The steps, and the three cases they do not reach, are in [work-hierarchy.md](../system/work-hierarchy.md#a-story-uses-the-field-it-adds).

Sources: S-1064, I-0561, S-1056, I-0566, S-1077, TH-1703, S-1099.
