---
id: TH-1335
title: S-0837 passed review, but its acceptance is refused by lint in the curator's uncommitted D-0674
anchor:
  path: wip/kanban/stories/S-0837-a-publish-the-orchestrator-starts-is-a-release-publish-call-and-makes-no-story.md
  item: S-0837
status: resolved
participants: [orchestrator, alex]
created: 2026-11-28T01:33:58Z
updated: 2026-11-28T21:46:55Z
---

# TH-1335 S-0837 passed review, but its acceptance is refused by lint in the curator's uncommitted D-0674

On wip/kanban/stories/S-0837-a-publish-the-orchestrator-starts-is-a-release-publish-call-and-makes-no-story.md.

## Entries

### 2026-11-28T01:33:58Z orchestrator
**Recommended:** fix line 30 of the curator's uncommitted digest entry in the main checkout. Then the next run can accept S-0837. Nothing in the story needs to change.

**Where S-0837 stands:**

- Its close-out passed at the branch head, 2137c844be4e.
- The verifier matched every one of the 8 criteria to changed files.
- `accept --dry-run` listed no blockers.

**What refused it:** the markdown lint fix in `flai accept`. That fix lints the main checkout's uncommitted files, and it could not fix this one:

```text
design/digest/D-0674-s-0810-left-three-limits-of-the-state-job-s-cluster-steps-the-kluster-pass-may.md:30 error MD028/no-blanks-blockquote Blank line inside blockquote
```

The cause: D-0674 has two `>` quotes in a row with a blank line between them, at lines 29 to 31. The curator left the file uncommitted.

**What fixes it (pick one):**

1. Put a plain sentence between the two quotes, or merge them into one quote with a `>` line between the two paragraphs.
2. Or run `flai digest edit D-0674` with the quotes joined.

Once you have done that, say so here, or accept it yourself:

```sh
flai accept S-0837 --by alex
```

**Why I did not fix it:** I cannot edit files. S-0853, now ready, is the story that stops the curator's lint from blocking acceptances.

### 2026-11-28T21:46:55Z alex
Resolved: S-0837 was accepted
