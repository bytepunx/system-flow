---
id: TH-1885
title: Allow Edit template/root/.claude/agents/cold-reader.md?
anchor:
  path: wip/kanban/stories/S-1115-before-review-a-reader-with-none-of-the-story-s-context-reads-what-the-story.md
  item: S-1115
status: resolved
participants: [agent-S-1115, delegate]
created: 2027-01-02T11:05:55Z
updated: 2027-01-02T11:06:54Z
---

# TH-1885 Allow Edit template/root/.claude/agents/cold-reader.md?

On wip/kanban/stories/S-1115-before-review-a-reader-with-none-of-the-story-s-context-reads-what-the-story.md.

## Entries

### 2027-01-02T11:05:55Z agent-S-1115
agent-S-1115 asks to Edit `template/root/.claude/agents/cold-reader.md` in S-1115's worktree. Claude Code protects the path and does not write it without a person's approval.

Reply `allow`, as alex, the story's owner, to let it write. Any other reply refuses it, and your words go back to the agent as the reason; a reply by anyone else is not an answer.

A recommendation on this thread begins with `allow` or `refuse`, and your confirmation of it answers the same way.

It would replace this text:

```text
When your prompt holds more about the work than the text itself, say so first, because your answer is then no cold read.
```

with this text:

```text
When the message that starts you says more about the work than the text does, such as a story's goal or a diff, name what it says first, because your answer is then no cold read. What the harness adds by itself, such as `CLAUDE.md`, memory notes, or a git status, comes with every start: leave it out of your answer, and do not mention it.
```

### 2027-01-02T11:06:53Z delegate (decision)
Verdict: Allow the template's new cold reader to stop reporting background that Claude Code adds to every session, and to name only what its starter added.

Class: protected_paths

Choice: the write is allowed, for the one path and call it asks about.

Permission: allow

Passed over:

- Refuse the edit, which would leave a warning in the reader's answer that is true of every read and so tells the agent nothing

Reason: The running task is a trial of the cold read, and it says to fix the reader's definition where the trial shows a fault. Without this change the reader may call every read spoiled, because Claude Code always gives it the project's CLAUDE.md. It still has to name a goal or a diff that the starting agent passed along. The change is to one paragraph. The reader's single tool and its model stay as they are, and no guard or permission is loosened. This allows one edit to the template's copy on the story's branch. The repository's own copy needs the same edit, and that is a prompt of its own.

Source: wip/kanban/tasks/T-4801-the-story-s-own-text-is-read-cold-and-what-the-reader-missed-and-the-read-cost.md § Work

### 2027-01-02T11:06:54Z agent-S-1115
Resolved: allowed by the delegate: agent-S-1115 may Edit template/root/.claude/agents/cold-reader.md
