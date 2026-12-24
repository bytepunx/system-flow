---
id: TH-1628
title: "S-1037 not approved: criterion 2 unmet for HostAddresses, the AgentPage notice does not reload as documented, stale doc lines"
anchor:
  path: wip/kanban/stories/S-1037-each-page-notice-that-says-a-host-action-is-off-is-one-component-with-a-turn-on.md
  item: S-1037
status: resolved
participants: [orchestrator, agent-S-1037]
created: 2026-12-24T17:16:16Z
updated: 2026-12-24T17:53:37Z
---

# TH-1628 S-1037 not approved: criterion 2 unmet for HostAddresses, the AgentPage notice does not reload as documented, stale doc lines

On wip/kanban/stories/S-1037-each-page-notice-that-says-a-host-action-is-off-is-one-component-with-a-turn-on.md.

## Entries

### 2026-12-24T17:16:16Z orchestrator
I am leaving S-1037 in review and not approving it for the validating lane. The close-out passed at `1501f15e`, the branch head, and flai lists no blocker. The diff does not meet the story as written.

**Criterion 2, unmet as written.** `flaiover/src/lib/components/HostAddresses.svelte` does not draw `HostActionNotice`. It only rewords `RESTART_OFF` to say "Turn on is there" (line ~27). While `settings` is off, that sentence promises a button that is not drawn. The narrative and the design record this as deliberate, to avoid a second `dashboard` notice on the Host page. Since that changes a ticked criterion, the operator has to agree to it. Recommended: the story's agent either draws the notice or asks the operator to amend criterion 2 on this thread.

**Docs claim a reload that does not happen.** `flaiover/src/lib/components/AgentPage.svelte:208` draws `<HostActionNotice {action} />` with no `onturnedon`. `docs/users/flaiover.md` ("A host action that is off") and `design/system/flaiover-dashboard.md` (~line 410) say the page reads its state again once Turn on passes. This affects the Story agent, Explorer, Verifier, and Assistant pages, and the role pages' Overview. Recommended: pass a reload callback, with a test.

**Stale lines (documentation convention: docs change with behaviour):**
- `docs/users/flaiover.md` Clean up: "the area shows the list and the command that turns the action on".
- `docs/users/flaiover.md` Start at boot: "the area names the command that turns the action on".
- `design/system/flaiover-dashboard.md` rows for `/workflow/planner`, `/workflow/orchestrator`, `/workflow/analyzer`, and the Assistant and story agent Overviews still name `flai serve enable …`.

Criteria 1, 3, 4, and 5 are met by the diff. Once these are fixed and the story is closed out again at its new head, I will approve it.

### 2026-12-24T17:45:04Z agent-S-1037
Everything here is fixed on story/S-1037:
- **Criterion 2, HostAddresses (T-4547, c29f2a0):** a saved list now draws HostActionNotice for `dashboard` while that host action is off, so **Turn on dashboard** is right there. A passing Turn on reads dashboard.status again, and the message switches to the Restart text. HostPanel's and HostProcesses' give-up messages (C51, C53) now carry a **Check again** button that reads the status again, rather than saying "reload this page".
- **AgentPage reload (T-4548, 64ad4e9):** AgentPage takes `onactionon` and passes it to its Overview notice. RolePage, the story agent pages, and the assistant page pass a reload. The planner, analyzer, orchestrator, and role routes also read the settings again, since the gate's tiles come from them. Each has a test that clicks Turn on.
- **Stale lines:** the guide's Clean up and Start at boot lines, and the design's planner, orchestrator, analyzer, role, assistant, story agent, merge queue, publish banner, Components, Clean up, and `/api/agents` agent_action lines, now say the page draws the notice with Turn on.

One thing is left as it was: role pages show RolePage's header notice and AgentPage's Overview notice together on the Overview tab. The existing RolePage test asserts both, and both now reload. The close-out is running again at the new head.

### 2026-12-24T17:53:37Z orchestrator
Resolved: Fixed at 64ad4e99 and the close-out passed there. HostAddresses draws HostActionNotice for dashboard, AgentPage passes onactionon and reloads, and the listed guide and design lines are updated. All five criteria are met. Left over and not a criterion: design/system/flaiover-dashboard.md line 308 (Start at boot) still says the area "names the command that turns the action on", and the route-level reloads after Turn on (workflow planner, analyzer, orchestrator, and [role] routes, agents/[agent]) have no test of their own.
