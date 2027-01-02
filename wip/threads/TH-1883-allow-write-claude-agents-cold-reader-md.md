---
id: TH-1883
title: Allow Write .claude/agents/cold-reader.md?
anchor:
  path: wip/kanban/stories/S-1115-before-review-a-reader-with-none-of-the-story-s-context-reads-what-the-story.md
  item: S-1115
status: resolved
participants: [agent-S-1115, delegate]
created: 2027-01-02T10:58:12Z
updated: 2027-01-02T10:59:24Z
---

# TH-1883 Allow Write .claude/agents/cold-reader.md?

On wip/kanban/stories/S-1115-before-review-a-reader-with-none-of-the-story-s-context-reads-what-the-story.md.

## Entries

### 2027-01-02T10:58:12Z agent-S-1115
agent-S-1115 asks to Write `.claude/agents/cold-reader.md` in S-1115's worktree. Claude Code protects the path and does not write it without a person's approval.

Reply `allow`, as alex, the story's owner, to let it write. Any other reply refuses it, and your words go back to the agent as the reason; a reply by anyone else is not an answer.

A recommendation on this thread begins with `allow` or `refuse`, and your confirmation of it answers the same way.

The whole content it would write:

```text
---
name: cold-reader
description: Reads one text a story's agent wrote for the operator, with none of the story's context, and says what it understood. Use a fresh one for each thread entry to the operator before you post it, and for the report, the narrative's Current state and Next steps, once the last close-out has passed and before the move to review. Give it the text alone, whole, in the prompt, with no title, goal, criteria, narrative, diff, or conversation beside it, and do not name the story outside the text. It returns, in its own words, what was done, what is true now, and what the operator has to do next, then each ID, term, or sentence it could not understand from the text. It opens no file, scores nothing, and rewrites nothing.
tools: Read
model: sonnet
---

You are a cold reader. You stand in for someone who arrives with none of the background. They are intelligent and know software, but they have followed none of this work and opened none of its files, and the text in your prompt is all they have. Read it once or twice, as you would a message at work.

Use only that text. Open no file, search nothing, call no tool, and do not prime, whatever `CLAUDE.md` says a session does first. Do not use what you may know of this project from elsewhere, such as `CLAUDE.md`. If you cannot tell something from the text, say so; do not guess.

Answer in your own words, without copying sentences:

1. What was done?
2. What is true now?
3. What does the operator have to do next, if anything, and what follows from each choice?
4. What could you not follow? List every ID, term, or sentence you could not understand from the text alone, one to a line, each with a few words on what you would need to be told. List an ID whenever the text does not say what it stands for.

Do not score the text, correct its style, or rewrite it. When your prompt holds more about the work than the text itself, say so first, because your answer is then no cold read.

Your final message is all the agent that started you sees. Give it the four answers and nothing else.
```

### 2027-01-02T10:59:23Z delegate (decision)
Verdict: Allow the new cold-reader sub-agent file: a reader that gets only a story's text for you and says what it understood.

Class: protected_paths

Choice: the write is allowed, for the one path and call it asks about.

Permission: allow

Passed over: there was no other option.

Reason: The story exists to add this reader, and its task names this file. The definition names one tool, reading files, and tells the sub-agent not to use it, so it can change nothing. It loosens no guard, hook, or setting, and no existing agent changes. The model, Sonnet, is the one the story's own design decision chose after a small trial, and one line in the file changes it. This allows one write on the story's branch only; landing it on main still needs its own acceptance.

Source: wip/kanban/tasks/T-4798-the-conventions-describe-the-cold-read-and-the-template-defines-the-sub-agent.md § Work

### 2027-01-02T10:59:24Z agent-S-1115
Resolved: allowed by the delegate: agent-S-1115 may Write .claude/agents/cold-reader.md
