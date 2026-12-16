---
id: I-0490
title: Git state in the main checkout that stops a publish or a landing is put right only in a shell
class: efficiency
status: open
count: 1
first_reported: 2026-12-16T16:26:27Z
last_reported: 2026-12-16T16:26:27Z
updated: 2026-12-16T16:26:27Z
---

# I-0490 Git state in the main checkout that stops a publish or a landing is put right only in a shell

## Description
Git state in the main checkout that stops a publish or a landing is put right only in a shell

## Instances

### 2026-12-16T16:26:27Z
Story: S-0977.
When the remote's main moved, a publish is refused until the operator fetches, rebases, and publishes again. When the main checkout holds uncommitted changes, the merge queue holds a story as dirty_main and its panel gives git stash push -- <files> to copy. Changing to pull-request acceptance asks for git push origin main first. The dashboard names the state and the command and can do none of them. Found while listing what the operator still does in a shell (ADR-0385); the cost of one occurrence was not measured.

## Remediation
