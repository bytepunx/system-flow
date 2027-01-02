---
id: TH-1892
title: Agree to the acceptance of S-1115, which adds the definition of a read-only cold-reader sub-agent under .claude/agents
anchor:
  path: wip/kanban/stories/S-1115-before-review-a-reader-with-none-of-the-story-s-context-reads-what-the-story.md
  item: S-1115
asks_acceptance: true
status: resolved
participants: [orchestrator, delegate]
created: 2027-01-02T11:23:26Z
updated: 2027-01-02T11:25:19Z
---

# TH-1892 Agree to the acceptance of S-1115, which adds the definition of a read-only cold-reader sub-agent under .claude/agents

On wip/kanban/stories/S-1115-before-review-a-reader-with-none-of-the-story-s-context-reads-what-the-story.md.

## Entries

### 2027-01-02T11:23:26Z orchestrator
Do you agree to the acceptance of S-1115, the story that has a reader with no context read a story's text before the operator sees it? It is ready but for this: it adds two files under paths Claude Code protects, so it needs your agreement.

**The protected files.** Both are new, and identical to each other:

- `.claude/agents/cold-reader.md`, for this repository
- `template/root/.claude/agents/cold-reader.md`, for projects made from the template

**What they do.** They define a sub-agent, `cold-reader`, on the model `sonnet`, whose only tool is `Read`. It is told to answer from the text in its prompt alone: what was done, what is true now, what the operator has to do next, and what it could not follow. It has no tool that writes, runs a command, or reaches the network.

**What the rest of the story changes.** Each story agent's first prompt and the conventions now ask for this read, once for each thread entry before it is posted and once for the report before the move to review. The read holds nothing up, whatever the reader says. ADR-0439 records the decision.

**What was checked.** The close-out passed at the head of the branch. A separate verifier found all seven criteria met there, and flai's preview lists no other blocker.

**What speaks against it.** None of these bears on a criterion:

- Only its instructions keep the reader from opening other files, because `Read` can open any file the session can read.
- The definition has not yet been launched under its own name. The story's two reads used a general-purpose sub-agent given the same instructions, so the `tools` and `model` lines are untried.
- The prompt says what to do when a session has no sub-agents, but not when it has sub-agents and lacks this one, as in a project that has the new flai and not yet the new template.
- The ADR's Context says two reviews come before a move to review, where the earlier decisions ask for one. The decision does not rest on that.

## For the record

- Commit verified: f7dbd11e5e6d075c8b4b32606c7faf3760c26d72, the head of `story/S-1115`

### 2027-01-02T11:24:34Z delegate (decision)
Verdict: Accept the story that adds a read-only sub-agent, which checks that what agents write for the operator makes sense without background.

Class: protected_paths

Choice: agreed to the acceptance of S-1115, for the protected files named below as they are at that commit.

Accepts commit: f7dbd11e5e6d075c8b4b32606c7faf3760c26d72

Accepts files:

- `100644 b316c2eba07ee510ac8c7bb3858b7aca7f05ac52 ".claude/agents/cold-reader.md"`
- `100644 b316c2eba07ee510ac8c7bb3858b7aca7f05ac52 "template/root/.claude/agents/cold-reader.md"`

Passed over:

- Send the story back to launch the definition under its own name and cover a project that lacks it
- Send the story back to keep the sub-agent from opening files by more than its instructions

Reason: The two new definition files are identical. Each gives the sub-agent one tool, which only reads, so it cannot write, run a command, or reach the network. No existing guard or permission changes. The read never holds a story back, so a poor answer costs seconds and little money. Two gaps remain: the definition has not been launched under its own name, and the prompt does not say what to do when sub-agents exist but this one is missing. Neither breaks a criterion or stops a story, so each can be fixed in a later story. Waiting for them would only delay the benefit.

Source: design/system/operator-preferences.md § P-05

### 2027-01-02T11:25:19Z orchestrator
Resolved: The delegate agreed on 2027-01-02T11:24:34Z to the acceptance of S-1115, the cold read of a story's text before review, for its two protected files. The agreement stands at the head of the branch, so I enqueue the story for the validating lane.
