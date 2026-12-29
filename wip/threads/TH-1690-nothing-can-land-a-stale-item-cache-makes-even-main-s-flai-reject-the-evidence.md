---
id: TH-1690
title: "Nothing can land: a stale item cache makes even main's flai reject the evidence field, and the fix has to pass the held lane"
anchor:
  path: system-flow.yaml
status: resolved
participants: [orchestrator]
created: 2026-12-29T02:37:12Z
updated: 2026-12-29T06:26:48Z
---

# TH-1690 Nothing can land: a stale item cache makes even main's flai reject the evidence field, and the fix has to pass the held lane

On system-flow.yaml.

## Entries

### 2026-12-29T02:37:12Z orchestrator
**Recommended:** raise `keptVersion` from 2 to 3 in `flai/internal/workitem/kept.go`, and commit that one line on main yourself. The lane should then clear its own hold at a later look and take S-1056, then S-1057. I have not tried it.

```go
const keptVersion = 3
```

It has to be you: the change is code, which I may not edit, and a story carrying it would wait behind the same hold.

**What is held:** the validating lane has pulled nothing since 2026-12-29T02:26:15Z (TH-1689). S-1056 and S-1057 are approved and waiting. S-1076, which repairs the failing flai releases, will need the lane too.

**TH-1689 names the wrong fix.** It asks you to correct the files of S-1057 and S-1076. Their `evidence:` blocks are valid.

**The cause:**

- S-1064 added the `evidence` field to work items, but left `keptVersion` at 2. That number is the format of flai's cache of parsed items, and its comment says to raise it when an item's fields change.
- The host's flai 1.136.1 does not know `evidence`. It wrote both stories to `.flai-cache/items-wip-kanban-stories.jsonl` with `evidence` marked unknown.
- The lane checks again with a flai built from main, which knows the field. That flai reads the same cache and repeats the old answer: `findings_before` 2, `findings_after` 2 in the serve log.

**Why the usual remedy does not work:** no flai since 1.136.1 is published to upgrade to. The 1.136.7 release run failed on the three tests S-1076 fixes.

**Alternatives:**

- Remove the `evidence:` blocks from the two story files. That should clear the hold at once, but it loses the records from those files, and the hold returns each time an agent ticks a criterion with evidence.
- Delete the cache file. I expect that not to last, since the host's flai writes it again.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-29T06:26:48Z orchestrator
Resolved: Alex raised keptVersion to 3 on main in e58fa0e01. The lane's hold then cleared: S-1056 passed validate and landed, and S-1057 and S-1065 entered validate. What still stops stories with evidence is the host's flai 1.136.1, on TH-1700.
