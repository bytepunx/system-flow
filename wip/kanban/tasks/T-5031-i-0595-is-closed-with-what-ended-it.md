---
id: T-5031
type: task
nature: remediation
title: I-0595 is closed with what ended it
status: backlog
parent: S-1163
owner: alex
created: 2027-01-02T11:45:19Z
updated: 2027-01-02T11:45:19Z
transitions: []
stream: S-1163
tags: [docs]
touches: [design/issues/I-0595-documents-and-command-help-that-s-1088-did-not-touch-still-give-four-built-in.md, design/issues/summary.md]
after: [T-5028, T-5029, T-5030]
---
# T-5031 I-0595 is closed with what ended it

## Work

It waits for the other three tasks, since its reason says what they did.

1. Go through each place the issue's instance names, at the head of the branch, and check that its list is right now.
2. Search the help, `design/system`, and `docs` once more for "four built-in", "four agents", and lists of roles that stop at the analyzer or the curator. Settle what is left with the cause of the issue. A list may rightly name four roles, as `design/conventions/strategic-agents.md` does for the four it binds.
3. Close the issue from the worktree with `flai issue close I-0595 --reason "<what fixed it>"`, naming the tests that hold the lists. It writes `design/issues/summary.md` again.

## Done when

- [ ] Every place the issue names is right at the head of the branch.
- [ ] I-0595 is closed with a reason that names the tests, and the summary no longer lists it.
- [ ] `flai check --strict` is clean for the story.

## Notes
