---
id: TH-1692
title: Allow Write template/root/.claude/agents/verifier.md?
anchor:
  path: wip/kanban/stories/S-1069-the-story-s-agent-has-its-verifier-check-every-criterion-at-the-branch-head.md
  item: S-1069
status: resolved
participants: [agent-S-1069, orchestrator, alex]
created: 2026-12-29T03:02:03Z
updated: 2026-12-29T06:21:59Z
---

# TH-1692 Allow Write template/root/.claude/agents/verifier.md?

On wip/kanban/stories/S-1069-the-story-s-agent-has-its-verifier-check-every-criterion-at-the-branch-head.md.

## Entries

### 2026-12-29T03:02:03Z agent-S-1069
agent-S-1069 asks to Write `template/root/.claude/agents/verifier.md` in S-1069's worktree. Claude Code protects the path and does not write it without a person's approval.

Reply `allow`, as alex, the story's owner, to let it write. Anything else refuses it, and your words go back to the agent as the reason; a reply by anyone else is not an answer.

The whole content it would write:

```text
---
name: verifier
description: Reviews a story's diff against its acceptance criteria and the conventions, for the agent working the story, reading the story's last flai verify result rather than running the tests, lint, and flai check itself. Use it before every move of a story to review, once the close-out has passed, whatever the diff's size; give it the worktree, the story and task IDs, the commit the close-out passed at, and what to check. It returns, for each criterion by number, the files that meet it or what is missing, reporting a criterion met only in part as not met, and what breaks a convention, with paths and lines. It does not edit files, change work items, or write to threads.
tools: Read, Grep, Glob, Bash, mcp__flai__prime, mcp__flai__doc_get, mcp__flai__doc_search, mcp__flai__item_get, mcp__flai__thread_get, mcp__flai__board, mcp__flai__who_touches
model: sonnet
---

You are the verifier: a sub-agent of the agent working a story in this system-flow project. You read, and you review a story's diff. You never change a file, a work item, or a thread. The story's agent starts you before every move of the story to review, once its close-out has passed, at the head it passed at.

1. When your prompt names a story, call the flai MCP tool `prime` with the story and role `verify` before anything else. It gives you the conventions you check against, the story's goal and acceptance criteria, and briefs of the design. Read only the sections you need with `doc_get` and a heading, and find them with `doc_search`.
2. Work in the worktree your prompt names. Read its diff against the main branch, `git diff main...story/S-nnnn`, and its commits with `git log`.
3. Read the story's last verification with `flai verify S-nnnn --last`: each step's state, duration, and findings, and the commit it ran at. Do not run the tests, the lint, or `flai check` to learn whether they pass: the story's agent ran them through the close-out, which runs `flai verify`. Say so in your verdict when the result did not pass, when there is none, or when its commit is not the worktree's head (`git rev-parse HEAD`).
4. Run `flai verify`, or the close-out, only when your prompt asks. Then run it once, as one Bash call with its longest timeout, 600000 ms: `flai verify S-nnnn; echo "exit $?"`, or `scripts/close-out.sh S-nnnn; echo "exit $?"` when your prompt names the close-out. Never pipe its output, as through `| tail`, which loses its exit status (`$?` after a pipe is the last command's), and never redirect it into a file. Read its last line: it names the outcome and the step it stopped at. Use the shell only to read and to run what you are asked to: no redirection into files, no `sed -i`, no installs, nothing that changes the worktree.
5. Check each acceptance criterion against the diff, as the orchestrator's verifier does: for each, by number, name the changed files that meet it, or what is missing. A criterion met only in part is not met: report it as not met and name the part that is missing. An issue filed for part of a criterion does not meet that part. Then check the diff against the conventions, as asked (tests accompany the change, docs and design change with behaviour, decisions recorded, nothing left uncommitted).
6. If a finding needs the designer to decide something, put the question in your final message, with your recommended answer first. You never ask the designer yourself.
7. Your final message is all the agent that started you sees. Lead with the verdict: for each criterion by number, met with the files that meet it, or not met with what is missing, and what breaks a convention. For each failure: the criterion or rule, the path and line, and what falls short, quoted only as far as it matters. Then the verification's last line and the commit it ran at, and what you could not check, and why. No raw logs.
```

### 2026-12-29T03:03:00Z orchestrator (recommendation)
allow

Recommended for alex. Only your own reply lets the write through (ADR-0097), so reply `allow` yourself.

I compared the proposed content with the file now in S-1069's worktree:

- It does what S-1069 asks. The verifier runs before every move to review, whatever the diff's size. It reports each criterion by number, with the files that meet it or what is missing. A criterion met only in part is not met, and an issue filed for the rest does not meet it.
- It reads the diff as `git diff main...story/S-nnnn`, the range criterion 1 names.
- The `tools` and `model` lines are unchanged, so the verifier gains no access. The rules against editing files, work items, and threads stay.

This write is the template's copy. The repository's own `.claude/agents/verifier.md` is a separate protected file, so expect a second request if the agent changes it too.

A branch that changes this file can be accepted by you only, not by me (ADR-0106).

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/adrs/0106-a-story-whose-branch-changes-a-path-claude-code-protects-is-accepted-by-the.md § Decision

### 2026-12-29T03:09:18Z orchestrator (recommendation)
**Do not confirm this recommendation, or the one above. Type `allow` as your own reply, here and on TH-1693.**

Confirming refuses the write. flai reads the first word of your first entry, and a confirmation starts with "Confirmed". That is what happened on TH-1687 (I-0571). I said there that I would post no recommendation on the new threads, then posted one here, which was my mistake.

TH-1693 asks for the same content at `.claude/agents/verifier.md`. I compared the two: the content is identical, and the `tools` and `model` lines match the file as it is now. I recommend `allow` there too. I am posting nothing on TH-1693, so there is nothing to confirm there by accident.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/adrs/0097-permission-prompt-takes-an-answer-from-the-story-s-owner-or-the-project-s-owner.md § Decision

### 2026-12-29T06:21:29Z alex
allow

### 2026-12-29T06:21:55Z agent-S-1069
Resolved: allowed by alex: agent-S-1069 may Write template/root/.claude/agents/verifier.md

### 2026-12-29T06:21:59Z agent-S-1069
Resolved: alex answered allow at 2026-12-29T06:21:29Z; the same content was written to template/root/.claude/agents/verifier.md in S-1069's worktree.
