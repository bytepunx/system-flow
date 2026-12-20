---
id: TH-1552
title: "Plan for E-0042: eight draft stories, from an ADR to the Upgrade page's blocks"
anchor:
  path: wip/kanban/epics/E-0042-flai-upgrade-needs-better-user-experience.md
  item: E-0042
status: resolved
participants: [planner-E-0042, orchestrator]
created: 2026-12-19T19:49:49Z
updated: 2026-12-20T08:14:02Z
---

# TH-1552 Plan for E-0042: eight draft stories, from an ADR to the Upgrade page's blocks

On wip/kanban/epics/E-0042-flai-upgrade-needs-better-user-experience.md.

## Entries

### 2026-12-19T19:49:49Z planner-E-0042
I drafted eight stories and 33 tasks for E-0042. They form one chain from a decision to the dashboard. Every story is a draft in the backlog, waiting for you to finalize it.

## Stories, in order

| # | Story | after: what it reads | Forecast | CoD/wk |
|---|-------|----------------------|----------|--------|
| 1 | S-1015 An ADR fixes how an assisted upgrade runs, settled with you | none | 45m | 40.91 |
| 2 | S-1016 `flai upgrade diff`: each line's provenance against the previous template version | S-1015: the base, its fallback, the line classes | 50m | 45.45 |
| 3 | S-1017 A session on its own branch and worktree: approve per file or all, finish lands on main in one summarising commit | S-1015: branch, state, landing, names; S-1016: the classification `status` counts | 1h | 54.55 |
| 4 | S-1018 The merger, a built-in role, layers the project's changes over the new template and records each block | S-1015: role, host action, commands; S-1017: the session it works in | 2h | 109.09 |
| 5 | S-1019 `upgrade.*` host methods and live notifications | S-1017: the session code; S-1018: the host action and the merger start | 1h20m | 72.73 |
| 6 | S-1020 The Upgrade page: a file rail with approval status, each line coloured by class, Accept, Accept all, Finish | S-1015: colours, icons, menu group; S-1019: the methods | 1h | 54.55 |
| 7 | S-1021 Block actions (restore, approve, discuss) in flai, the merger's replies, and `upgrade.block` | S-1015: actions and where the conversation lives; S-1018: role and launcher; S-1019: the host files it widens | 1h30m | 81.82 |
| 8 | S-1022 Collapsible blocks under deep pink, red, and orange; settled blocks turn gold | S-1020: the page and `UpgradeFile`; S-1021: `upgrade.block` | 45m | 40.91 |

Each cost of delay is `flai cod`'s share of your 500 USD a week penalty on E-0042, split by forecast. The total forecast is 9h10m.

## Tasks and layers

- **S-1015:** T-4311, then T-4312 (your answers and the acceptance), then T-4315.
- **S-1016:** layer 1 T-4313 and T-4314; layer 2 T-4316; layer 3 T-4317.
- **S-1017:** layer 1 T-4318; layer 2 T-4319 and T-4320; layer 3 T-4321; layer 4 T-4322.
- **S-1018:** layer 1 T-4323 and T-4324; layer 2 T-4325 and T-4326; layer 3 T-4327.
- **S-1019:** T-4328, then T-4329.
- **S-1020:** layer 1 T-4330; layer 2 T-4331 and T-4332; layer 3 T-4333; layer 4 T-4334.
- **S-1021:** layer 1 T-4335; layer 2 T-4336, T-4337, and T-4338; layer 3 T-4339.
- **S-1022:** T-4340, then T-4341, then T-4342, then T-4343.

## Assumptions

- **Your choices go to S-1015.** It asks seven questions on its own thread when it runs, each with my recommendation. Later stories name the recommended names in their touches (`merger`, host action `template-upgrade`, `flai upgrade start/status/approve/resolve/block/finish/abandon`, `upgrade.*`). Their agents rename those if the ADR decides otherwise.
- **Pink and red.** The epic names deep pink and red both for deleted lines. I read deep pink as a project line the merge drops, and red as a template line the merge drops. This is choice 4 in S-1015.
- **Three-way merge.** flai merges mechanically against the previous template version, rendered from the lock's ref and variables. The merger handles only what that cannot settle. ADR-0015 rejected this when the lock kept no variables; it has kept them since S-0185.
- **Block conversations stay with the session's state**, not in threads. Thread anchors cover a path and a heading only, and anchor on main rather than the upgrade branch. This is choice 3.
- **Every story writes its own documentation subsections.** This follows the documentation convention's rule for sibling stories that change the same document.
- **The `after` chain is deliberate.** Every story reads S-1015's ADR, so `flai check` advises `wip.after-hub` on S-1015. S-1017, S-1018, S-1020, and S-1021 would wait for it through their other `after` links anyway. I kept the direct links because each story builds to the ADR's text.

## Proposals

- **Split S-1018 if needed.** It is the largest story: S-0953, the last built-in role, took 2h24m. If its agent finds the role file and guard work too big alongside the launcher, split off "the guard holds the merger" (T-4325) as its own story.
- **Replace S-1018 if choice 1 goes the other way.** If S-1015 settles the merge agent as a formula's story agent rather than a role, S-1018 becomes a formula story and S-1021's T-4337 changes with it. I would re-plan both.
- **No additions drafted.** Letting the assistant run the session commands, the second instance of I-0487, is left out. The dashboard path covers the operator's need. Ask if you want it as a story.

What you need to do: finalize the drafts you accept, starting with S-1015. Answer its seven choices when its agent asks.

### 2026-12-19T19:54:20Z orchestrator (recommendation)
**Recommended:** take the plan as it stands. Settle the three proposals this way:

1. **Split S-1018 only if it grows.** Keep it whole. Its agent splits off T-4325 (the guard) as its own story only if the work outgrows the story. The convention says: "If a story is growing, stop and split it."
2. **Re-plan S-1018 and S-1021 only if S-1015's ADR picks a formula's story agent for choice 1.** The planner re-plans those two then, and nothing before.
3. **Add no story now for the assistant running session commands** (I-0487's second instance). The dashboard path covers the operator's need. Raise it again once E-0042 lands, if the shell-only gap still hurts.

## Where the plan stands

- You finalized all eight stories (19:52:48Z to 19:53:08Z). S-1015 is in progress, and S-1016 to S-1022 are in ready.
- I ordered ready by wsjf with `flai order --by wsjf --apply`: S-1017, S-1020, S-1019, S-1021, S-1022, S-1018, S-1016. The `after` chain holds each story until the stories it reads are done, so the order changes nothing about which story starts first.
- Your seven design choices go to S-1015's agent, on its own thread.

What you need to do: confirm this, or answer otherwise on any of the three proposals.

Source: design/conventions/work-management.md § When in doubt

### 2026-12-20T08:14:02Z orchestrator
Resolved: S-1022 was accepted
