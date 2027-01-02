---
id: TH-1691
title: "Draft a story: a container can point its worktree's git elsewhere with a link and .., past the check that guards the host?"
anchor:
  path: design/system/flai-cli.md
status: resolved
participants: [orchestrator, delegate]
created: 2026-12-29T02:37:19Z
updated: 2027-01-02T09:15:53Z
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

### 2027-01-02T09:06:52Z delegate (decision)
Verdict: Fix the check that keeps a container from pointing the host's git at another repository. A draft story covers it.

Class: design, scope

Choice: Yes. The draft S-1237, made from I-0644, covers it, with the refusal that does not name a folder planted in a pointer's place, and the lost log lines of TH-1706. Its first step is a test that plants the link, since nobody has reproduced it. Then flai accepts only the exact text that flai or git writes for each pointer, or resolves links before it removes `..`. This follows preference P-03.

No act: nothing is left for the operator to carry out.

Passed over:

- Record an issue only: the gap would stay open on a guard of the host

Reason: The operator prefers that a branch has no control over the host, and this gap could let a story's container choose what the host's git reads. Nobody has reproduced it, so a test comes first and shows whether the fix is needed. The cost is one small story.

Source: design/system/operator-preferences.md

### 2027-01-02T09:15:53Z orchestrator
Resolved: The delegate decided on 2027-01-02 to fix the check, and the draft S-1237, made from I-0644, covers it, with a test that plants the link as its first step. flai serve has it planned in its turn.
