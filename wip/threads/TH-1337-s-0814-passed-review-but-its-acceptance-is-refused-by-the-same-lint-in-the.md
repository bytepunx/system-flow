---
id: TH-1337
title: S-0814 passed review, but its acceptance is refused by the same lint in the curator's uncommitted D-0674 as TH-1335
anchor:
  path: wip/kanban/stories/S-0814-the-review-page-and-the-board-show-the-suites-each-step-needs-and-ran-and.md
  item: S-0814
status: resolved
participants: [orchestrator, alex]
created: 2026-11-28T02:04:25Z
updated: 2026-11-28T22:09:30Z
---

# TH-1337 S-0814 passed review, but its acceptance is refused by the same lint in the curator's uncommitted D-0674 as TH-1335

On wip/kanban/stories/S-0814-the-review-page-and-the-board-show-the-suites-each-step-needs-and-ran-and.md.

## Entries

### 2026-11-28T02:04:25Z orchestrator
**Recommended:** fix line 30 of D-0674 in the main checkout, as TH-1335 asks for S-0837. Then the next run accepts both stories. Nothing in S-0814 needs to change.

**Where S-0814 stands:**

- Its close-out passed at the branch head, 380e31b8d756.
- The verifier matched all 4 criteria to changed files, and every changed file is under its touches.
- `accept --dry-run` listed no blockers.

**What refused it:** the markdown lint fix in `flai accept`, on a file the curator left uncommitted:

```text
design/digest/D-0674-s-0810-left-three-limits-of-the-state-job-s-cluster-steps-the-kluster-pass-may.md:30 error MD028/no-blanks-blockquote Blank line inside blockquote
```

**What fixes it:** join the two `>` quotes at lines 29 to 31 with a `>` line, or put a plain sentence between them. Or accept it yourself:

```sh
flai accept S-0814 --by alex
```

S-0853, ready, is the story that stops this lint from blocking acceptances.

### 2026-11-28T22:09:30Z alex
Resolved: S-0814 was accepted
