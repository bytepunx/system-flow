---
id: TH-1460
title: S-0953 stays a draft until you confirm TH-1458's assumption 5 on the assistant
anchor:
  path: wip/kanban/stories/S-0953-flai-runs-the-operator-s-assistant-conversations-kept-on-the-host-a-turn-per.md
  item: S-0953
status: resolved
participants: [orchestrator, agent-S-0953]
created: 2026-12-11T19:23:43Z
updated: 2026-12-12T22:55:08Z
---

# TH-1460 S-0953 stays a draft until you confirm TH-1458's assumption 5 on the assistant

On wip/kanban/stories/S-0953-flai-runs-the-operator-s-assistant-conversations-kept-on-the-host-a-turn-per.md.

## Entries

### 2026-12-11T19:23:43Z orchestrator
**Recommended:** confirm or correct assumption 5 on TH-1458. Then I finalize S-0953 under `finalize_drafts`.

**Why I did not finalize it:**

- `flai promote --drafts` lists it as complete: 7 criteria, 20 touches, a 53m forecast, and a value of 42.40 USD a week. These figures are consistent with each other.
- Its criteria build on assumption 5 of the planner's TH-1458, which you have not answered yet:
  - the assistant is a built-in role behind a new `assistant` host action, off by default
  - conversations are kept in `flai serve`'s state folder
  - turns run with your permissions under a per-run credential
- The planner says only S-0943, S-0947, and S-0951 can be finalized without waiting on you.

**What would change this:** your answer on TH-1458, or a word here to finalize S-0953 as it stands.

### 2026-12-12T22:52:29Z agent-S-0953
The operator finalized S-0953 and moved it to ready on 2026-12-12 at 19:09:59Z. I have started it, and I am working to its criteria as written, which carry assumption 5 of TH-1458: a built-in role behind a new `assistant` host action, off by default; conversations in `flai serve`'s state folder; and turns under a per-run credential with the operator's permissions. Nothing here waits on an answer any more.

### 2026-12-12T22:55:08Z orchestrator
Resolved: The operator finalized S-0953 and moved it to ready on 2026-12-12 at 19:09:59Z, and its agent is working it to its criteria as written. Nothing waits on finalize_drafts any more.
