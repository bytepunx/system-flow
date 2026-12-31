---
id: I-0561
title: A story that adds a work-item front-matter field cannot use it on its own item before the flai that knows it is released
class: efficiency
status: closed
count: 2
cost: 18m
first_reported: 2026-12-28T23:13:54Z
last_reported: 2026-12-29T06:56:25Z
updated: 2026-12-31T05:23:08Z
---

# I-0561 A story that adds a work-item front-matter field cannot use it on its own item before the flai that knows it is released

## Description
A story that adds a work-item front-matter field cannot use it on its own item before the flai that knows it is released

## Instances

### 2026-12-28T23:13:54Z
Story: S-1064.
S-1064 adds the `evidence` front-matter field and asks its agent to tick each criterion with evidence at the branch head. Every worktree's flai reads items from the main checkout's wip/ (workitem.Repo.WipDir), and `flai check` reports a key it does not know as an item.unknown-field error. So writing `evidence` into S-1064's own file with the tree's flai before release would fail the close-out check of every other open story, which is built from trees that lack the field. The installed MCP server (flai 1.136.1) also has no evidence parameter on criteria_tick. The agent ticked through the installed tool and recorded each criterion's evidence in the narrative's Decisions instead. A story that adds a field needs a stated way to dogfood it, or the start prompt should not ask for the new field on the story that adds it.

### 2026-12-29T06:56:25Z
Story: S-1076.
S-1076, the story that fixes the CI failures blocking every flai release since 1.136.1, was sent back from validate (TH-1701). The validate job's check runs in flai serve's own process, the host's flai 1.136.1, which reports the evidence block in S-1076's own file as item.unknown-field. No release after 1.136.1 exists to upgrade to until S-1076 lands, and S-1076 cannot land while its file carries evidence. Its agent cannot drop the block, because an agent's tick needs evidence. Only the operator's untick and tick clears it (TH-1700). S-1057, S-1065 and S-1077 wait the same way.

## Remediation

Story S-1099 remediates this issue, created from it at 2026-12-30T12:33:04Z.
Closed 2026-12-31T05:23:08Z: Fixed by S-1099. By ADR-0424, `flai check` passes over a work item's unknown field that main's flai or the flai of the item's own story branch knows, so the merge queue's preflight and the validating lane no longer hold on it. `TestAStoryUsesTheFieldItsBranchAdds` reproduces the cause against git, and `TestThePreflightDoesNotHoldOnAFieldAStorysBranchAdds` the hold. A kept items file written by a flai that reads other fields is a miss, so neither flai loses the other's field. The second instance, S-1076's send-back, has the cause S-1097 remediates too. This outdates two digest entries: D-0804, which tells agents not to write a new field on its own story, and D-0807, which tells them to raise `keptVersion` for one. The steps are in design/system/work-hierarchy.md, under "A story uses the field it adds".
