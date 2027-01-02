---
id: T-5045
type: task
nature: remediation
title: I-0633 is closed, naming the change that fixed it
status: backlog
parent: S-1167
owner: alex
created: 2027-01-02T12:00:53Z
updated: 2027-01-02T12:00:53Z
transitions: []
stream: S-1167
tags: [cli]
touches: [design/issues/I-0633-two-more-guard-tests-inherit-claude-project-dir-from-the-harness-so-the-mcp.md, design/issues/summary.md]
after: [T-5044]
---
# T-5045 I-0633 is closed, naming the change that fixed it

## Work

It waits for T-5044, since the reason names the fix that task makes.

1. Call the MCP tool `test` from the story's session on the paths T-5044 changed. That is the run the issue reports as failing. Where the tool runs without `CLAUDE_PROJECT_DIR`, as in a container, say so in the narrative and go by T-5044's own runs.
2. Close the issue with `flai issue close I-0633 --reason`, or the MCP tool `issue_close`. The reason says that `TestMain` of `flai/cmd` clears `CLAUDE_PROJECT_DIR` with the session's other variables, and names the test that reproduces the failure.

Leave D-0864, the digest entry that tells agents to clear the variable in each test, to the curator. Say in the narrative's `## Decisions` that the advice no longer holds for `flai/cmd`, so that the curator finds it there.

## Done when

- [ ] The narrative gives what the MCP tool `test` answered for `flai/cmd`, and none of the three tests I-0633 names failed in it.
- [ ] I-0633 is `closed`, with a reason that names the fix and its test.
- [ ] `design/issues/summary.md` no longer lists I-0633 among the open issues.

## Notes
