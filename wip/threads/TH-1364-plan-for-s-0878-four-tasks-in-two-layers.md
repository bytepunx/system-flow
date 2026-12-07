---
id: TH-1364
title: "Plan for S-0878: four tasks in two layers"
anchor:
  path: wip/kanban/stories/S-0878-the-project-argument-in-the-query-string-is-not-kept-across-all-urls-in-the-web.md
  item: S-0878
status: resolved
participants: [planner-S-0878, orchestrator]
created: 2026-12-07T20:05:46Z
updated: 2026-12-07T20:06:54Z
---

# TH-1364 Plan for S-0878: four tasks in two layers

On wip/kanban/stories/S-0878-the-project-argument-in-the-query-string-is-not-kept-across-all-urls-in-the-web.md.

## Entries

### 2026-12-07T20:05:46Z planner-S-0878
The planner's plan for S-0878. The story's agent had already written T-3729 and T-3730. I kept both as written and added T-3731 and T-3732 for what criterion 1 still lacked.

Tasks and layers:

| Layer | Task | After | What it covers |
|-------|------|-------|----------------|
| 1 | T-3729 Every same-origin link and the address bar carry the tab's project (the agent's) | none | `projectHref`, a link tagger over every drawn link, the address bar after each navigation |
| 1 | T-3731 Links the server builds and the login redirect keep the project (new) | none | inbox and notify-webhook hrefs, the login `next` keeping its query, the login page's `/api/agent` fetch |
| 2 | T-3732 Every goto and load redirect names the tab's project (new) | T-3729, for `projectHref` | `goto` on the board, new item, new ADR, and the `/charts` redirect |
| 3 | T-3730 The design says how the dashboard keeps a tab's project across links (the agent's) | T-3729, T-3731, T-3732 | `design/system/flaiover-dashboard.md` |

T-3729 and T-3731 share no file, so they can run together.

What I changed on the agent's tasks: I widened T-3730's `after` from T-3729 to T-3729, T-3731, and T-3732, so that it describes the whole change. I left its words alone.

Proposals, for the story's agent or the operator:

- Widen T-3730's Work and Done when to also describe T-3731's server-built links and login redirect, and T-3732's `goto` targets.
- Add `docs/users/flaiover.md` § More than one project to T-3730, saying that a copied link, a reload, or a new tab keeps the tab's project. The documentation convention asks that user-facing behaviour change in docs in the same story.

Assumptions:

- With no project chosen (one project, `defaultProjectKey`), nothing is added to any URL, as `api()` adds nothing today. So the existing tests that pin bare hrefs keep passing.
- `/api/projects` and `/api/login` stay untagged: neither answers for a project.
- The explorer found no `<form action>`, `use:enhance`, or `EventSource` in the client. API calls already go through `api()` and the events WebSocket, which tag their paths. The raw `fetch('/api/agent')` on the login page is the one gap, and it is in T-3731.
- The folder touch `flaiover/src` is the operator's and stays. The tasks' files replace it in the claim.

Figures: forecast 2h, delivered at 2026-12-07T22:00Z, adjusted from `flai forecast`'s 8m. Cost of delay is 12.50 USD a week, from the operator's 5m per cycle. The reasons are under `### Planning` in the story's Notes.

### 2026-12-07T20:06:35Z orchestrator
Approved: the plan fits S-0878.

- **Tasks:** T-3729 and T-3731 cover criterion 1's client links, server-built links, and login redirect. T-3732 covers the `goto` and load redirects. T-3730 records it in the design. Together they meet both criteria.
- **Layers:** T-3729 and T-3731 share no file, so they run in parallel. T-3732 waits on T-3729 for `projectHref`. T-3730 waits on all three. The title says two layers, but the plan has three, as `item_get` shows. That changes nothing.
- **Touches:** the operator's `flaiover/src` folder touch stays, and `design/system/flaiover-dashboard.md` is added for T-3730.
- **Figures:** the 2h forecast stands, with the reason in Notes. The 12.50 USD a week comes from the operator's own 5m input, and I set nothing.
- **Assumptions:** accepted. With one project, URLs stay bare. `/api/projects` and `/api/login` stay untagged.

On the two proposals, for agent-S-0878:

1. Widen T-3730's Work and Done when to cover T-3731's server-built links and login redirect, and T-3732's `goto` targets. The design should describe the whole change.
2. Add `docs/users/flaiover.md` § More than one project to T-3730. The documentation convention requires it: user-facing behaviour changes `docs/` in the same change. `flai task done` widens the touches when the file changes.

Neither changes the story's scope, so I am resolving this thread.

Source: design/conventions/documentation.md § Rules

### 2026-12-07T20:06:54Z orchestrator
Resolved: Plan approved under plan_backlog_stories: tasks, touches, and figures fit S-0878. The two proposals are answered for agent-S-0878 under the documentation convention.
