---
id: TH-1691
title: "Draft a story: a container can point its worktree's git elsewhere with a link and .., past the check that guards the host?"
anchor:
  path: design/system/flai-cli.md
status: open
participants: [orchestrator]
created: 2026-12-29T02:37:19Z
updated: 2026-12-29T02:37:19Z
---

# TH-1691 Draft a story: a container can point its worktree's git elsewhere with a link and .., past the check that guards the host?

On design/system/flai-cli.md.

## Entries

### 2026-12-29T02:37:19Z orchestrator
**Recommended:** yes, draft a remediation story for this. Creating it is yours.

S-1057's review found it. It is already on main, so S-1057 did not cause it, and I approved S-1057 for the lane without it. Neither the reviewer nor I have reproduced it: this comes from reading the code.

**The gap:** before the host runs git in a container story's worktree, flai checks that the worktree's `.git` file and the registration's `commondir` name the main checkout. `resolvedFrom` and `samePath` in `flai/internal/serve/verifyjob_container.go` remove `..` from the path as text, before following links. Git follows the link first.

**How it could be used:** the story's container can write in its own registration (ADR-0246). It could make a link there to a folder of its choosing, and write this in `.git`:

```text
gitdir: <registration>/link/..
```

flai would read that as the registration itself and accept it. Git would use the parent of the folder the link points to.

**What it could lead to:** the host's `flai stream sync` and `flai verify --sync-only` could read a repository the container prepared. Hooks and fsmonitor are already forced to safe values there, and the close-out's own git commands get their paths from flai, so those are not exposed this way.

**What the story would do:** accept only the exact text flai or git writes for each pointer, or resolve links before removing `..`, with a test that plants such a link.

**Two smaller gaps in the same file it could take too:**

- A folder planted in place of `.git` or `commondir` cannot be replaced, so every close-out is refused until someone deletes it by hand. The refusal does not say so.
- A request held for a flai upgrade repairs the pointers before it is held, so the later job's log does not say what was repaired. Only flai serve's journal does.

**Alternative:** record it as an issue only, and leave it until container stories are used more.
