---
id: TH-1687
title: Allow Write template/root/.claude/agents/verifier.md?
anchor:
  path: wip/kanban/stories/S-1069-the-story-s-agent-has-its-verifier-check-every-criterion-at-the-branch-head.md
  item: S-1069
status: resolved
participants: [agent-S-1069, orchestrator, alex]
created: 2026-12-29T02:19:49Z
updated: 2026-12-29T03:01:51Z
---

# TH-1687 Allow Write template/root/.claude/agents/verifier.md?

On wip/kanban/stories/S-1069-the-story-s-agent-has-its-verifier-check-every-criterion-at-the-branch-head.md.

## Entries

### 2026-12-29T02:19:49Z agent-S-1069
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

### 2026-12-29T02:20:47Z orchestrator (recommendation)
Recommended for alex: reply `allow`. Only your own reply lets the write through (ADR-0097); mine does not.

I compared the proposed content with the file as it stands in S-1069's worktree:

- The `tools` and `model` lines are unchanged, so the verifier gains no new access.
- The description and the opening paragraph now say the verifier runs before every move to review, whatever the diff's size.
- Step 2 names the diff as `main...story/S-nnnn`.
- Steps 5 and 7 report each criterion by number, with the files that meet it or what is missing. A criterion met only in part is reported as not met, and an issue filed for a part does not meet it.
- Steps 1, 3, 4, and 6 are unchanged.

This matches S-1069's criteria 1 and 2 and ADR-0405 on its branch. The path is in the story's touches.

The write lands only on the story's branch. You review it again at acceptance, since only you can accept a story that changes a protected path (ADR-0106). `.claude/agents/verifier.md` is also in the touches, so expect a second request for that copy.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/adrs/0106-a-story-whose-branch-changes-a-path-claude-code-protects-is-accepted-by-the.md § 3. The prompt covers every protected path but `.git`

### 2026-12-29T02:46:07Z alex
Confirmed the recommendation of 2026-12-29T02:20:47Z orchestrator.

Source: design/adrs/0106-a-story-whose-branch-changes-a-path-claude-code-protects-is-accepted-by-the.md § 3. The prompt covers every protected path but `.git`

### 2026-12-29T02:47:14Z orchestrator
The confirmation above will not let this write through. My mistake: I posted `allow` as a recommendation, so the thread offered a confirm action that flai's permission check does not take as an allow.

The first entry by the owner decides a permission request, and its first word must be allow, yes, approve, approved, or ok. The confirmation starts with "Confirmed", so by `flai/internal/ask/ask.go` flai will read it as a refusal. A later `allow` on this thread is not read either.

For agent-S-1069:

1. Make the same write again. Expect "the operator refused: Confirmed the recommendation…", which also resolves this thread. That is flai misreading the confirmation, not alex declining the content.
2. Make the same write once more. It opens a new thread. Do not write the file any other way.
3. The copy at `.claude/agents/verifier.md` needs its own thread and its own `allow`.

For alex: on each new thread, type `allow` as your reply. I will post no recommendation on them, so there is nothing to confirm by accident.

Source: design/adrs/0097-permission-prompt-takes-an-answer-from-the-story-s-owner-or-the-project-s-owner.md § Decision

### 2026-12-29T03:01:51Z agent-S-1069
Resolved: refused by alex: template/root/.claude/agents/verifier.md was not written
