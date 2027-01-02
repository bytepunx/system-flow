---
id: T-5034
type: task
nature: remediation
title: The flai guide and the design say what resolving a permission thread answers
status: backlog
parent: S-1164
owner: alex
created: 2027-01-02T11:50:16Z
updated: 2027-01-02T11:50:16Z
transitions: []
stream: S-1164
tags: [cli, docs]
touches: [docs/users/flai.md, design/system/flai-cli.md, design/system/agent-adapters.md]
after: [T-5032]
---
# T-5034 The flai guide and the design say what resolving a permission thread answers

## Work

It waits for T-5032, whose ADR it describes. It shares no file with T-5033, so the two can run together.

- In `docs/users/flai.md`, § Writes to protected paths, add a paragraph after the one on confirming a recommendation. It says what a resolve with no reason does, what one with a reason does, that the agent asks again on the same thread while it holds the write, and that a thread left resolved without an answer makes the next try ask on a new one. Say that a flai released before this story reads any resolve as a refusal, so there reply `allow` and do not resolve first (I-0597).
- In the same file, bring the `permission_prompt` row of the MCP tools into line where it says what answers the write.
- In `design/system/flai-cli.md`, bring the `ask/` line of the package list into line, linking the ADR.
- In `design/system/agent-adapters.md`, in the hold-and-ask contract, say in a sentence of its own that a resolve with no reason is no answer, linking the ADR.

## Done when

- [ ] The guide tells an operator who resolved a permission thread, with a reason or without, what happens to the write and what to do to let it through.
- [ ] The three documents agree with the ADR, link it, and carry the day's `updated`.
- [ ] No sentence left in them says that a resolve refuses a write, or that only a reply or a confirmation answers one.
- [ ] `flai check --strict` and the markdown lint pass.

## Notes
