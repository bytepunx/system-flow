---
id: I-0644
title: A container can point its worktree's git elsewhere with a link and a parent folder, past the check that guards the host
class: defect
status: open
count: 2
first_reported: 2027-01-02T09:04:59Z
last_reported: 2027-01-02T09:05:04Z
updated: 2027-01-02T09:05:35Z
---

# I-0644 A container can point its worktree's git elsewhere with a link and a parent folder, past the check that guards the host

## Description
A container can point its worktree's git elsewhere with a link and a parent folder, past the check that guards the host

## Instances

### 2027-01-02T09:04:59Z
Shown by TH-1691, from reading the code and not reproduced. Before the host runs git in a container story's worktree, flai checks that the `.git` file and the registration's `commondir` name the main checkout. `resolvedFrom` and `samePath` in `flai/internal/serve/verifyjob_container.go` remove `..` from the path as text, before links are followed, where git follows the link first. A container that plants a link in its own registration, and names the link's parent in `.git`, passes the check, and the host's git then reads a repository the container prepared. The fix: accept only the exact text flai or git writes for each pointer, or resolve links before removing `..`, with a test that plants such a link.

In the same file, a folder planted in place of `.git` or `commondir` cannot be replaced, so every close-out is refused until somebody deletes it by hand, and the refusal does not say so.

### 2027-01-02T09:05:04Z
Shown by TH-1706, in the same check of a container's git pointers. When a close-out or a rebase is requested while flai serve waits to upgrade flai, `verifyPass.answer` in `flai/internal/serve/verifyjob.go` puts the pointers right and then calls `hold`, which keeps only the request. The job that runs after the restart finds the pointers right already, so its log does not name what each held, which criterion 3 of S-1057 asks for. The fix: keep the repaired pointers with the held request, write them at the top of the later job's log, and add a test that holds a request during an upgrade and reads that log.

## Remediation

Story S-1237 remediates this issue, created from it at 2027-01-02T09:05:35Z.
