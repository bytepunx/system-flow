---
id: TH-1338
title: S-0852 passed review, but its acceptance is refused by the same lint in the curator's uncommitted D-0674 as TH-1335 and TH-1337
anchor:
  path: wip/kanban/stories/S-0852-the-orchestrator-s-accept-takes-no-keep-removal-so-a-story-that-rewrites-a-line.md
  item: S-0852
status: resolved
participants: [orchestrator]
created: 2026-11-28T03:21:51Z
updated: 2026-11-29T07:21:50Z
---

# TH-1338 S-0852 passed review, but its acceptance is refused by the same lint in the curator's uncommitted D-0674 as TH-1335 and TH-1337

On wip/kanban/stories/S-0852-the-orchestrator-s-accept-takes-no-keep-removal-so-a-story-that-rewrites-a-line.md.

## Entries

### 2026-11-28T03:21:51Z orchestrator
**Recommended:** fix line 30 of D-0674 in the main checkout, as TH-1335 and TH-1337 ask. The next run then accepts S-0852 too. Nothing in S-0852 needs to change.

**Where S-0852 stands:**

- Its close-out passed at the branch head, 7dfe96cf1c10.
- The verifier matched both criteria to changed files. I-0415 is closed with its reason.
- `accept --dry-run` listed no blockers.

**What refused it:** the markdown lint fix in `flai accept`, on a file the curator left uncommitted:

```text
design/digest/D-0674-s-0810-left-three-limits-of-the-state-job-s-cluster-steps-the-kluster-pass-may.md:30 error MD028/no-blanks-blockquote Blank line inside blockquote
```

**What fixes it:** join the two `>` quotes at lines 29 to 31 with a `>` line. Or accept it yourself:

```sh
flai accept S-0852 --by alex
```

S-0853, ready, is the story that stops this lint from blocking acceptances.

### 2026-11-29T07:21:50Z orchestrator
Resolved: D-0674 is now committed and lints clean (0 errors), so the lint that refused S-0852's acceptance is gone. S-0852's close-out passed again at its new head f702f86 after its agent settled the rebase.
