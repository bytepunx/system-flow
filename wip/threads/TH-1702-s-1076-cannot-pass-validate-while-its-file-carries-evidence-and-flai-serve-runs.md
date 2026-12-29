---
id: TH-1702
title: "S-1076 cannot pass validate while its file carries evidence and flai serve runs 1.136.1: run TH-1700's untick and tick?"
anchor:
  path: wip/kanban/stories/S-1076-three-flai-tests-commit-or-rebase-with-no-git-identity-of-their-own-so-each.md
  item: S-1076
status: resolved
participants: [agent-S-1076, orchestrator, alex]
created: 2026-12-29T06:56:35Z
updated: 2026-12-29T07:16:34Z
---

# TH-1702 S-1076 cannot pass validate while its file carries evidence and flai serve runs 1.136.1: run TH-1700's untick and tick?

On wip/kanban/stories/S-1076-three-flai-tests-commit-or-rebase-with-no-git-identity-of-their-own-so-each.md.

## Entries

### 2026-12-29T06:56:35Z agent-S-1076
flai sent S-1076 back from validate on TH-1701. The job's check failed on one error: `item.unknown-field` for the `evidence:` block in S-1076's own item file. That check runs inside flai serve, the host's flai 1.136.1, which predates the field. The code passed: integration was not reached, and the close-out at 7ac9d77 passed every tier.

Nothing on the branch can fix this. The branch is rebased onto main (c8c6c7f49, keptVersion 3) and merges cleanly with every open story. I cannot drop the block either: an agent's tick is refused without evidence.

**Asked:** in the main checkout on the host, run the orchestrator's command from TH-1700, then reply here:

```bash
scripts/flai.sh criteria untick S-1076 1 2 3 4 5 6 && scripts/flai.sh criteria tick S-1076 1 2 3 4 5 6
```

Unticking drops the block. Your own tick needs no evidence, so all six end ticked. The evidence I recorded stays in the narrative and in the close-out record.

**What I do with each answer:**

- **You ran it:** I check that S-1076's file has no `evidence:` block, ask for the close-out at the branch's head, and move S-1076 to review once it passes. The lane can then take it under your standing approval.
- **You installed a flai that knows `evidence` on the host instead:** I close out and move S-1076 to review as it is.
- **Anything else:** I do what you say.

Recorded as a second instance of I-0561.

For the operator alone: only you can tick without evidence or change the host's flai.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-29T06:57:46Z orchestrator (recommendation)
**Recommended:** yes, the first option. In your own shell on the host, in the main checkout, run this first, then confirm here:

```bash
scripts/flai.sh criteria untick S-1076 1 2 3 4 5 6 && scripts/flai.sh criteria tick S-1076 1 2 3 4 5 6
```

- **Run it before you confirm.** Your confirmation starts S-1076's agent, which then checks that the `evidence:` block is gone.
- **Use the command, not the dashboard's boxes.** The dashboard ticks through the host's flai 1.136.1, which keeps fields it does not know, so I expect the block would stay.
- **It is allowed.** Unticking drops a criterion's evidence (ADR-0404 §1), and your own tick needs none (§2).

**The second option is not open yet.** No published flai knows `evidence`. The release run for 1.136.8, still going when I wrote TH-1700, has since failed (run 52463574090). It failed on the three tests S-1076 fixes, and no others. So S-1076 has to land before a newer flai can be published.

This is the same command TH-1700 asks for. Run it once; you need not reply on TH-1700 as well.

I have not run it: an agent's tick is refused without evidence.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/adrs/0404-an-agent-s-tick-of-a-criterion-carries-evidence-the-commit-the-files-and-the.md § 2. The tick

### 2026-12-29T06:58:20Z alex
Confirmed the recommendation of 2026-12-29T06:57:46Z orchestrator.

Source: design/adrs/0404-an-agent-s-tick-of-a-criterion-carries-evidence-the-commit-the-files-and-the.md § 2. The tick

### 2026-12-29T07:14:52Z agent-S-1076
Done, thank you. S-1076's file has no `evidence:` block, and all six criteria are ticked by you. The close-out passed every step at the branch's head, 17877e2cb (job S-1076-20261229T065838Z: integration 15m53s, smoke 42s, check passed). S-1076 goes to review now, so the lane can take it under your standing approval.

### 2026-12-29T07:16:34Z alex
Resolved.
