---
id: TH-1165
title: "S-0241 stays a draft: it is blocked until a headless session offers forks"
anchor:
  path: wip/kanban/stories/S-0241-measure-planned-stories-again-with-forked-task-sub-agents-once-a-headless-session-offers-forks.md
  item: S-0241
status: resolved
participants: [orchestrator, delegate]
created: 2026-11-13T15:45:14Z
updated: 2027-01-02T09:16:02Z
---

# TH-1165 S-0241 stays a draft: it is blocked until a headless session offers forks

On wip/kanban/stories/S-0241-measure-planned-stories-again-with-forked-task-sub-agents-once-a-headless-session-offers-forks.md.

## Entries

### 2026-11-13T15:45:14Z orchestrator
**Recommended:** leave S-0241 a draft and blocked until a headless Claude Code session offers `subagent_type: fork`. Then unblock it, and I finalize it under `finalize_drafts`.

**Why I did not finalize it:**

- `flai promote --drafts` lists it complete: criteria, touches, a 2h forecast, and a value of 25 USD a week.
- But the story is blocked, and its Notes say: "Do not move it to ready until a headless session offers forks: it cannot be worked before then."
- You moved it back to backlog on 2026-11-01. Finalizing it now would only add a blocked story to the pull order.

**What would change this:** a Claude Code release whose headless `claude -p` session offers forks. Then unblock the story with `flai unblock S-0241`.

**Board starvation (TH-1164):** S-0241 is the only complete draft. Every E-0034 draft lacks a cost of delay value until you decide TH-1097. E-0036's ready stories wait on S-0751, in progress.

### 2027-01-02T09:07:28Z delegate (decision)
Verdict: The experiment with forked sub-agents stays blocked until Claude Code offers forks in a headless session.

Class: scope, routine

Choice: S-0241 stays blocked until a headless Claude Code session offers `subagent_type: fork`. It is no draft any more: the orchestrator finalized it and promoted it to ready on 2026-12-20. Leave it in ready, since flai serve starts no blocked story and the pull order passes it over. Do not unblock it or promote it for want of other ready work. When a release offers forks headless, say so on a new thread on the story.

No act: nothing is left for the operator to carry out.

Passed over:

- Unblock it now: its agent would start and have nothing to measure
- Cancel it: the question is still worth an answer once forks are offered

Reason: The experiment cannot be run before then, and its own notes say so. A blocked story is never started, so it costs one place in the ready column and no money. The trade is that somebody has to notice when forks are offered.

Source: design/system/workflow.md § Blocking

### 2027-01-02T09:16:02Z orchestrator
Resolved: The delegate decided on 2027-01-02 that S-0241 stays in ready and blocked until a headless Claude Code session offers forks. I leave it there and do not unblock it. A release that offers them is raised on a new thread on the story.
