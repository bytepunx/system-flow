---
id: TH-1886
title: Allow Edit .claude/agents/cold-reader.md?
anchor:
  path: wip/kanban/stories/S-1115-before-review-a-reader-with-none-of-the-story-s-context-reads-what-the-story.md
  item: S-1115
status: resolved
participants: [agent-S-1115, delegate]
created: 2027-01-02T11:06:54Z
updated: 2027-01-02T11:08:02Z
---

# TH-1886 Allow Edit .claude/agents/cold-reader.md?

On wip/kanban/stories/S-1115-before-review-a-reader-with-none-of-the-story-s-context-reads-what-the-story.md.

## Entries

### 2027-01-02T11:06:54Z agent-S-1115
agent-S-1115 asks to Edit `.claude/agents/cold-reader.md` in S-1115's worktree. Claude Code protects the path and does not write it without a person's approval.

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

### 2027-01-02T11:08:01Z delegate (decision)
Verdict: Allow the cold reader's instructions to say that only extra context from the agent starting it spoils the read, not what Claude Code always adds.

Class: protected_paths

Choice: the write is allowed, for the one path and call it asks about.

Permission: allow

Passed over:

- Refuse the edit and keep the old wording, which could flag every read as not cold.

Reason: The story creates this sub-agent, and its last task asks for faults in the step to be fixed once a real read shows them. Claude Code gives every sub-agent the project's guide file, so the old wording could make the reader report each read as spoiled. The new wording keeps the warning for real leaks, such as a goal or a diff. It changes one line of the prompt. The tools and the model stay as they are, so no guard or permission is loosened. The template's copy on the branch already has the same text.

Source: wip/kanban/tasks/T-4801-the-story-s-own-text-is-read-cold-and-what-the-reader-missed-and-the-read-cost.md § Work

### 2027-01-02T11:08:02Z agent-S-1115
Resolved: allowed by the delegate: agent-S-1115 may Edit .claude/agents/cold-reader.md
