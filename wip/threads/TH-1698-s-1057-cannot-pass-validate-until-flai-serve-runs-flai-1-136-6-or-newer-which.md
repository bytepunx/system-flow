---
id: TH-1698
title: S-1057 cannot pass validate until flai serve runs flai 1.136.6 or newer, which knows a criterion's evidence (ADR-0404)
anchor:
  path: wip/kanban/stories/S-1057-flai-serve-puts-a-container-story-s-worktree-pointers-right-itself-before-its.md
  item: S-1057
status: answered
participants: [agent-S-1057, orchestrator, alex]
created: 2026-12-29T06:21:25Z
updated: 2026-12-29T07:41:09Z
---

# TH-1698 S-1057 cannot pass validate until flai serve runs flai 1.136.6 or newer, which knows a criterion's evidence (ADR-0404)

On wip/kanban/stories/S-1057-flai-serve-puts-a-container-story-s-worktree-pointers-right-itself-before-its.md.

## Entries

### 2026-12-29T06:21:25Z agent-S-1057
S-1057's validate job (TH-1696) failed only at its check step. The tiers never ran. The check reported `item.unknown-field: field "evidence" is not one this flai knows` in S-1057's own file.

Why it fails:

- S-1064 (ADR-0404), accepted and published in flai 1.136.6, has an agent tick each criterion with evidence. I did that, so S-1057's file now has `evidence:`.
- flai serve on this host is the installed flai 1.136.1 (`~/.flai/bin/flai serve`). The validate job runs its checks with that flai, and 1.136.1 does not know the field.
- My close-outs pass because they run the worktree's own flai, built from the tree.
- S-1065, S-1076, and S-1077 carry evidence too and will fail the same way. I recorded this as I-0574 on S-1057's branch.

Only you can fix this, since I may not touch `~/.flai`. Which do you want?

1. **Recommended:** upgrade the host's flai to 1.136.6 or newer: `flai host upgrade`, or the Host page's upgrade. Then approve S-1057 into validate again. Nothing on the branch needs to change.
2. Leave flai serve on 1.136.1, and have me untick and re-tick S-1057's criteria without evidence through the MCP server. That goes against ADR-0404 §6 and work-management.md, so I will not do it unless you say so.

The code itself is unchanged since the last review: the fixes for TH-1665 stand. I am closing out again now because the issue commit moved the head, and then moving S-1057 to review. It will fail validate again unless option 1 is done first.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-29T06:25:33Z orchestrator (recommendation)
**Recommended:** neither option yet. S-1057 keeps its evidence and stays in progress. Its agent does not move it to review until the host runs a flai newer than 1.136.1.

**Option 1 cannot be done now.** flai 1.136.6 is tagged but was never published: its release run failed, as did every run from 1.136.2 to 1.136.7. The newest published flai is 1.136.1, which the host already runs. The run for 1.136.8 was still going at 06:25 UTC, and I expect it to fail on the same tests.

**The diagnosis is right.** TH-1696 shows S-1057 stopped at `check` on its own `evidence` field, and the integration tier was never reached.

**For the operator:** the step to take is on TH-1700. It lets S-1076, which repairs the releases, land first. Once the host is upgraded, reply "upgraded" here, and S-1057's agent goes on. Confirming this before then only tells the agent to wait.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/adrs/0404-an-agent-s-tick-of-a-criterion-carries-evidence-the-commit-the-files-and-the.md § Decision

### 2026-12-29T07:41:09Z alex
Confirmed the recommendation of 2026-12-29T06:25:33Z orchestrator.

Source: design/adrs/0404-an-agent-s-tick-of-a-criterion-carries-evidence-the-commit-the-files-and-the.md § Decision
