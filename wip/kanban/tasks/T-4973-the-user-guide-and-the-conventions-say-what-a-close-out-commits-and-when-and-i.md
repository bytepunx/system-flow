---
id: T-4973
type: task
nature: remediation
title: The user guide and the conventions say what a close-out commits and when, and I-0519 is closed
status: backlog
parent: S-1147
owner: alex
created: 2027-01-02T10:22:51Z
updated: 2027-01-02T10:22:51Z
transitions: []
stream: S-1147
tags: [docs, issues]
touches: [docs/users/flai.md, design/conventions/delegation.md, template/root/design/conventions/delegation.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, template/CHANGELOG.md, design/issues/I-0519-the-close-out-commits-edits-made-while-its-tiers-ran-and-records-its-pass-at.md, design/issues/summary.md]
after: [T-4970, T-4971, T-4972]
---
# T-4973 The user guide and the conventions say what a close-out commits and when, and I-0519 is closed

## Work

Bring the prose in line with what the other tasks built:

- `docs/users/flai.md`: "What the close-out reuses", "Answered from the record", "The close-out job", and the section on a container story's close-out. Say that a close-out commits first, what it commits after the run, where it stops when the worktree changed, and what to do then.
- `delegation.md`, here and in the template: the rule "edit nothing in the worktree until `verified`" stays, but its reason, "the close-out commits an edit made while its tiers run", is no longer true. An edit made then stops the close-out and costs the run.
- `work-management.md`, here and in the template: the rule on the close-out says that it verifies and "then it commits what is outstanding". Say the new order.
- The template's `CHANGELOG.md` names both convention changes.

Then close the issue with `flai issue close I-0519 --reason "<what fixed it>"`, naming the ADR and the tests that hold the fix.

It waits for T-4970, T-4971, and T-4972, whose behavior it describes, and the issue is closed only once the fix is in.

## Done when

- The guide and both copies of the two conventions describe the behavior as built, and no text still says that the close-out commits an edit made while its tiers ran.
- I-0519 reads `status: closed` with the reason, and `design/issues/summary.md` no longer lists it.
- `flai check --strict`, the markdown lint, and the template's tests pass.

## Notes
