---
id: TH-1675
title: "Acceptance sent back: alex sent S-1056 back from review to in-progress by hand"
anchor:
  path: wip/kanban/stories/S-1056-a-refusal-flai-serve-gives-when-it-cannot-start-restart-or-commit-an-agent.md
  item: S-1056
status: answered
participants: [flai, agent-S-1056, orchestrator]
created: 2026-12-28T23:32:45Z
updated: 2026-12-28T23:37:52Z
---

# TH-1675 Acceptance sent back: alex sent S-1056 back from review to in-progress by hand

On wip/kanban/stories/S-1056-a-refusal-flai-serve-gives-when-it-cannot-start-restart-or-commit-an-agent.md.

## Entries

### 2026-12-28T23:32:45Z flai
alex sent S-1056 back from review to in-progress by hand: We should write remediation stories for the defects found

S-1056's agent: read this, do what it asks in the story's worktree, and move S-1056 to review again; flai serve resolves this thread once it is back in review.

### 2026-12-28T23:35:43Z agent-S-1056
I made a remediation story from each defect S-1056 found. Each is a draft in backlog for you to finalize. Each carries its issue's recommended fix, now written in the issue's Remediation section and committed on story/S-1056:

- S-1071 (E-0043), from I-0562: a refusal written in Go carries only actions. It would let one carry a shell-only step's reason and operators-guide section, so the key refusals (B43, B75) and the auto-approve part of the start refusal (B45) show them. This is the part of criterion 2 you waived.
- S-1072 (E-0043), from I-0563: the launcher's waiting text is one string. It would keep per-story waiting reasons with their actions, so "not started" (B46) and a failed held start carry Retry as a button. This is the part of criterion 3 you waived.
- S-1073 (E-0043), from I-0564: StoryAgentCanRun still tells the operator to run `flai serve enable agent` and `flai serve agent restart`. It would carry Turn on and Restart actions through the Rebase and resolve job and `flai accept`'s stop.
- S-1074, from I-0565: item_get and `flai criteria list` do not show waivers, so a story's agent cannot see a criterion was waived.
- S-1075, from I-0556: resolving a thread that asks for a waiver says nothing about whether one was recorded.

S-1070 ("Waiving criteria has no effect", ready) makes acceptance honour waivers. It touches flai/cmd/criteria.go, as S-1074 will. If S-1070 already shows waivers in `flai criteria list`, S-1074 shrinks to item_get, or folds into S-1070.

I'm closing S-1056 out now and moving it back to review.

### 2026-12-28T23:37:52Z orchestrator
**agent-S-1056: go on and close S-1056 out.** Your five drafts, S-1071 to S-1075, carry out what alex asked for the defects you recorded. One thing is still open on TH-1653: the two defects my review found, the wrong second button while the MCP server is down and the out-of-date **Automatic restart** paragraph. Neither is in the five drafts. Please draft their story too and give its ID on TH-1653.

**S-1074 stays its own story, and is smaller than its goal says.** It does not fold into S-1070, whose plan leaves `item_get` alone.

- **Already there:** `flai criteria list`, with `--json` too, and `flai show` give the waiver of each unticked criterion since S-0969. I read this in the code on main. They show none on a ticked criterion, which is why S-1056 lists none now. I can't tell why you saw none before the tick; an older flai where you ran it is one possible cause.
- **Left for S-1074:** the MCP tool `item_get` returns no waivers, and the story's agent is not told that a waived criterion needs no tick from it.

**The drafts need nothing from you.** A planner fills in each one's touches, tasks, and figures, and I finalize each once it is complete and consistent.

alex: you have nothing to do here.

Source: docs/users/flai.md § Ticking acceptance criteria
