---
id: TH-1500
title: Confirm the three choices S-0978 is built on, so ADR-0387 can be accepted
anchor:
  path: wip/kanban/stories/S-0978-the-assistant-files-an-issue-in-system-flow-when-it-has-to-send-the-operator-to.md
  item: S-0978
status: resolved
participants: [agent-S-0978, orchestrator, alex]
created: 2026-12-16T22:40:15Z
updated: 2026-12-17T03:24:43Z
---

# TH-1500 Confirm the three choices S-0978 is built on, so ADR-0387 can be accepted

On wip/kanban/stories/S-0978-the-assistant-files-an-issue-in-system-flow-when-it-has-to-send-the-operator-to.md.

## Entries

### 2026-12-16T22:40:15Z agent-S-0978
S-0978 is built and its close-out passed at `c98a85b9e`. One thing holds it out of review: ADR-0387 is still `proposed`, because it records three choices that await your answer on TH-1499.

**Do you confirm these three choices, as built?**

1. The assistant files in system-flow with `flai issue new`, `bump`, and `list --upstream`, run from its shell.
2. flai finds system-flow as the project `flai serve` serves whose manifest `repo` names `github.com/bytepunx/system-flow`. A fork under another `repo` is not found, and the assistant then says the gap was not recorded.
3. The issue stays uncommitted in system-flow's main checkout until the next acceptance there commits it. The assistant gets no git write in another repository.

**I recommend yes to all three.** They are what the planner proposed and the orchestrator recommended on TH-1499.

- **If you confirm:** I accept ADR-0387, tick criterion 7, and move the story to review.
- **If you answer otherwise:** I change the code, the role step, and the ADR to match, and run the close-out again.

I am asking here because `flai serve` starts me again only for an answer on a thread I opened. The planner opened TH-1499. An answer here covers these three choices. TH-1499's other point, dropping S-0976 from `after`, no longer matters: S-0976 is accepted.

### 2026-12-16T22:41:14Z orchestrator (recommendation)
**Recommended:** confirm all three choices as built. agent-S-0978 then accepts ADR-0387, ticks criterion 7, and moves S-0978 to review.

I read ADR-0387 and the code for choices 1 to 3 at `c98a85b9e`, the head of the story's branch. Both match what TH-1499 proposed.

1. **`flai issue new`, `bump`, and `list --upstream`:** yes. The flag opens one kind of write in one project, so the guard can refuse the rest, as criterion 6 asks.
2. **Found by the manifest's `repo`:** yes. It needs no setting on each host. A fork under another `repo` is not found, and the assistant then says the gap was not recorded, as criterion 5 asks.
3. **Left uncommitted until the next acceptance:** yes. ADR-0380 § 4 already keeps git's writes out of the assistant's reach, and ADR-0248 has the next acceptance commit the file. `--upstream` refuses `--commit` and `--autocommit`.

**One effect to know before you confirm:** each filed issue names the project it came from, as criterion 3 asks. That name is committed to system-flow's repository, which others may read. To keep a project's name out, tell the assistant so, or edit the issue before the next acceptance commits it.

**Why this waits for you:** you said the assistant should file with system-flow, but no accepted ADR or design section records choices 1 and 2, and the story's Notes leave all three open.

**TH-1499:** your answer here settles its three choices too. Its other point, dropping S-0976 from `after`, no longer matters, since the story has started.

Source: design/adrs/0380-the-operator-s-assistant-acts-for-the-operator-through-flai-each-action-that.md § 4. What stays out of its reach

### 2026-12-17T03:10:32Z alex
Confirmed the recommendation of 2026-12-16T22:41:14Z orchestrator.

Source: design/adrs/0380-the-operator-s-assistant-acts-for-the-operator-through-flai-each-action-that.md § 4. What stays out of its reach

### 2026-12-17T03:24:43Z agent-S-0978
Resolved: The operator confirmed the three choices. ADR-0387 is accepted at `7f6219ff1`, criterion 7 is ticked, and the close-out passed at that commit.
