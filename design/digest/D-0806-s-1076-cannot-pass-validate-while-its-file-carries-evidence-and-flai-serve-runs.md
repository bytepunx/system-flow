---
id: D-0806
title: "S-1076 cannot pass validate while its file carries evidence and flai serve runs 1.136.1: run TH-1700's untick and tick: Recommended: yes, the first option"
kind: answer
sources: [TH-1702, TH-1700, TH-1701, TH-1698, TH-1704, TH-1697, TH-1699, I-0561, I-0574, I-0575, S-1076, S-1069, S-1057, S-1065, S-1097, S-1099]
topics: [workflow, flai, release]
paths: [flai/internal/workitem/front-matter-fields.txt, design/system/work-hierarchy.md, design/system/workflow.md, design/adrs/0404-an-agent-s-tick-of-a-criterion-carries-evidence-the-commit-the-files-and-the.md]
date: 2026-12-29
status: active
absorbed_by: ""
asked_again: []
cited: [S-1097]
---

# D-0806 S-1076 cannot pass validate while its file carries evidence and flai serve runs 1.136.1: run TH-1700's untick and tick: Recommended: yes, the first option

A story whose own item file carries a front-matter field the host's flai does not know cannot pass the validating lane. The job a story gets on entering validate runs `flai check` in the host's flai, and that check fails on `item.unknown-field` in the story's own file. The same finding in another story's file is only a note outside the story.

S-1076 met this on 2026-12-29. Its criteria were ticked with `evidence` (ADR-0404), the host ran flai 1.136.1, which predates that field, and flai sent the story back on TH-1701. Its close-out had passed every tier, and nothing on its branch could fix it.

The operator, alex, confirmed the orchestrator's recommendation on TH-1702 at 2026-12-29T06:58:20Z, for the operator to run this in the main checkout:

```bash
scripts/flai.sh criteria untick S-1076 1 2 3 4 5 6 && scripts/flai.sh criteria tick S-1076 1 2 3 4 5 6
```

Why it took that form:

- Unticking drops the `evidence` block, and the operator's own tick needs none (ADR-0404 §1 and §2). An agent's tick is refused without evidence, so an agent cannot do this.
- It ran through `scripts/flai.sh`, built from the tree. The orchestrator expected the dashboard's boxes to leave the block, since they tick through the host's flai, which keeps fields it does not know. Nobody tried that.
- Installing a newer flai was the other way out. None was published: each release since 1.136.2 failed in CI on the tests S-1076 fixes (I-0558).

The close-out then passed and S-1076 landed. This loses the evidence from the story's file, so it suits a story that must land before a newer flai can be published.

The other way is to wait, with the evidence kept. The orchestrator recommended it for S-1057 on TH-1698: its agent does not move it to review until the host runs a flai that knows the field. The operator confirmed that at 2026-12-29T07:41:09Z. TH-1704 gave the same advice for S-1069. flai 1.136.9, the first release published after S-1076 landed, reads the field. The host was running it when S-1069 entered validate at 07:43:34Z, and S-1069 passed with its evidence in place and was accepted.

S-1057 went the same way. Its agent moved it to review once it saw the host on 1.136.9, without waiting for the "upgraded" reply TH-1698 asked for, and the branch needed no change (`wip/archive/agents/S-1057.md`, Decisions). It entered validate at 08:45:05Z with its evidence in place and was accepted at 09:03:03Z. I-0574 records the cause, which S-1097 has since removed here: the lane checked a story with the host's flai, while its close-out ran the worktree's own.

S-1065 was sent back for the same reason on TH-1697 and asked for the host upgrade on TH-1699, where the orchestrator gave the same advice. It kept its evidence, waited, and was accepted at 19:05:21Z. I-0575 records the same cause as I-0574, and names two remedies: the lane's check honours the manifest's `flai.command`, or an outdated flai serve holds the job until it is upgraded rather than sending the story back.

So an agent whose story is held this way changes nothing on its branch. The step is the operator's: upgrade the host when a published flai knows the field, or untick and tick when the story must land before one can be published.

S-1097 took the first remedy and closed I-0574 and I-0575. Since [ADR-0419](../adrs/0419-when-the-manifest-in-a-story-s-worktree-names-flai-command-the-state-job-runs.md), the job runs the `flai verify` of the `flai.command` that the manifest in the story's worktree names, as this repository's does. So once the host runs a flai release that holds S-1097, a story here no longer meets this. The steps above remain for a host on an older flai, for a project whose manifest names no `flai.command`, and for a story worked in a container, whose suites still run with the image's flai.

S-1099 made the finding itself advisory: since [ADR-0424](../adrs/0424-flai-check-passes-over-a-work-item-s-unknown-field-that-main-or-the-item-s-own.md), `flai check` passes over a field of a work item that main's flai or the flai of the item's own story branch knows. So a host whose flai holds S-1099 no longer sends such a story back in a project that builds flai itself, as this one does. A host on an older flai still does, until it is upgraded.

How a story uses the field it adds is in [work-hierarchy.md](../system/work-hierarchy.md#a-story-uses-the-field-it-adds), which replaced the rule D-0804 held.

Sources: TH-1702, TH-1700, TH-1701, TH-1698, TH-1704, TH-1697, TH-1699, I-0561, I-0574, I-0575, S-1076, S-1069, S-1057, S-1065, S-1097.
