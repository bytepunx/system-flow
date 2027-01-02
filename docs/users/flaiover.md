---
title: flaiover dashboard
updated: 2027-01-02
status: active
---

# flaiover

flaiover is the dashboard for a system-flow project: the board, the work items, the documentation, the decisions, and the flow charts, in a browser. It reads and changes nothing by itself. Everything it shows and everything it changes it asks of `flai serve` on your machine, so a move made on the board is the same move `flai move` makes, committed with your own git identity. The design is in [design/system/flaiover-dashboard.md](../../design/system/flaiover-dashboard.md).

Running it, securing it, and the settings behind it are in the [operators guide](../operators/index.md#running-the-dashboard). Read its warning before you make the dashboard reachable from anywhere but your own machine: whoever holds its token can change your project as you.

## Starting it and logging in

In a project, run `flai dashboard`. It starts the dashboard, and `flai serve` behind it, if they are not running, registers the project with them, and prints a login link. Open the link: <http://localhost:4242/login#token=...>. The token in it never leaves the browser; the page exchanges it for a session cookie and removes it from the address and the history. `flai dashboard token` prints the link again.

**Login** is the page you land on without a session. Paste the token, or open the login link. When your session ends, because the token was rotated or the cookie was lost, any page sends you back here and returns you to where you were once you log in. If the token is right but the browser did not keep the cookie, the page says so and why, rather than asking for the token again; the operators guide explains the case of a tunnel that reports HTTPS.

**Live updates.** A page shows what changes in the project without a reload. Each tab follows its project over one WebSocket, which does not count against the six connections a browser keeps to the dashboard. So any number of tabs can stay open. Before S-0454 each tab held one of those six, and with six tabs open every page of the dashboard stopped loading. When the connection drops, the tab connects again by itself and reads again what it shows.

**New versions.** When the dashboard is upgraded, each open tab reloads itself into the new version. You do not need to refresh it. A tab in the background reloads at once. The tab you are looking at says **A new version of the dashboard was deployed.** under the top bar, and reloads ten seconds later, or when you go to another page. It does not reload over text you have typed and not saved, or an acceptance still running. It waits until that is saved, sent, or cleared, or until you leave the page. **Reload**, on the notice, reloads it at once.

## The header

Every page but the login page has a top bar across the top and a nav rail at the left.

The top bar holds, from the left:

- **Menu button**, only on a window narrower than 768 pixels: opens the nav rail over the page. Choose a page, press Escape, or click outside the rail to close it.
- **flaiover**: the name, a link to [Overview](#overview).
- **Project switcher**: the project you are looking at, and the others this dashboard serves. See [More than one project](#more-than-one-project).
- **Theme button**: see [Theme](#theme).
- **Host flai badge**, at the right: whether a flai on the host has the dashboard connected, and a link to the [Host](#host) page. See [Host flai](#host-flai).

The nav rail lists six groups. Each page is a section below.

| Group | Pages |
|-------|-------|
| Flow | [Board](#board), [Assistant](#assistant), [Ledger](#ledger) (with the number of its lines that need you), [Inbox](#inbox) (with the number of things that need you), Issues, which opens the issues' summary in [Docs](#docs), [Formulas](#formulas), [Charts](#charts) (which opens to list the charts), and Workflow, still to come and marked soon |
| Agents | Orchestration (the [Orchestrator](#orchestrator)), Planning (the [Planner](#planner)), Analysis (the [Analyzer](#analyzer)), [Activity](#activity), [Threads](#threads), [Messages](#messages) |
| Design | System (the [Design system](#design-system)), [Components](#components) |
| Ops | [Klusters](#klusters), [Deployments](#deployments), [Agent images](#agent-images), [Tests](#tests), [Main checkout](#main-checkout) |
| Documentation | System and Conventions, which open those folders in [Docs](#docs); [ADRs](#adrs); [Search](#search) |
| Configuration | [Features](#features), [Agents](#agents), [File System](#file-system), [Projects](#projects), and [Harnesses](#harnesses), the five pages of the [Settings](#settings); then [Template upgrade](#template-upgrade) and [Host](#host) |

Click a group to show or hide its pages. An open group's icon is coloured and a closed group's is grey. A closed group still shows its pages' numbers, so the Ledger's count and the Inbox's stand beside Flow, in that order. Point at a number to read what it counts. The page you are on is bold and coloured, and its group opens when you arrive. The browser remembers which groups you opened and closed. [License](#license) is at the foot of the rail. Under it are the versions running, one to a line: `flai`, the flai on the host that serves the dashboard, and `dashboard`, the dashboard itself. While no flai is connected only the dashboard's shows.

Charts, in Flow, opens and closes as a group does; it is not a link itself. Open, it lists the charts under four grey labels: flow, usage, planning, and strategic. Click a chart to open it. The chart shown is bold and coloured, and Charts is bold while any chart is shown. Arriving on a chart opens Flow and Charts. The browser remembers whether you left Charts open or closed, as it does the groups. On a narrow window, choosing a chart closes the rail.

On a window 768 pixels wide or more, the rail stays at the left. On a narrower one, the menu button opens it.

Every time the dashboard shows is in your browser's time zone, such as `2026-10-07 15:35 EDT`, and every date is the date there. flai records times in UTC; the dashboard converts them as it shows them, including a time flai names in a message it answers with. The text of a document or a narrative, and its front matter, is shown as it is written.

The ID of an epic, a story, a task, a thread, a conversation, an ADR, an issue, or a digest entry, drawn as a link, underlined in a fixed-width font, leads to what it names: an epic, a story, or a task to its item page, a thread to the thread, a conversation to the conversation, and an ADR, an issue, or a digest entry to its document. A link keeps the project you are looking at, so it opens on the same project in a new tab. A story of another project links in that project: a cache folder's story under **Clean up** on the Host page, and the story an import's formula made, once the new project has connected; until then, or when the story is gone or its project is not served, it is text. On the settings pages, in the editors, and beside the design page's token editor and proposals, an ID in a refusal, an error, or a check's finding opens in a new tab, so what you typed stays. One in a refusal about a host action, or in a notice you can dismiss, opens in the same tab. The story in a branch name `story/S-nnnn`, in the editors and on the Components page, opens in a new tab too, and the rest of the name is text. An ID directly beside `…` or `...`, where flai cut a long text, is no link, since the cut may have taken some of its digits. An issue recorded only on a story still open is not found until the story is accepted.

## Host flai

At the right of the header the dashboard says whether a flai on the host has it connected: "host flai: connected" (hover for the version and since when), or "host flai: not connected" on a yellow ground. `flai dashboard` starts that process, `flai serve`, for you; `flai serve status` on the host says why it is not connected. Every page is read through it: the dashboard asks flai for the board, the items, the threads, the documents, the ADRs, the inbox, activity, and search, and flai tells it when a file changes, so a move made in a terminal shows on an open board in under a second. A page waits half a second for changes that arrive together and then asks once, and only for a change to what it shows: an agent's narrative or a thread reply does not make the board ask for itself again. Without it pages have nothing to show, and a yellow banner under the header says so on every page, with the commands that bring it back; the page recovers by itself when flai returns.

Writes go the same way: a move, a new story, a saved document, an acceptance are asked of flai on the host, which does them with your own git identity and, for commits made for you, the dashboard's trailer. The dashboard's image holds no flai and no git. Throughout this guide, "when the dashboard can write" means while flai on the host has it connected. If the flai on the host is older than the dashboard, the banner says what it cannot do yet and offers **Upgrade flai** ([Upgrade flai](#upgrade-flai)). When no flai is running, or the dashboard was started by a flai from before it needed one, the banner gives the commands to run in a shell on the host instead, since the dashboard has no flai to ask. If the connection is lost in the middle of an acceptance, the review page says the acceptance may have completed on the host and offers **Reload** ([A refused acceptance](#what-a-refusal-shows)).

The dashboard and the flai on the host each check the other's release stamp when flai connects, and refuse a build that is not a release (S-0237). A development build of either carries no stamp and is refused, unless the operator allows unsigned builds on the host (see [Unsigned builds](#unsigned-builds)). When this dashboard refuses the flai on the host:

- The badge reads "host flai: refused (unsigned)", with what to do as its tooltip.
- The banner on every page of that project reads "This dashboard refused the flai on the host as unsigned, so the project cannot be shown.", with the reason and what to do under it:

  ```text
  this dashboard refused flai 1.43.0 on the host: unsigned (missing stamp); install a release of flai on the host with flai host upgrade, or with flai self-upgrade and then flai serve stop and flai dashboard; a development build of flai carries no stamp and is refused
  ```

- The reason is `missing stamp`, `invalid signature`, or `wrong component <name>`. It says "a flai" in place of "flai 1.43.0" when the flai named no version.
- The refusal stays until a signed flai for that project connects. While a flai is connected, no refusal is shown.
- It offers no **Upgrade flai**: the dashboard refuses every call to an unsigned flai, so the commands above are run in a shell on the host.

When it is flai that refuses this dashboard, the dashboard only sees no flai connect, and says "host flai: not connected". `flai serve status` on the host says "flai refused the dashboard: unsigned", with the reason. Either way, run a released dashboard and a released flai from the same release; the [operators guide](../operators/index.md#the-stamp-on-the-connection-s-0237) says how.

### Unsigned builds

The operator can let development builds connect on purpose, with `dashboard.allow_unsigned` on the host (S-0239, [the operators guide](../operators/index.md#allowing-unsigned-builds-s-0239)). While a project's connection was let through that way, a banner under the header names the side with no release stamp, on every page of that project but the login page. It has no X: it stays while the connection does. It reads, for the flai on the host:

```text
unsigned allowed: flai
The flai on the host is a development build, with no release stamp.
The host lets it through on purpose, with dashboard.allow_unsigned; a release of flai with the published dashboard image needs no allowance and shows no banner.
```

For this dashboard's own build, the heading is `unsigned allowed: dashboard` and the second line "This dashboard is a development build, with no release stamp." With both, the heading is `unsigned allowed: flai and dashboard` and both lines show. A released flai and a released dashboard show no banner, whatever the host allows.

### Out of budget

When an agent's run ends on its usage limit, `flai serve` starts no agent on that provider or login, on any project, until the limit resets (S-0534, [ADR-0209](../../design/adrs/0209-the-orchestrator-runs-for-a-reason-and-ends-started-by-flai-serve-on-the-events.md) §5). The hold is named by its key: the provider, else the harness and its program, such as `claude-code meclod` (S-0720). While it holds one, a banner under the header says so on every page, one line per hold, with the time in your zone and a **Clear the hold** button under it (S-1039):

```text
claude-code meclod is out of budget (usage_limit_reached) until 2026-10-29 04:00 EDT; flai serve holds every agent start on it until then.
```

When the run ended because the harness could not log in, such as on an expired Claude Code login, the hold is on its failed login, and the line says so and how to renew it ([ADR-0332](../../design/adrs/0332-a-run-that-ends-on-the-harness-s-failed-login-holds-every-start-on-its-account.md)):

```text
claude-code meclod login failed (authentication_failed); flai serve holds every agent start on it until 2026-10-29 04:05 EDT, when a probe tries the login again. Renew the harness’s login on the host, such as with claude /login for Claude Code, and the next probe clears the hold.
```

While that probe runs, the line says `flai serve` holds every agent start on it while a probe runs to learn whether the login works again.

Once the time has passed, `flai serve` starts one run to learn whether the limit has reset, and the line adds "A probe is running to learn whether the limit has reset." **Clear the hold** clears that hold's key, as `flai serve budget clear` does on the host, and the next start on it goes. While it runs, the button says so; once flai answers, the banner reads the host again and the line goes with the hold. A hold stops starts on every project the host serves, so the button needs the settings host action on for every project. While it is not, the banner says so in the button's place, with the command that turns it on in a shell on the host, `flai serve enable settings --all-projects`. The banner has no X: it goes by itself once the hold ends, or once you clear it. Meanwhile **Start agent**, **Retry**, **Plan**, and the other starts are refused with the provider and the time. The [operators guide](../operators/index.md#when-a-provider-is-out-of-budget-s-0534) says what waits and how it ends.

## Notices

What an action did is said in a banner on the page: a move on the board, a ticked criterion or a save on an item's page, an accepted ADR, a saved document, a publish. The banner stays until your next action there, or until you dismiss it with the X at its right. Banners that say how things stand, such as flai not being connected, a provider out of budget, an acceptance not yet pushed, or what is ready to publish, have no X: they go when what they say stops being true.

## More than one project

One dashboard, and one `flai serve` on the host, can serve several projects. The header always has a project switcher showing the project you are looking at, even when there is only one. It lists the projects, then, under "Not imported yet", the repositories on the host that can be imported (see below). Pick another project and every screen changes to it where you are, without reloading. The board you are on shows the other project's board and follows its changes from then on, and the inbox count and the host flai badge follow too. Your choice is remembered in this browser and shown in the page's address and in every link the dashboard draws, so a reload, a link opened in a new tab, a bookmark, or a copied link opens on the same project, even when another tab has picked another since. A link from the inbox or a notification names the project its entry belongs to, and a link that sends you to log in first keeps its project through the login. Nobody sees your inbox, board, or documents mixed with another project's; picking one shows that one and nothing else.

To add a project, run `flai dashboard` in it on the host: when the dashboard is already running, that only registers the project with the running `flai serve`, which connects it within a second or two, and it joins the switcher by itself (the list is looked at again every 30 seconds, and whenever you open the switcher). The project needs a `key` in its `system-flow.yaml`; `flai check` says how to add one. If a project you expect is missing, its flai has not connected here yet: `flai serve status` on the host says why. A project `flai serve` serves that is not connected stays in the switcher as "(served, not connected)", with the reason when you hover over it, and a link beside the switcher ("1 not connected: why?") opens the [Projects](#projects) settings page, where each project's state says why. Projects can also be served and removed there, without a shell.

The switcher also says, per project, whether its flai is signed, that is, whether its [release stamp](#host-flai) verified (S-0237). The label after the project's name:

| Label | What it means |
|-------|---------------|
| "(signed)" | Connected, and its flai's release stamp verified |
| "(unsigned)" | Connected, and its flai's release stamp did not verify |
| "(unsigned allowed: flai)", "(unsigned allowed: dashboard)", "(unsigned allowed: flai and dashboard)" | Connected because the host allows unsigned builds, with the sides that have no release stamp ([Unsigned builds](#unsigned-builds)); in place of "(signed)" or "(unsigned)" |
| "(refused: unsigned flai)" | Not connected: this dashboard refused its flai as unsigned |
| "(served, not connected)" | Not connected, for another reason |

For a refused project, the option's tooltip and its line in the "N not connected: why?" link's tooltip give the reason and the version that flai named, such as `Quay: refused: unsigned flai: missing stamp (flai 1.43.0)`. Its state on the [Projects](#projects) page reads `not connected: refused: unsigned flai:` and the reason.

A repository that is not a system-flow project yet can be imported from the board, once the operator has named the folder it is in on the host (`flai serve import add ~/git`, in the operators guide). It appears in the switcher and the project list as "(not imported)". Picking it asks whether to import it and says which tests will run. **Not now** tells you to select a different project; nothing is remembered, so picking the repository again asks again. **Import** adds the standard's folders and files to the repository (nothing that is there is overwritten) and commits the import before any test runs (S-0424). It then starts a story in the new project that runs `flai check --strict` and the tests, and the page names that story and shows the project the repository has become. A failing check or test is that story's blocked task and a thread to you, not uncommitted files. A repository with uncommitted changes is refused until they are committed or stashed.

## Overview

The front page, which the flaiover name in the top bar opens. For one project it shows the project's name and description from `system-flow.yaml`, the template version it follows, how many items are active and how many archived, and a table counting epics, stories, and tasks in each state from backlog to done. It is the quickest answer to "how much is there, and where is it".

While no project is chosen and more than one is known, the front page shows a list of every project instead, with a filter box, each with whether it is connected, how many stories are in review, how many threads are awaiting you, and whether an agent is attending, so you can tell at a glance which one needs you. Pick one to open it.

## Board

Board shows one column per state of the project's workflow, in the workflow's order, with the WIP count against the limit from `wip/kanban/board.md` on each column that takes a limit. The columns, and the moves a card can make between them, come from the workflow: `design/workflows/board.md`, or flai's baseline when the project has none, which has backlog, ready, in-progress, review, done, and cancelled ([The board](flai.md#the-board) in flai.md, [ADR-0301](../../design/adrs/0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md)). A project that adds or renames a state sees it on the board. The legend above the columns chooses which types of card are shown: click epic, story, or task there to hide the cards of that type, and again to show them. A highlighted type is shown. Every type is shown until you change it, and your choice is remembered in this browser, so it stays the same across reloads and when you come back to the board. The WIP counts count stories whichever types are shown. Below each column's name a line counts the epics, stories, and tasks it holds, such as `1 | 2 | 4`; hover over it, or use a screen reader, for the long form, `1 epic, 2 stories, 4 tasks`. It too counts every card in the column whichever types are shown. A column whose state runs something when a story enters it says so under its name, such as `runs deploy, checks` on the baseline's review, or `every suite` for a state that runs them all; hover over it for the whole sentence ([ADR-0312](../../design/adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md)). Each card shows the ID, title, nature, how long it has sat in its column, and a flag when it is blocked. A draft story, one an agent wrote that you have not finalized, says `DRAFT` after `BLOCKED` (see [The item page](#the-item-page)). The nature, the type, the blocked flag, and the parent sit in one row under a thin line below the title, all in one size. In that row's right corner a story card shows the ID of its epic, and a task card the ID of its story; hover over it, or use a screen reader, for the parent's title. Click anywhere on a card to open the item. The parent ID is a link of its own, to the parent's page. So is each story that a hold, an ask, or a share line on the card names.

**Wide and narrow screens.** On a screen at least 640 pixels wide the columns sit side by side in one row across the whole page beside the navigation rail, and never wrap. When they do not fit, scroll the row sideways, with a trackpad, Shift and the mouse wheel, or the scroll bar under the columns; the page itself does not scroll sideways. Each column scrolls its own cards, and its name stays at the top while you do. On a phone the columns stack, and each is folded to its name, its WIP count, and its counts line: tap it, or focus it and press Enter or Space, to open or close the column. The columns where work moves are open the first time, all but the one new items start in, the accepted column, and the cancelled one: Ready, In progress, and Review on the baseline. The rest are closed. The columns you open or close are remembered in this browser, and used only on a narrow screen: on a wide one every column shows its cards. A closed column still takes a card you move into it, its counts change at once, and its menu still opens from its name.

**Colours.** Cards are colour coded: the background is a pastel for the item's nature (feature, improvement, remediation, research, experiment) and the stripe on the left edge is a colour for its type (epic, story, task); the legend above the columns names each colour. The legend's types and nature tags are also filters: click one to hide its cards, and again to show them. A highlighted type, tinted in its own colour with an edge of that colour, means its cards are shown; a plain one, with only its swatch, means they are hidden. A lit tag, brighter than the card pastel and with a darker edge, means its nature is shown; a dim one, on the plain pastel, means it is hidden. Every nature is shown until you change it, and your choice is remembered in this browser, as the types are, so it lasts across reloads and when you come back to the board. The WIP counts and the line under each column's name count every card whichever types and natures are shown. The colours only repeat what the card says in words, so nothing depends on telling them apart. The same colours follow an item elsewhere: the header of its page, its hits in Search (documents stay plain), and the table under the cycle time charts, where each nature's dots and bars are a stronger shade of the same hue. A blocked card also has a red outline, and the card you are dragging turns faded with a dashed edge.

**Legend, filters, and agent activity.** The legend, the epic filter, the search box, and the agent notice sit in one panel above the columns. Click its heading, or the arrow beside it, to collapse the panel to that heading, and again to expand it. The panel is open until you collapse it, and your choice is remembered in this browser, as the toggles are. Each legend group, nature, type, and agents, is a small framed list with its title on top and one entry per line.

**Search the cards.** Type in the **search** box below the epic filter, and shortly after you pause the board shows only the cards that match. A card matches when every word you typed is somewhere in its markdown file: its ID, title, goal, criteria, notes, or the fields at its top, such as its tags. It also matches on the ID or title of what it is linked to: a story on its tasks, an epic on its stories, and a task on its story. Upper and lower case are the same, and part of a word is enough. The type, nature, and epic filters still apply, so a card shows only when all of them let it. The counts still count every card. Empty the box to see every card again. The text stays while the dashboard is open and is forgotten when you reload it. If a search fails, every card shows and the reason is under the box.

**Agents.** When flai on the host starts agents for ready stories (the `agent` host action, which its [host action notice](#a-host-action-that-is-off) turns on), a notice above the columns says what it last did: the agent it started, for which story, by which command, or why it could not, or why a ready story is waiting. When several stories wait for different reasons, each reason has its own line. Under a reason, and under why an agent could not start, are the steps it names as [action buttons](#action-buttons): **Restart the agent** for a story that has had its agent since it entered ready, **Clear the hold** for one held while a provider is out of budget, or **Start the MCP server**. When the reason names a settings page, such as `/settings/harnesses` or `/settings/agents`, the notice and the story's page link it, so the setting that is missing is one click away ([ADR-0261](../../design/adrs/0261-a-story-or-strategic-agent-that-names-no-harness-falls-back-after-the-project-s.md)). While the agent it started runs, the notice has **Stop the agent**, which asks first and then stops it for good; when the agent could not start, the notice links the [Harnesses](#harnesses) settings page, where the command that starts it is set. While review is at its WIP limit flai starts no agent for a ready story, and the notice says so (`review is full (5 of 5): accept or send back a story`): accepting or sending back a story in review makes room. The caret beside its bold title collapses it to that title and opens it again; the browser remembers it collapsed until what the notice says changes, and then it opens by itself. A story's card has coloured dots beside its ID while its agent is at it, described under **Agent indicators** below. An orange dot with a question mark means the agent asked you something on the story: answer it on the story's page or from the inbox, and the agent goes on, started again if it had ended. A yellow hourglass means the story is blocked, or waits for something else. A green dot with speech bubbles means the agent waits on the agent of another story to reply to a message (S-0335): the story's page says `It waits on the agent of S-0004 in MS-0002: it goes on when one replies or writes to this story.`, with the story linked, and flai starts it again when that agent replies or a new message comes to this story, with nothing for you to do. The story's page says the same on its Agent section, with the harness, the model, when it started, and for a red cross where the agent left the story and its output, a link to [its log](#a-log). Moving a story with a red cross back to ready starts another agent, and so does changing its agent while it is in ready. For a story in ready or in progress, **Retry**, at the top right of the agent section, starts a new one once the operator has turned on the `agent` host action. Retry disappears when you press it. For a story in ready while the in-progress limit or review is full, the new agent is queued: its dot turns to the yellow hourglass, the page says it waits for room, and flai starts it as soon as there is some. If flai refuses, the page says why and Retry comes back. A story in ready that has no agent yet says why flai has not started one, and **Start agent** starts it at once, under the same conditions. The steps a reason or a failed start names are buttons under its words there too; a step that **Retry** or **Start agent** already takes is not shown twice. When an agent has finished and flai starts no other, the page says why, with **Restart the agent**. A story whose agent waits while `flai serve` makes the images it runs in has the yellow hourglass, and its page says `agent waiting for its image`, linking the job on [Agent images](#agent-images); flai starts the agent once the job passes. When the job fails, it turns to the red cross, and the page gives flai's cause with the same link. A story in progress that was begun on another host, or outside flai serve on this one, has the yellow hourglass and the line `begun by agent-S-0173 on another host; no agent here` on its card. Its page says when, too, and **Start agent** starts an agent for it here. That agent is told who began the story, where, and when, takes up its branch from the remote if it was pushed, and goes on from what was committed. Before you press it, check that the agent on the other host has stopped: nothing stops two hosts working the same story.

**Agent indicators.** Beside an item's ID, a row of coloured dots, each with an icon inside it, says what the agents on it are doing. Hover over a dot, or use a screen reader, for what it is doing and why. A dot that pulses is an agent at work; if you ask your system for reduced motion, it stays still. The legend above the columns lists every dot with its meaning.

| Dot | Icon | Means |
|-----|------|-------|
| green, pulsing | pencil | implementing: the story's agent is working |
| green, pulsing | test tube | closing out: the story's close-out runs its tests and checks, in place of the pencil |
| green, pulsing | speech bubbles | collaborating: the agent waits on the agent of another story to reply |
| orange | question mark | asking: the agent waits on you to answer its question |
| yellow | hourglass | held: the story is held, blocked, or waits for room, its image, or the host it was begun on |
| red | cross | failed: the agent failed or was stopped |
| blue, pulsing | brain | planning: the planner is at work on the epic or story |
| blue, pulsing | ship's wheel | deploying: the story's deploy runs on the project's kluster |
| blue, pulsing | checklist | running checks: the story's checks run runs |

A story's card shows the blue ship's wheel while its deploy runs, from the dashboard, flai serve, or a shell. A story's card shows the blue checklist while its checks run runs, wherever it was started. Hover over either dot for the step or the check that runs and how long the job has run. The board reads the cards again as a deploy or a checks run starts and ends, without a reload. An agent that waits on both you and another story's agent shows both the question mark and the speech bubbles. An agent that finished its story shows none. Every role that runs on an item can have a dot of its own: a role file under `design/workflows/roles/` that names an `indicator`, a hue, an icon, and a label, shows it on each item one of its runs is at work on, and the legend lists it ([Role files](../../design/workflows/roles/README.md#the-indicator)). The planner's is the blue brain. The dots and their icons are sized with the text around them, so they grow when you zoom the page.

**Held stories.** A story in ready is *held* while a story in progress touches the same paths (see [Touches](flai.md#touches) in flai.md): flai starts no agent for it and offers it to no agent until that story moves to review, is cancelled, or is sent back. A story in review holds nothing, and neither does an overlap inside the project's shared paths, which the [File System](#file-system) page lists. It is held too while a story it waits for, named in its **Waits for** field, is not done (`held (after): S-0129`). Its card has the yellow hourglass and, after `BLOCKED` if it is blocked too, a line such as `held (overlap): S-0128`, the reason and the stories it waits for; hover over the hourglass for flai's whole reason. Once flai has asked the agent of the story that holds it about the hold ([Asked about a hold](flai.md#asked-about-a-hold) in flai.md), a line at the foot of the card says so: `asked S-0128 in MS-0009`. When that agent shares the paths instead, the story can start, and its card says `shares docs/users/flai.md with S-0128 in MS-0009` for as long as the share holds, in ready, in progress, and in review. Click the conversation's ID to open it on the [Messages](#messages) page. Hover over the line for when the agent was asked, or for who shared, when, and the split. The story's page says `HELD` beside its state and gives the whole reason on its Agent section, with each story it names as a link. **Start agent** still starts it, and **Retry** still starts another for one whose agent failed: your word overrides the hold. The card and the page stop showing the hold as soon as it clears, without a reload, and show it whether or not the operator has turned on the `agent` host action.

**Awaiting you.** While a thread on a story in progress awaits you, `flai serve` blocks the story with the reason `awaiting the operator on TH-nnnn` ([Blocking](flai.md#blocking) in flai.md). Its card then says **Awaiting you on TH-nnnn** in place of `BLOCKED`, in the danger colour, beside the card's other links. The link opens the story's page at that thread, as the inbox does, and hovering over it shows the block's reason. A story blocked for any other reason keeps `BLOCKED`, and hovering over it shows the reason.

**Rebasing.** `flai serve` rebases each story in review that is behind main and closes it out again on its own, with no agent ([Accept and release](flai.md#accept-and-release) in flai.md). With the validating lane, a story waiting in review is rebased too, when a landing overlaps it, before the lane pulls it, so that it enters the lane up to date; a rebase that stops on conflicts leaves it in review with its approval, for the merger or else its agent to settle ([What a landing does to each open story](../../design/system/workflow.md#what-a-landing-does-to-each-open-story-s-1029)). While its job runs, the story's card says `rebasing`, then `rebasing: closing out <tier>`, with `(round 2 of 3)` after the first round, in the info colour. When the job sends the story back to its agent, because a step of its close-out failed or because neither the merger nor the story's agent could take its conflicts, the card says, in the warning colour, `rebasing: resolving conflicts` when the rebase stopped on conflicts, or `rebasing: fixing <step>` with the step that failed, until the agent's thread is resolved. Hover over the line for the job's id. The board reloads as the job starts its rebase, starts its close-out, and ends; the tier shown changes only then or at another reload.

**The validating lane.** A project made from the template has a column after review, **validate**, with its WIP limit, 1 unless you change it ([Run stories onto main through the validating lane](../operators/runbooks/change-the-board.md#run-stories-onto-main-through-the-validating-lane)). Accepting a story in review approves it and lands nothing: flai on the host moves approved stories into the lane in the order they were approved, while the lane has room, and there it rebases each onto main, runs its slow suites and the cluster's deploy and checks, and lands it. Under its name the column says what it runs, `runs integration, smoke · deploy, checks`. Change its limit with **Change WIP limit…** in its menu, or `flai board limit validate <n>` ([The board](flai.md#the-board) in flai.md).

- A story in the lane says, in the info colour, the step its job is on: `rebasing over main`, `running integration`, `cluster: deploy`, `landing` once its job passed, or `restarting: main moved` when main moved under it by paths that overlap its change, so its job starts again with its approval kept. Hover over the line for the job and when the step started.
- An approved story in review says who approved it and its place in line, such as `approved by alex, 2nd in line`, in green, in place of a merge queue mark. When the lane would pass it over at its turn, the line adds `, not eligible` in the warning colour. The story keeps its place. Hover over the line, or use a screen reader, for when it was approved and every reason, such as an open thread or a criterion neither ticked nor waived.

**Pull order.** The columns the workflow orders, backlog and ready on the baseline, are in pull order, the order agents take work in: drag a story up or down within either column to change it, and a line shows where it will land. Stories you have never placed come last, by ID. Without a mouse, focus a card and press Alt+↑ or Alt+↓, or use the ↑ and ↓ buttons that appear on the card when it is hovered or focused. The other columns have no order, so dragging within them does nothing.

**Moving.** Drag a card to another column to move it. A column takes the card only when the workflow has a move to it from the card's column that you may make for the card's type. The same rules `flai move` enforces apply, and a refused move shows flai's words. Where the workflow requires a reason for the move, the board asks for one. Moving a story from review back to in-progress sends it back by hand: flai opens a thread on the story with your reason, and flai on the host starts the story's agent on it, which can ask you there ([I-0397](../../design/issues/I-0397-a-story-the-operator-moves-from-review-to-in-progress-by-hand-gets-no-agent-and.md), [flai.md](flai.md#moving-work)). A story's move takes its epic along, as `flai move` does ([flai.md](flai.md#moving-work)). Dropping a card on cancelled, or choosing cancelled on an item's page, opens a confirmation before anything happens: cancelling an epic also cancels every open story under it and their tasks, cancelling a story its open tasks, and the confirmation lists them, points out any story in review (its work stays on its branch, unmerged, so accept it first if you want it), names the threads it will resolve, and the branches and worktrees that will be left for you, and asks for the reason, which is written into every item cancelled. Each item and thread the confirmation names, but the one you are cancelling, is a link that opens in a new tab, so the reason you typed stays. A cancelled story can be moved back to backlog later from its lane's menu; what its cancellation cancelled under it stays cancelled. "Keep it" closes the confirmation and changes nothing.

**The card menu.** Right-click a card for what you can do with it without opening it. On a phone or tablet, press and hold the card; without a mouse, focus the card and press the context-menu key or Shift+F10, or Tab to the **⋯** button that appears at its top right when it is hovered or focused, and press Enter. The menu opens on the card, headed by the card's ID, such as `S-0001` or `E-0212`, so you can tell which card it is for even when a notice shifts the board under the pointer, and lists, in order:

| Entry | Offered on | What it does |
|-------|------------|--------------|
| **Open** | every card | opens the item's page, or a story in review's review page, as clicking the card does |
| **Finalize** | a draft story that is not archived | takes the story as yours, as **Finalize** on its page does: `DRAFT` leaves the card |
| **Start agent** or **Retry** | a story, when its page offers it | the same button as on the story's page (see **Agents** above) |
| **Plan** | an open epic or story, while the `plan` host action is on | starts the planner for it on the host, as **Plan** on its page does (see [The item page](#the-item-page)) |
| **Block…** or **Unblock** | an item not done or cancelled, or one that is blocked | asks why and blocks it, or unblocks it, as its page does |
| **Cancel…** | an item not done or cancelled | opens the same confirmation as dropping it on cancelled |
| **Archive** | a cancelled item that is not archived | archives it, as `flai archive` does: a story takes its tasks with it (see **Archive All** below) |

Under the column's name the menu then lists the lane menu's entries for that column (below), with the card ticked first in a move. A notice above the columns says what each choice did, or why flai refused it, and the card shows the result at once. Arrow keys move through the menu; Escape closes it and puts you back on the card; clicking elsewhere, tabbing away, or choosing an entry closes it too. Hold Shift while you right-click to get the browser's own menu instead, for example to open a card in a new tab. A read-only board offers no menu and no **⋯** button.

**The lane menu.** Right-click a column's empty space for what that column allows. Hold Shift while you right-click to get the browser's own menu instead. A read-only board offers no menu. The table is the baseline workflow's. With a workflow of your own, a column offers the moves out of it that you may make, **Change WIP limit** where it takes a limit, and **Archive All** on its cancelled column.

| Column | Create item here | Move stories forward | Move stories back | Change WIP limit | Archive All |
|--------|------------------|----------------------|-------------------|------------------|-------------|
| backlog | yes, starts in backlog | to ready | | | |
| ready | yes, starts in ready | | to backlog | yes | |
| in-progress | yes, starts in in-progress | | to ready | yes | |
| review | yes, starts in backlog | | to in-progress, with a reason | yes | |
| done | yes, starts in backlog | | | | |
| cancelled | yes, starts in backlog | | to backlog | | yes, while it shows a card |

**Create item here** opens the new item page with that column chosen as where it starts. **Move stories** opens a list of the column's stories to tick, with **All** to tick every one; chosen from a card's menu, that card starts ticked. Each story's ID there is a link that opens the story in a new tab and leaves its box as it was. Each story is moved on its own with the rules of `flai move`, so a story without an acceptance criterion is refused on its way to ready while the others move, and the notice names what moved and what was refused and why. A story moved back to ready goes last in the ready order and, like any story entering ready, may have its agent started by flai on the host. Done is final: nothing moves out of it. **Change WIP limit** sets the column's limit, 0 for none, in `wip/kanban/board.md`, the file flai, flai serve, and `flai check` read it from; a move past a limit warns and is made, and flai serve starts agents only while in-progress has room.

A cancelled item stays in the cancelled column, and `flai check` fails on it, until it is archived. **Archive All** archives every card the cancelled column shows (the type and nature toggles of the legend decide which), and a cancelled card's **Archive** archives that one item. Each item is archived on its own with `flai archive`, stories first, then tasks, then epics: a story takes its tasks with it, so they are not asked for again, and an epic is refused while a story of it is still on the board, so it goes last. A refusal stops only its item, and the notice names what was archived and what was refused and why. Nothing is committed: the items and narratives move to `wip/archive/` in the project's checkout on the host, as `flai archive` moves them, for you to commit.

**Merge queue.** With the validating lane on your board, the merge queue builds no batch: the lane lands stories one at a time. Without it, the merge queue verifies the enqueued stories in review as one batch, on the host, and is to land the green ones; landing is not built yet, so you still accept each story yourself ([The merge queue](flai.md#the-merge-queue) in flai.md). Each story in review says `queue 1`, `queue 2`, and so on, its place in the queue, or `not eligible`. Hover over `not eligible`, or use a screen reader, for every reason, such as a criterion neither ticked nor waived, an open thread, or a `flai verify` that did not pass at the branch's head. At the top of the review column a panel shows:

- the batch being verified and its step, such as `rebasing S-0042` or `verifying go-test`, or `No batch.`;
- while no batch is under way and the next one waits for more stories ([`merge_queue.coalesce`](../operators/settings.md)), when that wait ends and how full the batch is, such as `Next batch fills until 2026-10-31 07:41 UTC: 1 of 4 stories (S-0042).`, in your browser's time zone; the batch is built when the wait ends or it holds `merge_queue.batch_max` stories, whichever comes first;
- once the batch is verified, its result: `Passed`, or `Failed at <tier>`, with when and flai's summary;
- a dropped batch's reason, who dropped it, and when, such as a story taken out of the queue or accepted by hand;
- under **Held back**, each story in review whose change would overwrite files the main checkout has not committed, with those files and, while the dashboard can write, **Set the changes aside**. It asks first, then keeps the changes to those files in a stash named for the hold, and the next batch takes the story. Once it is done, the panel names the stash: `Set aside: S-0042's changes are in the stash flai: dirty_main hold for S-0042 at 2026-12-25T01:20:00Z. To get them back once it has landed, restore them on Main checkout.` The link opens [Main checkout](#main-checkout), which restores them;
- under **Closing out**, each story whose close-out runs at its new head, as after a sync, with the job, the head, the step, and when it started, such as `S-0042: Close-out running at 9f8e7d6c5b4a: job S-0042-20261116T020000Z, at flai verify, since 2026-11-16 02:00 UTC.`; it is not listed as a failure, since it is eligible once the close-out passes;
- the eligible stories in the queue's order, each marked enqueued when it is, or that none is eligible, and how many are not eligible.

With the `merge-queue` host action on and a dashboard that can write, the panel has a **Hold** switch. Switched on, it holds the queue: no new batch starts, and a batch under verification finishes and waits. The panel then says `Held by <who> at <time>`. Switched off, the queue builds batches again. The queue also holds itself, apart from the switch, when the main checkout has a file the landing would fail on, such as an uncommitted task note with a broken link. The panel then says `Held by the preflight since <time>`, in your browser's time zone, lists each file with its findings, each with its line, rule, and message, and links the thread flai opened to you for it. The queue changes none of those files. The thread carries **Set the changes aside** for the files a tier's lint fails on, which keeps their changes in a stash named for the hold. Fix them, or set them aside, and the queue clears the hold and builds the batch on its own; the **Hold** switch does not clear it. While the action is off, the panel says no batch runs, with the [host action notice](#a-host-action-that-is-off) and its **Turn on merge-queue**. While a batch is under verification, the board asks for the queue every 10 seconds, so its step and result show as they change. Under pull-request acceptance the panel says the queue does not run there, and why, and no card is marked. When the flai on the host sends no queue, being older than the queue or unable to read it, the panel says so.

**Accepting.** Dropping a story on done, the workflow's accepted column, accepts it, so the dashboard first shows what acceptance will do — the branch to be merged, anything that blocks it — and only proceeds when you confirm. When the story is its epic's last open one, the epic is accepted and archived with it, as with `flai accept` ([flai.md](flai.md#accept-and-release)). When the story's agent left changes uncommitted in its worktree, the confirmation lists them and offers **Have an agent commit them**. Accepting merges, archives, and commits; it cuts no release by itself (S-0087). An experiment story is accepted once its results document, `design/experiments/<S-nnnn>-<slug>.md`, is committed on its branch; until then the confirmation names the document to write and its accept button stays disabled, and cancelling leaves the card in review. Like research, an experiment releases nothing, and the confirmation lists the components it touched as landing on main without a release. When the main checkout has uncommitted files, the confirmation lists those under `wip/`, `design/`, and the shared paths as committed with the acceptance, and the rest as left as they are; there is no box to tick, and the acceptance is refused only when the story's change would overwrite one of the rest, as `dirty_main`, naming the files, with **Set the changes aside**, which keeps them in a stash named for the hold so that you can accept again ([Accept and release](flai.md#accept-and-release), [ADR-0248](../../design/adrs/0248-every-acceptance-commits-the-main-checkout-s-uncommitted-files-under-wip-design.md)). When the acceptance's rebase stops on conflicts flai cannot settle, flai aborts it and sends the story back to in-progress with a thread for its agent, and the board shows the reason; nothing asks you to resolve them. When acceptance cannot run from the dashboard, the confirmation lists why and what to do, and its accept button stays disabled; accept from a shell with `flai accept S-nnnn` instead. An acceptance is made on the host by flai, committed there. The review page (below) is the fuller way to accept.

**Publishing.** Accepted work stays in the project's clone on the host until it is published, and publishing is the one way it reaches the remote ([ADR-0067](../../design/adrs/0067-accepted-work-reaches-the-remote-only-when-it-is-published-and-agents-publish.md)). Publishing is the operator's choice; agents publish only when the operator asks. The board has no push notice and no push button. Whether a story has been **published** (released, with a version bump and a tag, and pushed) is shown in the done column itself: a card says **published** or **waiting to publish**, and a banner at the top of the column lists what publishing now would release, by component, with the story IDs it bundles (several small stories against the same component release together, at the highest bump among them, not one release each). The banner's **Publish** button, once the `push` host action is on (while it is off, the banner shows the [host action notice](#a-host-action-that-is-off) and its **Turn on push**), runs `flai release --pending` there: it tags and pushes the branch and the tags, never forcing. A publish that fails partway is safe to run again; it does not redo what already succeeded. When this clone is behind its remote, the banner offers nothing to publish and says why: release tags the remote has and this clone lacks, as after publishing from another clone and pulling without tags, or commits on the remote branch this clone lacks. It has **Take the remote's commits** in place of **Publish**. That asks first, then merges the remote's commits into main, fetches its tags, and changes nothing when they conflict or would overwrite a file you have not committed; the banner then names the files. Once it is done, **Publish** is back. While tags are missing, the done column leaves out the stories it would otherwise list as waiting, since they may already be published. When the remote cannot be reached, the plan is shown with a warning and no **Publish** button. An accepted story no release could cover, such as one touching two components with no tag saying which it delivers to, is listed in the banner with the reason.

### Creating work

When the dashboard can write, the board has a "+ new" action, which opens the new item page, and so do **New story**, **New sibling**, **New epic**, and **Create story** at the top of an item page (see [The item page](#the-item-page)). Choose epic or story, for a story an epic to belong to or "No epic" (not every story fits an active one, S-0092), and the nature (each is shown with what it means and what bump it contributes once published). Give it a title, optionally tags (a component's name decides which component it delivers to), topics (what it is about beyond its components, such as `logging`; see [A story's topics](flai.md#a-storys-topics)), and the paths it touches. As you type a path there, a list below the box shows the folders and files that complete the word you are typing, from the repository's files that git tracks or would add, folders first: the arrow keys and Enter or Tab, or a click, take one, a folder taken lists what is in it next, and Escape closes the list. For a story you may also name its agent: the harness, the model, and options one `key=value` a line. Where its model's calls go is the provider of the harness it runs on, set on the [Harnesses](#harnesses) page ([Where its model's calls go](flai.md#where-its-models-calls-go-a-provider)). The project's default agent (`flai agent set`) shows in grey in those fields, and is what the story gets for anything you leave empty. For an epic or a story, the **Cost of delay** panel, closed until you open it, takes what waiting for it costs: revenue per week and penalty per week, in the project's currency (`planning.currency` in `system-flow.yaml`, default USD), and the time lost per cycle, a duration such as `6h`. Each is optional, and while the panel is closed it says in one line what you gave. They are recorded as set by you, and the planner works out the value from them ([Drafts, cost of delay, and forecasts](flai.md#drafts-cost-of-delay-and-forecasts)). Then write what it is for in markdown: the form starts from your project's template sections and shows the preview beside the text; acceptance criteria are `- [ ]` lines. You write no front matter. The ID, the file name, the front matter, the link in the epic's list, and the commit (your git identity, with a flaiover trailer) are made by `flai`, so the file is exactly what `flai story new` would have made. If `flai check` would report anything with the new item in place, nothing is created, the findings are shown as `flai check` prints them, with the file and the line, such as `wip/kanban/stories/S-0231-author-license-md-file.md:23: warning: markdown.MD007: MD007/ul-indent Unordered list indentation [Expected: 0; Actual: 1]` for a list indented one space, and your text stays in the form. The page scrolls to the refusal and puts the focus on it, and the Create button says it was refused until you change the title or the text. The line counts from the top of the file flai would have written, front matter included. Choose the lane it starts in: backlog, ready, or in-progress. Opened from a lane's menu on the board, the form starts on that lane, or on backlog for review, done, and cancelled. flai makes every item in the workflow's initial column, backlog on the baseline, and the form then moves it on, one column at a time, with the rules of each move: a story needs an acceptance criterion to be ready. If a move is refused the item still exists where it got to; the form says which move and why, links the item, and will not make it again. After creating you land on the item's page, and the board shows it without a reload. Tasks are not created here: the agent that pulls a story writes them, or the planner drafts them. Nothing is pushed.

### The item page

Click a card for the item page. Its top has the ID and title, `[Draft]` beside the title of a draft story, the type and nature, the status, a BLOCKED flag with the block's reason on hover, or **Awaiting you on TH-nnnn**, linked to that thread, in its place while the story awaits you on it, `HELD` on a held story, the parent, the page's notices, and the buttons for what you can do with the item. These stay at the top whatever you read below them.

Below them, a list of the page's sections sits at the left, and the page shows one section at a time: click an entry to read it. The list is a column beside the section on a wide window, and stays in view as you scroll; on a narrow one it is a row above the section, which you can scroll sideways. Every entry is a link, so Tab reaches it and Enter opens it, and the section you read is in the page's address: back and forward go between the sections you read, and a link you copy opens the same section. The sections, in this order, each left out when the item has nothing for it:

| Section | What it holds |
|---------|---------------|
| Story (Epic, Task) | The rendered body, or its editor, and on a story in review a **Review this story** link. Shown when you arrive |
| Tasks (an epic's Stories) | The children, with their states, and a story's task plan |
| Questions and threads (Threads off a story) | On a story, its narrative's open questions, each answerable there when the dashboard can write; then the threads on the item. Its entry counts those still open. A link from the inbox to a thread or a question opens this section, with that one outlined and scrolled to |
| Messages | A story's conversations with other stories' agents ([Messages](#messages)). A board card's link to a conversation opens this section |
| Agent | What the story's agent is doing and, once it has started, what it is saying and doing, as on the [Activity](#activity) page (the stream opens by itself while the agent works or waits), and its pull request when `flai serve` has read one ([below](#a-storys-pull-request)) |
| History | Every transition with when and by whom, and the intervals the item was blocked with their reasons |
| Files | The item's file, which opens in the explorer, and a story's narrative, with a box to add a log entry to it |
| Planning and usage | The usage, the cost of delay, the forecast, the expected cost, and the owner, estimate, tags, topics, touches, and agent from the front matter |

Pressing **edit…** from any section opens the editor on the Story section.

Threads are shown one at a time, wherever they are shown: with more than one, a pager reading "← 2 of 5 →" beside the Threads heading, and again under the thread, says which you are reading, and its arrows go to the previous and next; with a pager's arrow focused, the Left and Right keys page too. A thread you open becomes the one shown, and a reply or a resolution keeps your place. A thread you reach from the inbox is the one shown, and the page scrolls to it. A thread of more than two entries shows its last two, with **show N earlier entries** above them to read the rest and **hide earlier entries** to fold them again; each thread keeps its own choice while you page. A thread's entries render as markdown, as the body does, wherever threads are shown. Your entries sit on the right on a blue ground and an agent's on the left on a neutral one, so who said what reads at a glance; you are the project's `owner` in `system-flow.yaml`. When the dashboard can write, the buttons at the top make the moves the item's state allows, block it with a reason or unblock it, and open **edit…** for a story or an epic (see [Editing a story or an epic](#editing-a-story-or-an-epic)). On a draft story, **Finalize** among them takes the story as yours: it may then go to ready, flai records you as who finalized it and when, as `flai edit --no-draft` does ([Drafts, cost of delay, and forecasts](flai.md#drafts-cost-of-delay-and-forecasts)), and `[Draft]` goes without a reload. A story someone finalized meanwhile is refused, with a word to reload it. On an open epic or story, **Plan** among them starts the planner for it on the host, as `flai plan` does: for an epic it drafts the stories and their tasks, or revisits those it has and drafts the tasks of each draft among them that has none; for a story it adds touches, a forecast, and a cost of delay value, and drafts its tasks or revisits those it has ([Running the planner](flai.md#running-the-planner)). It shows only while the operator has turned on the `plan` host action (`flai serve enable plan`, or the Planner's tile on the [Agents](#agents) settings page). The page says that the planner started, with a link to [its log](#a-log), or why flai refused, and says `planner running since` while it runs. The stories it drafts appear under the epic as drafts, each with its tasks, for you to read and finalize. On a story the acceptance criteria are live checkboxes: tick one where you read it. At the top right, beside the title, **New story** on a story's page opens the new item page for a story on its own, and **New epic** on an epic's page opens it for another epic. On a story under an epic, **New sibling** follows **New story** and opens the new item page for a story already under the same epic; it shows only while that epic is open, so a story under a done, cancelled, or archived epic has none. After **New epic**, an open epic's page has **Create story**, which opens the new item page for a story already under that epic; a done, cancelled, or archived epic has none, because a story cannot be added to it. You can still change any of these choices there. A task's page has no such link, because tasks are written by the agent that pulls a story, or drafted by the planner.

The page keeps itself current: when the story moves, gains a task, is edited, or its agent starts or ends, the page shows it without a reload, and a reply in its threads appears as it is written. After you answer the agent in a thread, or the delegate decides it, three moving dots under that entry say the agent is working on it, until its next entry arrives or it stops.

A story in progress or in review whose narrative is missing shows a notice at the top of its page, among the page's notices. It says the story has no narrative, because its start was cut short or the narrative is gone, and that the story cannot be closed out or rebased until the narrative is open. When the dashboard can write, the notice has **Open the narrative**, an [action button](#action-buttons). It runs `flai stream open` on the host, through the host method `stream.open`, which opens the story's narrative and its worktree, or reopens a worktree that is missing. Once it passes, the page loads the story again, the notice goes, and a line in its place links the narrative. A narrative opened elsewhere, such as by the story's agent, takes the notice away too, with no reload. The same button shows under flai's refusals of a story with no worktree, such as a close-out or a rebase and resolve ([the operators guide](../operators/index.md#the-buttons-on-flai-serves-threads-and-refusals-s-1034)).

On Tasks a draft story says `Draft` after its state. On Planning and usage the agent is on one line. An epic or a story with a cost of delay shows the planner's value per week with who set it and when, or that there is no value yet, then the inputs with who set them and when. When the inputs changed after the value was set, a note says the planner's value is out of date: it is worked out again from the new inputs.

An item's usage shows what its agents spent, then what the planner spent planning it on a line of its own, marked estimated, apart from the agents' figures. That line shows even before any agent works the item. An item with a forecast duration, or else an estimate, shows its expected cost after the forecast: that duration priced at the project's cost per agent hour, marked estimated, with what it was priced from. It shows once a story has been measured from its logs ([ADR-0083](../../design/adrs/0083-a-planner-activity-s-usage-is-charged-to-the-item-it-planned-and-the-items.md)).

### Waiving a criterion

A story does not go to review, and is not accepted, with an acceptance criterion unticked unless it is waived. Its agent asks you on a thread when it cannot verify one ([Waiving a criterion](flai.md#waiving-a-criterion) in flai.md).

While a story is in progress or in review, its page lists its unticked criteria above the body, under **Unticked criteria**. The review page shows the same under each unticked criterion.

1. Click **Waive…** under the criterion, write why the story may be accepted without it, and click **Waive**. flai records your reason, your name, and the time in the story, and commits it.
2. Resolve or answer the agent's thread. The agent starts again and moves the story to review.

The agent's thread lists the criteria it asks about, each with what became of it. **Waive criteria 2, 3** there waives them all, once you confirm, with the thread as the reason. Resolving the thread waives nothing. If you click **resolve** while a criterion is neither ticked nor waived and you have not answered, the page asks what the agent is to do instead: write it and click **Resolve without waiving**. The agent reads your reason and works the criterion as it says.

While the [delegate](#delegate) is on, it may waive a criterion for you, on the thread that asks ([ADR-0433](../../design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md) §5). The criterion then reads **Waived by delegate**, with when, a link to the thread, and the reason. A waiver of your own names no thread.

**Change reason…** replaces the reason, and **End waiver** takes the waiver back. Changing the criterion's words ends it too. A waived criterion stays unticked, and holds neither the move to review nor **Accept** or **Approve** ([ADR-0406](../../design/adrs/0406-a-criterion-the-operator-waived-holds-neither-the-acceptance-nor-the-validating.md)). When you give or end a waiver on the review page, the button turns on or off with no reload.

### Reviewing a story

A story in review has a review page: open it from the card in the review column, or from **Review this story** on the item page. It puts what you need to decide in one place.

Its top has the story's ID, title, and status, a notice once it is accepted or when it is not in review, and the **Acceptance** box: what blocks acceptance, **Accept**, **Send back**, and **Enqueue**, each described below, and what each step of an acceptance did. These stay at the top whatever you read below them.

**What blocks acceptance.** The box lists what blocks acceptance from here, with, above it while a close-out runs at the story's new head, flai's line saying so and that the preview is as of the last finished `flai verify` ([Accept and release](flai.md#accept-and-release)), then the main checkout's uncommitted files that the acceptance leaves as they are, refusing only when the story's change would overwrite one, as `dirty_main`, and the refused acceptance carries **Set the changes aside** for those files ([ADR-0248](../../design/adrs/0248-every-acceptance-commits-the-main-checkout-s-uncommitted-files-under-wip-design.md)). Those under `wip/`, `design/`, and the shared paths, which the acceptance commits, are listed in the page's last section, Committed with acceptance, so that a long list does not push **Accept** out of view. Neither asks you anything. Changes left uncommitted in the story's worktree block it: **Have an agent commit them** starts the story's agent to commit them on its branch, once the operator has turned on the `agent` host action, and you accept when it has finished. The board accepts as the project's `owner`, so your **Accept** goes through when `owner` in `system-flow.yaml` names you ([Accept and release](flai.md#accept-and-release)).

**A thread that blocks it.** When an open thread on the story or one of its tasks blocks the acceptance, as an approval for the validating lane is blocked until each is resolved, the thread shows under the blocker that names it: its ID, which opens it on the threads page, its title, the task it is on, and its newest entry. **Reply** writes on it and **Resolve** resolves it, there on the page. A reply on a story waiting for its acceptance sends the story back to its agent, to in-progress, so the page says that **Resolve** alone clears the blocker. When the resolve is refused, the page says why beside the thread and the blocker stays.

**Who accepts the story.** Some changes are not for everyone to accept: they change what every agent runs with, or how the board moves its items. The **Acceptance** box names them, and who accepts the story. Read them in the diff before you accept. Your own **Accept** works the same in each case.

| The branch changes | The page shows |
|--------------------|----------------|
| A path Claude Code protects, such as a file in `.claude/` or `.mcp.json`, and the [delegate](#delegate) agreed | A note that the delegate agreed, when, and a link to the thread, over the files. The orchestrator may then accept the story, unless it changes one of the last two below |
| Such a path, and the delegate has not agreed | A warning that you accept the story, or the orchestrator does once the delegate agreed, over the files |
| Such a path, while the delegate or its switch for protected paths is off | A warning that only you accept the story, over the files |
| The workflow file, `design/workflows/board.md` | A warning that only you accept the story, over the file |
| The delegate's settings in `system-flow.yaml` | A warning that only you accept the story, over each setting, such as `roles.delegate.permissions.spend` |

A story can change several of these. The warning then lists each, and stands above the delegate's note when there is one: what the delegate agreed to covers the protected files alone. The reasons are in [ADR-0106](../../design/adrs/0106-a-story-whose-branch-changes-a-path-claude-code-protects-is-accepted-by-the.md), [ADR-0301](../../design/adrs/0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md) §7, and [ADR-0433](../../design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md) §7.

**The page follows the story.** The page reads what blocks acceptance again as things happen, with no reload. A thread on the story or one of its tasks that is answered or resolved, here, on the threads page, or in another tab, a criterion ticked or waived, an edit to the story, and a move, such as a send-back to in-progress, each show within a second or two, and **Accept** turns on once nothing holds it. When a read fails, the page says so beside what it last showed, and **Accept** waits until a read passes.

**Rebase and resolve.** `flai serve` asks for a rebase and resolve on its own for a story in review behind main ([Rebasing](#board)), so you rarely need this button. When an open thread on the story, such as a send-back, offers **Rebase and resolve** as a button, the page shows that button in place of its own, and it follows the job the same way ([Action buttons](#action-buttons)). When something holds the acceptance, such as a branch behind main or a verify that no longer stands, the page offers **Rebase and resolve** under what blocks it, or with a refused acceptance's or the merge queue's reason. Under what blocks it, the offer shows only when flai says a rebase and close-out can clear something there, and a line names what: the last verify did not pass at the branch's head, it does not cover main, or a suite the move needs did not run (I-0438). A rebase clears no criterion left unticked and not waived, uncommitted file in the main checkout, or namespace still being deployed and checked, so those alone get no offer. When the story's namespace is all that holds it, the page says the story is not stuck: it waits for `flai serve` to deploy and check the namespace at the branch's head, one story at a time, and **Accept** turns on with no reload once they pass. While the merge queue batches and is not held, a story whose verify no longer stands, and that nothing else holds, shows **Accept** instead, which enqueues it: the batch runs every tier again over the main it lands on ([ADR-0308](../../design/adrs/0308-while-the-merge-queue-batches-and-is-not-held-the-acceptance-preview-lists.md)). Rebase and resolve accepts nothing: as `flai accept S-nnnn --resolve` does, it asks `flai serve` to rebase the story's branch onto main and run its close-out at the rebased head, with no agent, and the story stays in review while it runs. The box then shows the job in a collapsible activity stream, as the page shows an agent's activity: the step it is on, the rebase or a step or tier of the close-out, how long it has run, and its output as it is written. The page follows it to its end without a reload, and opening the page while a job runs shows it too. When main moves while the job runs, the job runs another round only when your acceptance would send back a tier for what main brought in; otherwise it ends in the round it verified, and the acceptance judges main ([ADR-0330](../../design/adrs/0330-a-rebase-and-resolve-job-s-close-out-passes-its-last-check-over-a-main-that.md)). Past its first round, the box says which round the job is on and why it started, such as `Round 2 of 3: main moved during the run and sends back integration for flai/internal/verify/story.go`, with each earlier round's why listed under it. Once the job ended, it says `Ended in round 3 of 3`, with each later round's why. A job of one round shows nothing of rounds. When the rebase is clean and the close-out passes, the box says the story stayed in review, and the page loads it and what blocks it again, so you can accept it. When the rebase stops on conflicts, the story stays in review with its approval, and the rebase waits in its worktree: the merger settles the conflicts while it can run, and otherwise the story's agent does, on a thread of the story's own, `Rebase stopped: S-nnnn`; nothing asks you to resolve them. The box says so in the warning colour, with the paths and a link to that thread, rather than that the story is ready to accept. Once they are settled and a close-out has passed at the branch's head, you can accept it ([What a landing does to each open story](../../design/system/workflow.md#what-a-landing-does-to-each-open-story-s-1029)). When a step of the close-out fails, or neither the merger nor the story's agent can take the conflicts, which the job then aborts, the job sends the story back to in-progress for its agent, and the box says so and why: the paths in conflict, or the step, with a link to the thread its agent is started on. The agent settles it, closes out again, and moves the story back to review for you to accept. When the story is moved out of review while the job runs, `flai serve` stops the job and sends nothing back ([ADR-0325](../../design/adrs/0325-a-move-out-of-review-stops-a-running-rebase-and-resolve-job-which-ends-stopped.md)). The box then says `Left review while the job ran`, as a warning, with the step the job stopped at and flai's reason: the story's state, who moved it, and when. When the close-out passed but the story had left review, the box says so; move the story back to review to accept it. When nothing holds the story, it is no longer in review, or `flai serve` is not running for the project, flai refuses and the page says why. flai also refuses while a job of the story runs, such as its job for the story's entry into review; the page then shows that job and its step in the button's place, and says why nothing started ([Accept and release](flai.md#accept-and-release), [ADR-0313](../../design/adrs/0313-rebase-and-resolve-runs-as-a-flai-serve-job-that-rebases-a-review-story-s.md)).

**The validating lane.** With the lane on your board, a section headed **The validating lane** sits above the Acceptance box for a story in review, in the lane, or sent back out of it ([The validating lane](#board)).

- **Approved.** It says who approved the story and when, and its place, such as `2nd in line for validate`. When the lane would pass it over at its turn, it lists why, in the warning colour, and says the story keeps its place.
- **Not approved.** It says that approving the story puts it in line, and that flai serve takes approved stories into the lane in the order they were approved. **Approve**, in the Acceptance box, approves it.
- **Holds.** While something holds the lane's pull, it lists each hold in flai's words: `flai queue hold`, with since when, or files in the main checkout a landing would fail on, with the thread flai opened to you for them. The lane pulls no story until the hold clears.
- **In the lane.** It says the step its job is on, and how full the lane is against its limit. The job itself shows as below, headed `Runs on entering validate`.
- **Sent back or returned.** For a story the lane sent back to in-progress, it says when and why: its rebase stopped on conflicts, a suite failed, or the cluster's deploy or checks failed, at which step. It says whose approval was withdrawn, names the job, links the thread its agent is started on, and shows the failed step's log. For a story returned to review because its landing was refused for its own reason, it gives flai's reason. Either way, approve the story again once it is ready.

**Runs on entering a state.** When a story enters a state that runs something, such as review on the baseline, which deploys and checks the story's namespace, `flai serve` runs it as a job ([ADR-0312](../../design/adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md)). The page shows that job in the same activity stream, headed `Runs on entering review`. It lists each step, the rebase, each suite, and each cluster step, with how it went: passed, failed, running, pending, or skipped, with flai's reason. A job that skipped every step is not shown. While it runs, it names the step it is on, and **Accept** and **Rebase and resolve** wait for it. While a cluster step waits for the story's deploy or checks, the page says what it waits on, at which commit, since when, and the flai release whose upgrade holds it, when one does. Once it ends, it says how: the story stayed in the state; the validating lane's rebase stopped on conflicts, so the story returned to review with its approval kept while the merger or its agent settles them, in the warning colour; it was sent back, with a link to the thread; a step failed and nothing was sent back; the branch's head moved while it waited, so nothing failed and `flai serve` starts it again at the new head; or `flai serve` restarted while it ran. In the validating lane, a job ended because main moved by paths that overlap the story's change reads as a restart, in the warning colour: nothing was sent back, the approval is kept, and flai serve starts the job again over main's new head. The page reads the job when it loads, again when flai refuses a **Rebase and resolve** because the job runs, and again when `flai serve` says a job of the story started, so a job that starts while the page is open shows within a second, with no reload.

Below them, a list of the page's sections sits at the left. Click an entry to scroll to its section; the entry of the section you are reading is highlighted. The list is a column beside the sections on a wide window, and stays in view as you scroll; on a narrow one it is a row above them, which you can scroll sideways. The sections, in this order:

| Section | What it holds |
|---------|---------------|
| Criteria | The acceptance criteria, with which are ticked, how many, and how many you waived, under each ticked one what showed it met (Evidence, below), and under each unticked one who waived it, on which thread when the delegate did, and why ([Waiving a criterion](#waiving-a-criterion)). In a project with a kluster, the story's namespace under them |
| State | The narrative's current state and next steps, as the agent left them, with a link to the whole narrative |
| Threads | The threads on the story and on each of its tasks, where you can ask before deciding |
| Changes | What the story's branch changes against main, file by file. Under its entry, one entry per changed file, by its file name: click one to open that file's changes and scroll to them. A link copied from that entry opens the page at the same file |
| Release plan | What accepting will do: the branch that is merged, the move to done and the archive, and the release it would cut once published |
| Issues | The open issues that no open story is already working. Not shown when there are none |
| Checks | This project's checks for the story, run on the host: the project's own last run of the story, its steps and output, and **Run checks** or **Cancel**, which act on that run, when the dashboard can write. Another project's story of the same ID has its own run, which is never shown here. While the `checks` host action is off, the [host action notice](#a-host-action-that-is-off), with **Turn on checks** |
| Verification | The story's last `flai verify`, and the close-out running at another commit. Not shown when the story has neither |
| Committed with acceptance | The main checkout's uncommitted files under `wip/`, `design/`, and the shared paths, which the acceptance commits with the story. Not shown when there are none |

**Evidence.** Under each criterion its agent ticked, a few lines say what showed it met, as the agent recorded it at the branch's head ([ADR-0404](../../design/adrs/0404-an-agent-s-tick-of-a-criterion-carries-evidence-the-commit-the-files-and-the.md)): `At` the commit's short hash, `Shown by` the test or check, the files that meet it, and who ticked it and when. A step of a formula's instance shows the task that met it instead. A criterion you ticked yourself, or one reworded since its tick, shows none. The lines are the agent's claim: read the diff to check it. The move to review refuses a tick whose commit is no longer on the branch, or whose files the branch no longer changes, so each commit shown was on the branch when the story went to review.

**Changes.** Each file is a line with its path and the lines added and removed. Click the line, which has an arrow at its start, to open the file's changes below it, and again to close them. A removed line has `-` in the margin and a dim red background, an added line `+` and a dim green one, and lines removed or added one after another share one brighter outline, so a block that was replaced reads as two blocks, the old above the new. Large patches are cut and marked; the rest is a `git diff` away. A story that was not worked on a branch says so instead. When the branch changes a component, the section names the components first, with **Open in Components**, which shows them from the story's worktree ([A story's components](#a-storys-components)).

**The namespace.** In a project whose kluster deploys stories, while the `kluster` host action is on, the Criteria section shows under the criteria what the story's namespace, such as `s-0662`, shows at the head of its branch (S-0662). Its agent deploys and checks it there before review, and ticks what it verified there ([What flai says of the namespace before review](flai.md#what-flai-says-of-the-namespace-before-review)). flai on the host reads the namespace's record each time the page loads the story.

- A line says whether the namespace is deployed, and checked while the `checks` host action is on, at the head, green when it is and red when it is not.
- A row for the last deploy, or teardown, and one for the last checks run. Each shows its commit, its outcome, who asked for the deploy and when it ended, and whether it stands at the head: `at the head`, at the head from a commit that differs from it only under design, docs, and wip, or `not at the head` with flai's reason, in yellow. The record does not keep who asked for a checks run, and the row says so.
- The deploy's row links its steps' logs, or the failed step's, on the Deployments page's **Logs**. That page opens at its own default namespace, the running job's or main's, so choose the story's namespace there when it is not shown. The checks row links its log in this page's **Checks** section, while the page shows that section.
- Each row says whether its run is running, passed, or failed, in blue, green, or red. A running deploy shows the pulsing blue ship's wheel and the step that runs. A running checks run shows the pulsing blue checklist and the check that runs.
- With no deploy recorded, or no checks run since the deploy, the part says so.

The page reads the namespace's record and the story's checks again as a deploy or a checks run of the story starts and ends, without a reload.

**Checks.** The section says whether the story's checks run is running, passed, or failed, in blue, green, or red. While it runs, it shows the pulsing blue checklist and the check that runs. The run's output follows live in a pane while it runs, and the pane folds once the run ends. Open the pane again to read the output of a run that ended.

Nothing shows in the namespace part when the action is off, the project's `kluster:` block names no deploy command, the story has no stored `flai verify`, or flai cannot read the record.

**Release plan.** Accepting cuts no release by itself (S-0087); publishing what has accumulated is a step of its own, from the done column.

**Issues.** The issues this story recorded or bumped come first, checked. Every other open issue follows, unchecked. Each issue main holds opens its document from its ID. One only the story's branch holds reads as text until the story is accepted, as it does in the release plan.

**The pull request.** The story's pull request shows after Checks, as on the item page ([A story's pull request](#a-storys-pull-request)).

**Verification.** The story's last `flai verify`, which its agent ran through the close-out before moving it to review ([Verify a story before review](flai.md#verify-a-story-before-review)). It says whether it passed every step or the step it stopped at, the commit it verified and the main branch it was verified against, when, and how long it took. Each step follows, in the order it ran, with its state (passed, failed, not reached, or reused) and its duration; a test or lint step is marked `tier`. A reused tier passed in an earlier run, at the same commit or at one whose changes since cannot reach it, and was not run again ([Verify a story before review](flai.md#verify-a-story-before-review) says when). In place of its duration it shows `from` and when that run began, in the browser's time zone, as `from 2026-10-08 05:12 EDT`. Its state is a lighter green than a pass. Under the step that failed are its findings, each with its file, line, and message. The findings of `flai check` outside the story are notes that do not fail it, collapsed under a line that counts them. The tiers are grouped by suite, each suite saying whether it passed ([ADR-0312](../../design/adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md)). Above them, a line for each move out of the story's state names the suites it needs and how each stands at the branch's head: `passed at the head`, or why not, such as `not run`, `failed`, or `passed at another head`. A result from an older flai on the host shows its tiers as before. When the commit is not the branch's head, the result is older than the branch, and a line under the outcome says `This report is from before the head moved.`, naming the new head when a close-out runs there. While a close-out job runs at another commit than the result, as after a sync, a line names it, its step, and when it started: `Close-out running at 9f8e7d6c5b4a: job S-0042-20261116T020000Z, at flai verify, since 2026-11-16 02:00 EST.` The step is the close-out's: `flai verify`, `commit`, `the sync check`, or `flai stream sync`. Past the job's first round, the line names the round before the time, such as `, in round 2 of 3`. With no stored result yet but a close-out running, the section says `No flai verify result yet.` and the running line. The page only shows the result; it has no button to run it. When the story has no stored result and no close-out runs, the section is not shown.

**Enqueue** puts a story in review in the merge queue, as the project's owner ([Enqueueing a story](flai.md#enqueueing-a-story)). With the validating lane, **Approve** takes its place, as below, and once the story is approved this button reads **Withdraw approval**; the lane section above says who approved it and its place. Once it is enqueued the page says who enqueued it and when, and the button reads **Dequeue**, which takes it out. The button shows when the dashboard can write, the operator has the `merge-queue` host action on, and the queue runs, which it does not under pull-request acceptance. When flai refuses, for a story that is not eligible say, the page shows flai's sentence and each reason under it, and the queue is unchanged. Accepting the story yourself takes it out of the queue.

**Accept** runs the acceptance as you, the project's owner. It shows each step as it completes: the branch merged, the story moved to done, the archive, the commit. Nothing is tagged or pushed by acceptance: the page says the accepted work stays local until it is published, from **Publish** on the board. If flai refuses or fails, for example on a criterion neither ticked nor waived, the page shows flai's message word for word, and the story is still in review. Each file the message names opens in the editor. A rebase that stops on conflicts flai cannot settle is not yours to resolve: flai aborts it and sends the story back to in-progress, with a thread to its agent naming the conflicting paths ([Accept and release](flai.md#accept-and-release)). The page shows that as a notice, **Sent back to in-progress**, with the reason, the paths, and a link to the thread, and the story's agent resolves them and brings the story back to review. A drop on done on the board that is sent back the same way shows the reason.

**Approve** takes the place of **Accept** for a story in review while your board has the validating lane. It approves the story and lands nothing: the story stays in review, in line, and flai serve lands it from the lane once its tests pass there. Approve does not wait for the story's tests, its deploy, or a verify over the latest main (S-1026, [ADR-0399](../../design/adrs/0399-the-operator-s-approval-of-a-story-for-the-validating-lane-does-not-wait-for.md)). When the story's `flai verify` has not finished, the page says that you can approve it now and what the lane waits for before it takes the story. The button is off only for what would refuse the approval or stop the story landing, which the page lists: a criterion neither ticked nor waived, an open thread, a verify that failed, uncommitted changes in the story's worktree, or the lane's pull held with `flai queue hold`. Approving makes no backlog story from the listed issues, since those the story recorded are on its branch until it lands: make one from the Issues page ([Docs](#docs)).

**Fixing markdown that blocks an acceptance.** When the acceptance is refused for markdown its lint fix could not fix ([Accept and release](flai.md#accept-and-release)), the page lists each finding: the file and line, the rule, and the message. Click a file to open it in the editor at that line, on the story's branch when the story's branch holds it, otherwise on `main`. Correct it and save, and the finding is marked saved. Once every listed file is saved, **Accept** is enabled again; press it to accept, with no reload. A move to done refused this way on the board or on the item page lists the findings as this page does, and each file opens on the same checkout. Any other refusal shown there links each file it names to the editor too. Under the findings, the refusal's own actions show, such as **Accept again** ([A refused acceptance](#what-a-refusal-shows)). Once accepted, the page says who accepted it: `S-0031 is accepted by alex.`

**Who accepted.** A done story's page says who accepted it and on which day, under its type and status: `Accepted by alex on 2026-10-06`. With `accept_reviews` on, the orchestrator accepts stories in review itself ([When the orchestrator accepts](flai.md#when-the-orchestrator-accepts), [ADR-0093](../../design/adrs/0093-with-accept-reviews-on-the-orchestrator-accepts-a-story-in-review-through-flai.md)). A story it accepted says `Accepted by orchestrator`, and the line links to its evidence: the section `Accepted by the orchestrator` in the story's Notes, with the commit its verifier passed, when, the verdict, and the files that meet each ticked criterion. The history lists each move with who made it, as before.

With any issue checked, the button reads **Accept and Create Stories**. It accepts first. Only if the acceptance succeeds does it make one backlog story for each checked issue, as `flai issue story` does. Each story is committed on its own. The page names each story it made. If some could not be made, it names each issue that failed and what flai said. If the acceptance fails, no story is made. Uncheck every box to accept without making stories.

**Send back** asks why, in the page, and moves the story to in-progress with your reason recorded in its notes and on the thread flai opens for the send back, on which flai on the host starts the story's agent ([Moving](#board)).

Your reply on an open thread on a story in review or in the validating lane, on one of its tasks, or on its narrative, or a thread you open on one of them, sends the story back too: at its next look, about a minute later, flai on the host moves it to in-progress with a reason that quotes your reply, and starts the story's agent once on that thread, which replies there and moves the story to review again. Resolving a thread with no reply, waiving a criterion, and accepting send nothing back, so to accept a story with a finding on it, resolve the thread rather than reply on it ([Moving work](flai.md#moving-work)). The one resolve that does is of a thread where the delegate left you an act: it says that the act is done ([ADR-0436](../../design/adrs/0436-a-resolve-that-ends-the-wait-for-an-act-the-delegate-s-decision-left-the.md)).

### A story's pull request

Under pull-request acceptance, a story's page and its review page show its pull request as `flai serve` last read it from the forge ([Checks, reviews, and the send back](flai.md#checks-reviews-and-the-send-back)). On the story's page it is on the Agent section, after what the story's agent is doing. On the review page it comes just before Verification.

- **Pull request #12** links to the pull request on the forge. Below it are the head commit and when `flai serve` read it, in your time zone.
- **Required checks** lists each check the base branch requires, with its state, its name, a **log** link, and the forge's summary. The state is green for passed, red for failed, and yellow for pending. `None required.` means the branch requires none.
- **Reviews** lists each review, with its state, the reviewer, and a **review** link. The state is green for approved, red for changes requested, yellow for pending, and plain for a comment or a dismissed review. `None yet.` means nobody has reviewed it.

**Push to the forge.** On the review page, the forge status draws **Push to the forge** above the pull request while a push is due, even before any pull request has been read (S-1042). A push is due when the story awaits acceptance under pull-request acceptance and flai has pushed nothing for it yet, or its last push failed or was skipped. The button pushes the story's branch to origin and opens or updates its pull request, as `flai forge push` does in a shell. It needs the `forge` host action on, and flai refuses it unless the project's `acceptance.mode` is `pull-request`. A push that flai skips or that fails shows `Failed:` with flai's reason. Under it, one line says what the last push did: when it pushed and which head, that the forge already had the branch, or when the push failed or was skipped and why. Once the run ends, the page reads the pull request and the push again. The item page's pull request shows no button.

The page reads what flai keeps, never the forge, so it is at most a minute behind while the `forge` host action is on. The story's page asks again whenever the story changes, so a story flai sends back shows the failure as it moves. Nothing shows for a story `flai serve` has read no pull request for, or when the read fails.

When a required check fails or a reviewer requests changes, flai opens a thread on the story and moves it back to in-progress, and `flai serve` starts its agent. The thread shows on the story's page with its other threads.

## Assistant

Assistant is where you talk to the project's assistant, the agent that answers your questions about the project ([Talking to the assistant](flai.md#talking-to-the-assistant)). Find it in the rail's Flow group, beneath Board, at `/assistant`. It is a different page from [the assistant's page](#the-assistants-page) in the Agents group, which sets the assistant up.

- **The conversations** are listed at the left, or in a row above the chat on a phone, under **New conversation**. Each shows its title, and in its upper right corner the date and time of its last message, yours or the assistant's. The newest is at the top.
- **The conversation shown** is the one you click. Its id is in the address, so back, forward, and a shared link open it again. The page opens on the newest conversation, or on an empty new one when you have none.
- **The chat** shows the conversation's messages in order, each with who wrote it, you, the assistant, or flai, and when. The assistant's replies are formatted as documents are. When a turn fails, flai says why in the chat.
- **Starting a conversation.** Click **New conversation**, write your message in the box below the chat, and send it. The conversation then appears at the top of the list, titled from your first message.
- **Sending.** Press Enter or click **Send** to send what you wrote; Shift+Enter starts a new line. The assistant answers one message at a time in each conversation, so while it answers, Send waits, and the box says the assistant is answering. What you type meanwhile stays in the box. When flai serve upgrades flai on its own, it takes no message from the moment it asks the host for the new release: the page says which release it is upgrading to, your message stays in the box, and you send it again once flai is back.
- **Allowing something once.** When the assistant asks for a permission, such as to deploy, open **Allow for this message only** under the box, tick it, and send your answer. Each shows what it lets the assistant do and what can go wrong. It holds for that one message, which then shows what you allowed, and the next starts with nothing ticked. A yes in words alone does not open it. The list holds only permissions that are off; to stop being asked, turn one on for good in [the assistant's settings](#the-assistants-page), which the list links ([What the assistant may do for you](flai.md#what-the-assistant-may-do-for-you)).
- **Answering.** A conversation the assistant is answering shows a pulsing dot on its tile. Its reply appears in the chat as it is written, marked writing…, and stays there once it is done. When flai upgrades itself, it waits up to 45 minutes for the answer to end. If flai serve stops before the answer ends, flai says in the chat that flai serve cut it off. The assistant may already have done part of what you asked, so check before you send the message again.
- **Unread.** A conversation with a reply you have not read shows a coloured dot on its tile, and its title in bold. Opening it marks it read, and the dot goes. The marks change as the assistant starts and ends its answers, with nothing to refresh.
- **Deleting.** Right-click a conversation's tile, or press and hold it on a phone, and choose **Delete**. The page asks first, since a deleted conversation cannot be brought back. While the assistant is answering in it, Delete is greyed out and says to wait for the reply, then delete it.

### When the assistant is off

While the assistant is off, the page says so above the list, and why, and nothing can be sent. The assistant runs while its `assistant.agent.enabled` key and the `assistant` host action are both on. **Enabled** on its tile on the [Agents](#agents) settings page, or on the Settings tab of [the assistant's page](#the-assistants-page), turns both on. The notice links to both.

A message not sent, or a conversation not marked read, because a host action is off shows flai's refusal, such as with **Turn on assistant** ([What a refusal shows](#what-a-refusal-shows)).

While the assistant is off, the list shows no conversations. They are kept, and come back once it is on.

## Ledger

Ledger is the page to read in place of the threads. It lists what needs you and what the [delegate](#delegate) decided for you, one line each. You open a line to read it in full, and there you can overrule the decision ([ADR-0433](../../design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md) § 10).

| List | What is in it |
|------|---------------|
| **Needs you** | The threads only you can answer, and the acts only you can carry out |
| **Decided for you** | The delegate's decisions on work that is not finished, and each preference it inferred in the last 30 days |
| **Done** | The decisions whose work was done or cancelled in the last 30 days, or whose thread on a document was resolved then, and those you overruled in that time |

Each list is newest first, with its count beside its name. The number beside Ledger in the nav rail is how many lines are under **Needs you**. Under that heading the page also says how many threads the delegate is still to take. Those need nothing from you.

**A line** says what was decided, or why it needs you. It then says what it is about, its class, and when.

**Read the marked lines first.** `Rests on no source` and `No preference covers this` say that nothing of yours stood behind the decision. **Show only lines with no source or preference behind them** leaves only those.

**Open a line** with a click, and close it with another. Several can be open. The address keeps which are, so a reload, the back button, or a link you copy shows the same lines.

- **A decision** shows the question, the options with the chosen one marked, the reason, the source, and what was built on it since.
- **A line that needs you** shows the question and why it is yours. Follow the link under **Answer on the thread** to answer it. When an act is yours to do, do it, then say so on the thread.

The page follows changes by itself. A line you have open stays open when it moves to another list.

### Overruling a decision

1. Open the decision's line and click **Overrule…**.
2. Read **What it does now**, and **What flai cannot undo** when it is there. What an overrule does depends on the state of the work ([Overruling a decision](../operators/index.md#overruling-a-decision-s-1140)).
3. Write **Your answer**: what holds in place of the decision. The agent goes by your words alone.
4. To have the delegate decide so next time, give a rule in one sentence under **Remember this as a preference**, and say when it applies if you like. Leave it empty, and the delegate, while it is on, works a rule out from your answer.
5. Click **Overrule**. The card says what was done, what is left for you, and what happens next. On work that is not finished, the agent that asked undoes what it built on the decision and works from your answer.

When it does not go through, your text stays:

- **flai refuses it.** The card shows why. When the delegate has decided again on the thread since, read its new decision, which has a line of its own.
- **No answer came.** The overrule may have been carried out. Look at the thread before you send it again.
- **flai stopped part way.** The card shows what flai says was written. Once what it names is put right, send the same answer again, with **Overrule** or **Send again**, and flai does the rest. When it says that the overrule stands and a second call is refused, make the story for the change yourself, on the [Board](#creating-work).

Only the newest decision on a thread can be overruled, and only once.

### Striking a preference

When you overrule a decision and give no preference, the delegate, while it is on, may work one out from your answer. It applies at once. Its line is under **Decided for you** for 30 days, marked **Inferred preference**.

1. Open the line. It shows the rule, when it applies, and the answer it came from.
2. Click **Strike P-nn…**, with the preference's number. Say why if you like.
3. Click **Strike P-nn**. The rule stops applying at the delegate's next run. Decisions already made stand, so overrule one that matters.

The page strikes no older preference and none that you stated. [What you still do in a shell](../operators/index.md#what-you-still-do-in-a-shell) says how to strike those.

### When the delegate is off

The page says so, and offers **Turn on delegate** ([A host action that is off](#a-host-action-that-is-off)). All that awaits you is then under **Needs you**. What the delegate decided before stays in the other two lists, and you can still overrule it.

## Inbox

Inbox is the list of things that need you, and the number beside its link in the nav rail, and beside Flow while Flow is closed, is how many there are. It holds five kinds of entry, each a link to where you deal with it, never to a document you could not answer it from: stories in review, which open their review page; threads where someone other than you wrote last, but for one the [delegate](#delegate) decided, which open the story or item they are on (or whose file or narrative they are on) at that thread, and otherwise the [Threads](#threads) page at that thread; open questions agents left in their narratives, which open the story's page at that question; blocked items, with the reason, which open the item; and overlapping touches, where two stories in progress say they change the same files, which open the first story named. An entry leaves the list when its cause does: you answer the thread, accept the story, the item is unblocked. A hand-written open question (one with no thread of its own) can be answered right there, in the inbox, or on its story's page, when the dashboard can write: type the answer and submit it, and it moves to the narrative's Decisions and drops off the list. A thread where an agent, such as the orchestrator, recommends an answer waits for you until you confirm it: its entry says so, shows the recommendation, marked as one, with the document and heading it cites as a link, and, when the dashboard can write, **Confirm**. Confirm makes the recommendation the thread's answer, and the entry drops off the list; to answer otherwise, open the thread and reply. A thread's entry also shows the steps its newest message offers as buttons, such as **Rebase and resolve** on a sent-back story's thread, under the entry, when the dashboard can write: a click runs the step there, without opening the thread ([Action buttons](#action-buttons)). The list and the count refresh by themselves when files change.

**The Inbox or the Ledger.** Read the [Ledger](#ledger) for the threads: it says why each needs you, and what the delegate decided for you. Read the Inbox for the rest: stories in review, open questions, blocked items, and overlapping touches. A thread that needs you is in both, and in both counts. One the delegate is still to take is in the Inbox alone.

You can ask the browser to tell you when something new arrives: tick "Desktop notification" on the inbox page and allow it when the browser asks. It is off until you turn it on, it is remembered per browser, and it only fires for entries that appear while a dashboard tab is open, never for what was already there.

## Threads

Threads shows every open thread in the project, whatever it is on, one at a time with the same pager, **show resolved**, reply, resolve, and **Confirm** as a story's page. An entry that recommends an answer is marked **recommendation**, and the document and heading it cites are a link under it. A recommendation is not the answer until you confirm it: under a thread whose recommendation awaits you, a line says so and, when the dashboard can write, **Confirm** makes it the answer, and the thread shows answered at once. An answer the [delegate](#delegate) gave in your place is marked **decision** beside its name, `delegate`, and sits on the agents' side of the thread, apart from your own entries. It gives the decision in a line, its class, the choice, what was passed over, and the reason, then a link to what it rests on, or says that it rests on no source. A thread the delegate decided has no **Confirm**, and shows answered unless an act on it is still yours to do. [What a thread leaves to you](#what-a-thread-leaves-to-you) says how a thread shows such an act, and the other things only you can settle. Each thread links to the item or document it is on. A thread in the inbox that is on no item, such as one on a design issue, opens here at that thread. New threads are started on the item or document they are about, not here. A message that tells you to take a step, such as a send-back flai writes, shows that step as a button under its text, here and wherever the thread shows ([Action buttons](#action-buttons)). A thread's ID in its header is a link to it, to copy or share. Following such a link opens the thread even when it is resolved: **show resolved** turns on.

Your reply on a thread someone else opened, and your **Confirm**, become a digest entry at once, so the next story's agent is primed with your answer rather than asking again; a later answer on the same thread is added to that entry ([Threads](flai.md#threads) in flai.md). When the entry cannot be written, your answer is saved all the same, and the next curator run takes it in. The page does not show the entry yet.

To look over what the delegate decided, read the [Ledger](#ledger) rather than the threads. It has each decision in one line, and you overrule one there. Come here to read a whole thread, or to answer one.

### What a thread leaves to you

Some threads need something that only you can do. The thread says so itself:

- **The delegate left it to you.** Its entry is marked **left to you** beside its name, and says why: the thread needs a credential, is about the delegate itself, or needs a kind of decision you turned off. The thread waits for your answer. If a recommendation on it awaits you, **Confirm** is there as usual.
- **It needs a credential**, such as a token, a password, or a login. A notice above the entries says so, and what is needed, or that the first entry says it. Never write the credential itself on the thread. Put it where it is used, then reply that it is there. The notice goes once you have answered or the thread is resolved. It is back when someone else writes after you, unless the agent that asked writes on a thread the delegate marked, which the delegate then reads again.
- **The delegate decided, and an act is yours to do**, such as turning on a host action. A notice above the entries gives the act. The thread stays open, with no **Confirm**, and the agent that asked waits. Once you have done the act, say so: reply, or resolve the thread. The notice then goes.

A flai on the host that is older than the dashboard may not report these. The thread then shows the entries alone.

## Action buttons

When flai tells you to take a step that the dashboard can take for you, such as a send-back that asks for a rebase and resolve, the step is a button under the message, on the thread, in the inbox, and on the story's review page. You click it rather than type a command.

**Clicking.** A button runs its step at once. A step that is hard to undo asks first, beside the button: click the step's name again to go ahead, or **Cancel**.

**While it runs.** The button is greyed out, its label ends with `…`, and a line under it says `Running`, with what the step is doing when flai says, such as the step of a rebase and resolve or the check that runs. **Follow it** opens the page where the run shows, such as the story's review page, the Deployments page, or the image job on the Images page. Clicking the button again while it runs starts nothing. The line follows the run to its end by itself, with no reload. Leaving the page stops the line, not the run.

**When it ends.** The line says `Done`, with what came of it, such as the version now running, or `Failed:` with flai's reason, and **See it** links where the run shows. When flai refuses the step and offers a way past the refusal, that way shows as a button of its own under the reason. When a way past it stays in a shell on the host, such as setting the variable that holds a provider's key, a line says so, with the reason and **Why**, linking the operators guide. After it ends, the button runs the step again.

**A step whose host action is off.** A step that needs a host action you have off shows, in the button's place, which host action it needs. While the `settings` host action is on for the project, a **Turn on** button turns that host action on, and once it has, the step's own button shows. While `settings` is off, the line gives the command that turns `settings` on in a shell on the host, with **Why**, linking [what you still do in a shell](../operators/index.md#what-you-still-do-in-a-shell). The host actions `settings`, `auto-approve`, `auto-upgrade`, and `auto-publish` are turned on only in a shell, so a step that needs one gets no Turn on: the line says so. A step the connected flai does not offer shows a line that says so, with the step's method, and no button.

**Rebase and resolve on a sent-back story.** When flai sends a story back and offers a rebase and resolve, **Rebase and resolve** shows on the send-back's thread, in its inbox entry, and on the story's review page, where it takes the place of the page's own button ([Reviewing a story](#reviewing-a-story)). On the review page it follows the job to its end, and when the job ends the page shows the job in its panel and loads the story again.

**Turn on agent or Restart the agent on a sent-back story.** When a rebase and resolve, or the validating lane, sends a story back because neither the merger nor the story's agent can take a rebase's conflicts, the send-back's thread says why `flai serve` cannot start the agent, and the button that lets it start comes before **Rebase and resolve**:

- **Turn on agent**, while the `agent` host action is off. Once it is on, `flai serve` starts the story's agent on the thread by itself, when the story had an agent on this host before and you did not stop it. For an agent you had stopped, press **Retry** on the story's page.
- **Restart the agent**, when you stopped the story's agent. It starts a new agent for the story, which reads the thread.

Where the reason has no button, such as an agent the project's settings turn off, the thread says it in words alone. An acceptance you start yourself does not ask about the agent, so its send-back carries **Rebase and resolve** alone.

**Push to the forge on a failed push.** When `flai serve` fails to push a story's branch or to open or update its pull request, it opens a thread on the story with the cause. Its text ends by telling you to push it now with **Push to the forge** once the cause is cleared, and the button shows under it, on the thread and in its inbox entry. It does what the review page's button does ([A story's pull request](#a-storys-pull-request)), and needs the `forge` host action on.

### A host action that is off

A page whose feature needs a host action you have off says so in one notice: `The <action> host action is off for this project.`, with what turning it on lets the page do. While the `settings` host action is on for the project, the notice has a **Turn on** button for that host action, such as **Turn on checks**. Once it passes, the notice says `The <action> host action is now on for this project.` and the page reads its state again, so the feature's own controls show with no reload. While `settings` is off, the notice gives the command that turns `settings` on in a shell on the host, with **Why**, linking [what you still do in a shell](../operators/index.md#what-you-still-do-in-a-shell). The host actions `settings`, `auto-approve`, `auto-upgrade`, and `auto-publish` are turned on only in a shell, so a notice for one of them has no Turn on: it says so.

The notice shows on the review page for `checks`, on the merge queue for `merge-queue`, on the publish banner for `push`, on the Planner, Orchestrator, Analyzer, and Assistant pages, a role's page, and the Story agent, Explorer, and Verifier pages for their host action, on the Host page for `dashboard` and `host`, on the Components page for `components`, and on the [Ledger](#ledger) for `delegate`.

### Upgrade flai

A page that needs a newer flai than the one on the host says what this flai cannot do yet, such as "This flai cannot list the manual tiers yet; flai 1.127.11 or newer can.", and offers **Upgrade flai** under it. It shows in place of a page that cannot be shown, on a chart whose figures the flai does not send, on a role's cost and use per day, and in the banner when the flai lacks what every page needs.

- **Upgrading.** **Upgrade flai** upgrades flai on the host to the newest release, as the [Host](#host) page's upgrade does. The line under it follows the upgrade to its end, while flai restarts, and says `Done` once flai answers on the new version.
- **Reload.** Once the upgrade is done, **Reload** shows. Click it to load the page again from the new flai.
- **With the host action off.** Upgrading needs the `host` host action. While it is off, the notice says so in the button's place and offers **Turn on** while the `settings` host action is on, or the command that turns `settings` on in a shell, as any [action button](#action-buttons) does.
- **What stays in a shell.** With no flai running there is nothing to upgrade through, so the banner gives `flai dashboard` and `flai serve start` to run on the host. A flai the dashboard refused as unsigned is upgraded in a shell too ([Host flai](#host-flai)).

### What a refusal shows

When flai refuses what you asked because a host action is off, the page shows flai's message without its sentence telling you to run `flai serve enable <action>` on the host. Under the message it shows what resolves the refusal, and never a command to type:

- **Its actions.** The steps flai sends with the refusal show as [action buttons](#action-buttons). For a host action that is off, that is **Turn on <action>**, such as **Turn on manual-tests**, while the `settings` host action is on for the project. Once it passes, the page reads its state again, so you can ask again with no reload. While `settings` is off, the line in the button's place says so, as for any action button.
- **Upgrade flai.** A flai on the host older than the dashboard names the host action that is off but sends no Turn on. The page then says which host action is off and that this flai cannot turn it on from the dashboard yet, and offers [Upgrade flai](#upgrade-flai). Once the upgrade is done, **Reload** loads the page again from the new flai.
- **Turned on only in a shell.** For `settings`, `auto-approve`, `auto-upgrade`, and `auto-publish`, the page says the host action is turned on only in a shell on the host. For another step kept to a shell, such as setting the variable that holds a provider's key, it says the step stays in a shell on the host. When the refusal has buttons too, this shows under them, as another way. It adds flai's reason when flai gives one, and **Why**, linking [what you still do in a shell](../operators/index.md#what-you-still-do-in-a-shell).
- **Anything else.** Any other refusal shows its message alone.

Refusals show this way on the [Merge page](#merge-page), the [Template upgrade](#template-upgrade) page, Ops › Tests, Ops › Images, Ops › Klusters, the Assistant page, the settings pages, the Settings tabs of the role, Story agent, Explorer, Verifier, and assistant pages, the assistant's prompt editor, the dashboard's addresses on the Host page, and an overrule on the [Ledger](#ledger). While the `settings` host action is off, each panel that needs it says it is read-only and that `settings` is turned on only in a shell on the host, with **Why**.

**A refused start of an agent.** When flai refuses **Start agent** or **Retry** on a story's page, **Retry** on the Activity page, or **Have an agent commit them** for a story in review, what resolves it shows under flai's message: its buttons, such as **Turn on agent** or **Start the MCP server**, and any step that stays in a shell, with the reason and **Why**. A step the page has a button for already, such as **Retry**, shows once. A refusal on a story's page stays when the `agent` host action was turned off after the page loaded, though the failed agent and **Retry** no longer show. It goes once the action is on, and the failed agent and **Retry** come back. A refused **Start agent**, **Retry**, or **Plan** in a card's menu on the board shows the same under the board's notice. A refused **Plan**, on an item's page or the planner's, and a refused **Run** or **Start** on another role's page show the same under flai's message. So does an [action button](#action-buttons) flai refuses, such as **Restart the agent** under a waiting story's reason: a step that stays in a shell shows under the button, with the reason and **Why**.

**A refused acceptance.** When flai refuses an acceptance on the review page, the refusal's actions show under its message, or under its findings when it lists some. flai's Accept of the story reads **Accept again**, and runs the acceptance once more. A move to done that the board or the item page shows with findings has them under its findings in the same way. When the refusal names a host action that an older flai cannot turn on, **Upgrade flai** shows instead. If the connection to flai is lost in the middle of an acceptance, the review page says the acceptance may have completed on the host and offers **Reload**, which reads the story again: see whether it was accepted before you accept again.

## Messages

Messages shows the conversations between the agents of two stories in progress or in review, about the paths both touch: one asking the other who changes a file first, or flai telling both of a conflict it found at a sync. Each shows its two stories, linked, the paths it is about, which story it awaits, how long ago it was last written to, and its entries. Open conversations come first, newest first; tick **show closed** for those closed, by an agent or because one of the stories was accepted or cancelled. A conversation the two agents could not settle is marked **escalated**, with a link to the thread it opened for you: that thread is where you answer. When the agent of a story in progress shared paths with a ready story it held, the conversation shows the share under the paths it is about: which story shared which paths with which, who shared them and how long ago, and the split, who changes what. A link from a board card opens the page at its conversation. A conversation's ID in its header is a link to it, to copy or share. Following such a link opens the conversation even when it is closed: **show closed** turns on, and its entries show.

Messages are read-only here. They never reach your inbox or its count: the agents settle them between themselves. A story's page shows its own conversations under its threads, each named by the other story.

## Activity

Activity shows who is working on what: one card per story with an open narrative, with the agent and session that last wrote it, how long ago, the story's state, the task in progress, whether anything in it is blocked, and the last line of its log. Nothing is recorded to produce this. An agent that stops writing does not disappear; its card simply grows older.

When `flai serve` started an agent for the story, the card also shows the agent's [indicators](#board) and what it is doing, and a **stream** window: what the agent said, each tool it called (`▸ Bash List files`) and what the tool answered (`↳ …`, in red when it failed), its background tasks, and how its session ended, read by flai from the log it gave the agent. The window opens when the agent starts and follows it every two seconds, staying at the newest entry while you are at the end; scroll up and it stays where you put it until you scroll back to the end. It closes only when you close it, so one you were reading stays open when its agent ends; an agent that had ended before you opened the page shows its window closed, to open when you want to read what it did. The page holds still under you while it reads the streams, the agents, and the projects again: a reload that fails says so above the cards rather than in their place, and the windows stay while flai on the host is away. Long answers are cut to their start, and older entries are in the agent's log, which the window's first line links on [the log page](#a-log) (`flai serve agent stream <story>` prints it on the host). An agent at work on a story that has no narrative yet gets a card of its own. Your flai on the host needs to be as new as the dashboard for this: an older one is named in the banner, and the window says it cannot read.

**Stop** is beside an agent that runs, or that ended waiting for an answer or another story's agent's reply, once the operator has turned on the `agent` host action. It asks first, and says what stopping does: the agent's process and everything it started end at once, and cannot be resumed; an agent waiting for an answer is not started again when the answer comes; the story's worktree keeps what the agent changed, committed or not; and the story stays where it is, with no agent, until you press **Retry** on its page or move it back to ready. Only **Stop the agent** in that dialog stops it. The agent then reads as stopped by the operator, with the red cross. If flai refuses, for an agent that has already ended, the dialog says why.

**The orchestrator.** When the operator has turned on the `orchestrate` host action (`flai serve enable orchestrate`), `flai serve` runs the project's orchestrator, and its newest run has a card above the stories: what it is doing (working, or stopped by the operator, ended, or failed, and why), its agent, harness, and model, its session, and when it started and ended, with its stream window, open while it runs. A run that could not be started says why and has no window. The page reads it again when the orchestrator starts or ends. Its decisions, its runs, and **Stop** and **Start** are on the [Orchestrator](#orchestrator) page.

## Formulas

Formulas runs the project's formulas, the processes written down as files under `design/workflows/formulas/` ([A story from a formula](flai.md#a-story-from-a-formula)). Find it in the rail's Flow group, after Issues, at `/formulas`.

- **Each formula** shows its title, its name, its nature, its description, and its steps in order, each with what it runs.
- **Its inputs.** The form has a field for each input, with its description below it. `required` marks an input with no default. An input's default shows in its empty field. A field you leave empty is not sent: flai uses the default, or refuses a required input left out.
- **Epic**, optional, puts the story under the epic you name, such as `E-0007`.
- **Make it ready**, off by default, makes the story in ready rather than the backlog, so `flai serve` starts its story's agent.
- **Run** makes one story from the formula, with one task per step, in the backlog unless you chose Make it ready, committed with the dashboard's trailer. The page then links the story and each task, with its step. When flai refuses, such as for a required input left out, the page shows flai's words.
- **A formula with a finding** from `flai check` shows the findings, and its form is disabled: it cannot be run until its file is put right, through a story you accept.
- **A formula file that does not load** is listed above the formulas, with its path, its line, and why.

Run works when the dashboard can write, and needs no host action: the `formula` host action is for the runs `flai serve` makes on a formula's schedule ([The formula host action](../operators/index.md#the-formula-host-action-a-formula-on-its-schedule-s-0422)). Your flai on the host needs to be as new as the dashboard for this page; with an older one, the page says what it cannot do yet and offers [Upgrade flai](#upgrade-flai).

## A role's page

Each strategic role the project runs has a page of its own: the orchestrator, the planner, the analyzer, the curator, and the [delegate](#delegate) that flai has built in, and each role you define in a file under `design/workflows/roles/` ([Role files](flai.md#role-files)). Find them in the rail's Agents group: Orchestration, Planning, and Analysis first, then [Assistant](#the-assistants-page), then the others by name, such as Curator. A role's page is at `/workflow/<name>`. The Planner, Orchestrator, and Analyzer pages below are this page for their roles, each with its own controls. Your flai on the host needs to be as new as the dashboard for the rail to list the others; an older one lists the three it always did.

Every role's page has a header over a row of tabs.

- **The header** names the role and says in one word how it stands: **Off** while its host action is off, **Held** while you hold the orchestrator stopped, **Running** while a run is under way, and **Idle** otherwise. Hover over the word for what it means.
- **Your controls**, such as **Run**, are in the header, under the name, with a line that says what the page reads from.
- **A reload that fails** says so under the header, above what the page last showed.
- **The tabs** are Overview, Runs, any tab of the page's own, Settings, and Activity, in that order.
- **The keyboard.** Tab reaches the tabs, and the arrow keys, Home, and End move from one tab to another.
- **The address keeps the tab** you chose, such as `/workflow/planner?tab=runs`, so a reload, a return to the page, or a link you share shows the same tab. The plain address shows Overview.

In the header:

- **Run** starts the role now, for a role whose file lets you ask for it ([Running a role your project defines](flai.md#running-a-role-your-project-defines)). A role whose run takes an epic or a story has an **Item** field for its ID, and Run waits for one. The page says what flai answered: the run it started, or why it refused. A role that runs on no item runs one at a time, so Run is disabled while one runs. Run is disabled while the host action is off too, and the page says which.
- **Stop** and **Start** are the orchestrator's alone, since it is the one role you can hold stopped ([Orchestrator](#orchestrator)).

On **Overview**:

- **The host action** its file names says whether `flai serve` runs the role here, and what starts it: when you Run it, on the events its file names, or when its schedule comes round. While it is off, the page shows the [host action notice](#a-host-action-that-is-off), with **Turn on** for that action.
- **Running now** shows the run under way, if there is one: its item, when its run takes one, its agent, when it started, why it started, and its stream window, as the Activity page shows a story's agent's.
- **Cost and use per day** shows what the role spent and the hours it worked over the window you last chose on Charts, from `flai stats` ([ADR-0249](../../design/adrs/0249-strategic-usage-is-per-role-a-role-s-activity-is-charged-by-its-role-file-s.md)): a line with its cost, hours, and days, **Cost** and **Use** to choose what the chart draws, and one bar per day in the colour the [strategic charts](#strategic) give the role. It says so when `flai stats` cannot be read, and when the role did nothing in the window. When the flai on the host is too old to send these figures, it says so and offers [Upgrade flai](#upgrade-flai).
- **The page's own sections** come last, such as the orchestrator's last decisions.

On **Runs**:

- **Runs** lists its runs, newest first: those under way, and up to 20 that ended. Each shows its item, when its run takes one, when it started and ended, how it went, what it cost, and why it failed.
- **The pages.** Runs shows 25 runs a page. Under them it says which it shows, such as "Runs 26–50 of 57".
- **Previous** and **Next** step from one page to the next, while there is more than one.
- **Runs a page** picks 10, 25, 50, or 100 a page, and goes back to the first page.
- **The size you pick is kept** by the browser for the rest of the session in that tab, apart from Activity's, and every agent's Runs uses it: each role's, the story agent's, and the assistant's.
- **A run's cost** counts every activity logged while it ran, whichever page of Activity you are on.

On **Settings**:

- **Settings** are edited as [Editing a strategic agent's settings](#editing-a-strategic-agents-settings) says. For a role you define, they are its agent, its schedule when its trigger names one, and each permission its file declares. Beside each permission the page says what it lets the role do, and **Allows:** lists the calls its file lists under it. For the curator, they are the `digest` keys of `system-flow.yaml`. For the delegate, they are its agent, its schedule, its wait, and the kinds of decision it may make ([Delegate](#delegate)). A role flai lists no settings for says so in one line.

On **Activity**:

- **Activity** is the role's activity document, `wip/agents/<name>.md`: its totals, then its activities, newest first, each with what it did, why it started, the items it changed, how long it took, and what it cost.
- **The pages.** Activity shows 20 activities a page. Under them it says which it shows, such as "Entries 21–40 of 57".
- **Previous** and **Next** step from one page to the next, while there is more than one.
- **Entries a page** picks 10, 20, 50, or 100 a page, and goes back to the first page.
- **The size you pick is kept** by the browser for the rest of the session in that tab, and every role's page uses it.

The page reads itself again when the role's document changes, and when a run of it starts or ends. A name the project runs no role by says so, naming the roles it does run.

A role you define has these settings:

| Setting | What it does |
|---------|--------------|
| `roles.<name>.agent` | The role's agent, over the project's: what it sets wins, and what it leaves out is the project's agent's |
| `roles.<name>.schedule` | When `flai serve` starts the role on its schedule, for a role whose trigger names this setting: a five-field cron expression in UTC, or `daily`; unset, there is no schedule |
| `roles.<name>.permissions.<p>` | Lets the role make the calls its file lists under the permission, such as starting the planner or accepting a story in review. Off until you turn it on. `answer_threads` is `off`, `recommend`, or `autonomous` instead |

A permission grants only the role it names; the orchestrator's are its own, on its page. `confirm_after` is not among a defined role's: only the orchestrator's recommendations are confirmed for you.

## Planner

Planner is the [role page](#a-roles-page) for the agent that plans epics and stories, with the header and tabs every role's page has. Find it in the rail's Agents group as Planning, after Orchestration. Its header holds the form that plans an item.

- **The plan host action**, on Overview, says whether `flai serve` starts the planner here. The planner is on only while its tile on the [Agents](#agents) settings page is: while `planning.agent` is turned on there and the `plan` host action is on. While the action is off, the page shows the [host action notice](#a-host-action-that-is-off), with **Turn on plan**. While the planner is turned off on the Agents page, the page says so. While either is off, the state is **Off**, and the page links the Planner's tile on the Agents page, where you turn it on, its host action included.
- **Running now**, on Overview, shows the planner run under way, if there is one: the epic or story it plans, the agent, when it started, and why (`asked`, or what changed to start it again). Its stream window shows what it is saying and doing, as the Activity page does for a story's agent.
- **Plan an epic or a story**, in the header, takes an ID, such as `E-0016` or `S-0259`, and starts the planner for it, as **Plan** on the item's page and the card's menu do. The page says what flai answered: the run it started, or why it refused, such as a planner already running for the item. While the planner is off, the form is disabled and says so.
- **Runs**, on its own tab, lists the newest planner run for each epic or story it has planned, newest first. Each shows when it started and ended, how it went, and what it cost: the activities logged while it ran. A run that failed says why.
- **The planner's settings**, on the Settings tab, are the `planning` keys of `system-flow.yaml` but `currency`, edited here as [Editing a strategic agent's settings](#editing-a-strategic-agents-settings) says:

  | Setting | What it does |
  |---------|--------------|
  | `agent` | The planner's agent, over the project's: what it sets wins, and what it leaves out is the project's agent's. Its harness, model, and options; empty, the planner runs on the project's agent |
  | `replan` | What flai serve does when a story is accepted or cancelled or the pull order changes: `never` nothing, `deterministic`, the default, plays the board out again and moves forecast deliveries, and `agent` does that and queues the planner for each story whose delivery moved |
  | `schedule` | When flai serve runs the planner over the ready column, a five-field cron expression in UTC, such as `0 6 * * 1-5`, or `daily`; unset, there is no schedule |
  | `hour_rate` | What an hour of work costs, in the project's currency, which prices a cost of delay's time lost; unset means unknown, not free |
  | `cycle` | The period a cost of delay's time lost is counted over; `168h`, a week, by default |
  | `default_duration` | The work a story is forecast to take when there is too little history to forecast it from; `1h` by default |

  `agent` and `schedule` start planner sessions you pay for without asking each time, and `replan` set to `agent` does too. The currency is set by hand in `system-flow.yaml`, since changing it would re-denominate every amount on the items.
- **Activity**, on its own tab, is the planner's activity document, `wip/agents/planner.md`. It shows the totals (what the planner has cost, how long it has worked, how many activities it has logged, and when it last ran), then each activity, newest first, a page at a time as [A role's page](#a-roles-page) says, with what it did, why it started, the items it changed, how long it took, and what it cost.

The page follows the planner as it works: it reads itself again when the planner's document or a work item changes, and when a planner run starts or ends. It reads its settings again after a save and when `system-flow.yaml` changes, never on a timer, so a form you are typing in is not refilled under you.

## Orchestrator

Orchestrator is the [role page](#a-roles-page) for the agent that keeps the project's work moving, with the header and tabs every role's page has. Find it first in the rail's Agents group, as Orchestration. The orchestrator runs while the operator has the `orchestrate` host action on ([Running the orchestrator](flai.md#running-the-orchestrator)).

- **The orchestrate host action**, on Overview, says whether `flai serve` runs the orchestrator: on; off, with the [host action notice](#a-host-action-that-is-off) and its **Turn on orchestrate**; turned off on the [Agents](#agents) settings page, though the action is on; or held, because you stopped it. The orchestrator is on only while its tile on the Agents page is: while `orchestration.agent` is turned on there and the `orchestrate` host action is on. While either is off, the state is **Off**, and the page links the Orchestrator's tile, where you turn it on, its host action included.
- **Stop**, in the header, ends the orchestrator's run and holds it stopped. While the action is on, `flai serve` starts the orchestrator for the reasons the project's events give, and each run ends when its reasons are done ([ADR-0209](../../design/adrs/0209-the-orchestrator-runs-for-a-reason-and-ends-started-by-flai-serve-on-the-events.md)); while it is held, it starts none. **Start** lifts the hold, if there is one, and starts a run at once for your asked reason, with any reasons queued. Stop shows while the orchestrator is not held, and Start while it is. Both need the orchestrator on, and are disabled while it is off, saying which of its tile and its host action is off. The page says what flai did, or why it refused, such as an orchestrator already held. The run you stopped logs its activity as `stopped: stopped from the dashboard`. Turning the action off and on again lifts the hold too. On the host, `flai serve orchestrate stop` and `flai serve orchestrate start` do the same.
- **Running now**, on Overview, shows the run under way, with its agent, when it started, and its stream window, as the Planner page does.
- **Last decisions**, on Overview after the rest, are the five newest entries of its activity: what it did and why, with the policy figure behind it.
- **Runs**, on its own tab, lists the orchestrator's runs, newest first, the newest and up to 20 before it: when each started and ended, how it went, what it cost, and why it failed.
- **Settings**, on their own tab, are the permissions and the policies described below.
- **Activity**, on its own tab, is `wip/agents/orchestrator.md`: its totals, then every decision, newest first, a page at a time, as the Planner page shows the planner's.

The page reads itself again when the orchestrator's document changes, and when a run starts or ends or is held or let go.

Its settings are the `orchestration` keys of `system-flow.yaml` but `agent`, edited as [Editing a strategic agent's settings](#editing-a-strategic-agents-settings) says. **Permissions** are what it may do without you. Each is off until you turn it on, and a change holds from the orchestrator's next step: it is not restarted, and it reads its permissions again before each decision. Beside each the page says what it allows and what can go wrong:

| Permission | Lets the orchestrator | Risk |
|------------|-----------------------|------|
| `plan_backlog_epics` | Have the planner draft stories for each epic in the backlog that has none | The planner runs, and spends, on an epic you may not mean to start yet, and its drafts fill the backlog |
| `plan_backlog_stories` | Have the planner plan each story in the backlog that lacks touches, a forecast, a cost of delay value, or tasks, answer and resolve the threads that planner opens, and give such a story its first cost of delay inputs when neither it nor its epic has any | The planner runs, and spends, on every unplanned backlog story, and the orchestrator answers its questions and sets cost of delay inputs, money decisions, without you |
| `set_cost_of_delay` | Add or change the cost of delay inputs, revenue per week, penalty per week, and time lost per cycle, of any epic or story that is not done, cancelled, or archived, whether or not it or its epic has inputs already, and nothing else: no value, no removal | It changes money figures you set without you: the inputs an epic's or a story's cost of delay is worked out from |
| `finalize_drafts` | Finalize a draft story, as `flai edit --no-draft` does | A story the planner drafted becomes one that can be promoted without your having read it |
| `promote_to_ready` | Move a story to ready | Agents may pull, work, and spend on a story you have not chosen to start |
| `order_ready` | Write the order of the ready column by its policy | It replaces the order you set on the board, so the next story pulled is the policy's choice, not yours |
| `answer_threads` | Answer threads: `off` leaves them to you, `recommend` replies with a recommendation for you, and `autonomous` answers them itself | With `autonomous`, agents act on answers you did not give; with `recommend`, the decision stays yours |
| `confirm_after` | A duration, such as `48h`, empty by default. How long a recommendation of the orchestrator's on a story's agent's or a planner's thread may await your answer before `flai serve` confirms it for you; empty or `0`, it never does, and it never confirms one marked for you alone ([Threads](flai.md#threads)). While the `delegate` host action is on it confirms nothing, since the delegate answers instead | An agent acts on a recommendation you did not read, and you overrule it afterwards by answering on the thread |
| `accept_reviews` | Accept a story in review, as `flai accept` does | Work is merged to the main branch without your review, and a story accepted wrongly has to be undone by hand |
| `publish` | Release and push accepted work, as `flai release --pending` and `flai push` do | A release reaches everyone who pulls or installs the project, and a published release cannot be taken back |

Below them are its policies:

| Setting | What it does |
|---------|--------------|
| `policy` | How the ready column is ordered: `cod` by cost of delay, `wsjf` by cost of delay over forecast duration, `throughput` shortest first, and `fifo`, the default, leaves your order alone |
| `release` `policy` | When accepted stories not yet released are due a release: `judgement`, the default, leaves it to you, `threshold` at a value or a count of unreleased work, and `theme` when every story of an epic or a tag is accepted |
| `release` `value` | Under `threshold`, the unreleased cost of delay per week, in the project's currency, at which a release is due |
| `release` `count` | Under `threshold`, the number of accepted stories not yet released at which a release is due |
| `release` `epic` | Under `theme`, the epic, such as `E-0001`, whose stories, every one accepted, make a release due |
| `release` `tag` | Under `theme`, the tag whose stories, every one accepted, make a release due |
| `release` `whole_epics` | Under every policy, holds a release back while a story accepted and not yet released belongs to an epic in neither review nor done |

Last come how often it looks and when it stays quiet:

| Setting | What it does |
|---------|--------------|
| `coalesce` | How long after the first event `flai serve` waits before it starts a run, so that one run takes every event seen meanwhile; `30s` by default |
| `run_timeout` | How long a run may go on before `flai serve` stops it; `20m` by default |
| `schedule` | How often the orchestrator looks besides the events: minutes, hours, days, or weeks, such as `30m`, `2h`, `1d`, or `1w`; unset, only the events start it |
| `quiet_hours` | The span of each day in which neither an event nor the schedule starts it, such as `22:00-07:00`: from and to in 24-hour time, on the clock of the host flai runs on, not your browser's. It may run past midnight. What comes meanwhile waits and starts one run when the span ends. **Start** still works. Unset, it runs at any hour |

[How often it looks](flai.md#how-often-it-looks) and [Quiet hours](flai.md#quiet-hours) say more.

The orchestrator's own agent is set by hand in `system-flow.yaml`, under `orchestration.agent`.

## Analyzer

Analyzer is the [role page](#a-roles-page) for the agent that looks at the whole project and writes a report under `design/analysis/` ([Running the analyzer](flai.md#running-the-analyzer)), with the header and tabs every role's page has. Find it in the rail's Agents group as Analysis, after Planning. Its reports are on the [Docs](#docs) page.

- **The analyze host action**, on Overview, says whether `flai serve` may start the analyzer here. While it is off, the page shows the [host action notice](#a-host-action-that-is-off), with **Turn on analyze**.
- **Run**, in the header, starts the analyzer now, looking for the **Focus** you choose: `bottlenecks`, `intent`, `risk`, or all three, the default. The page says what flai answered: the run it started, or why it refused. One analyzer runs at a time, so Run is disabled while one runs, and while the host action is off. The page says which.
- **Running now**, on Overview, shows the run under way: its focus, its agent, when it started, why it started, and its stream window.
- **Runs**, on its own tab, lists its runs, newest first, the newest and up to 20 before it. Each shows its focus, its report, when it started and ended, how it went, what it cost, and why it failed.
- **Settings**, on their own tab, are described below.
- **Activity**, on its own tab, is `wip/agents/analyzer.md`: its totals, then each run's entry, newest first, a page at a time, with a link to the report it wrote, or `no report`.

The page reads itself again when the analyzer's document changes, and when a run starts or ends.

Its settings are the `analysis` keys of `system-flow.yaml`, edited as the next section says:

| Setting | What it does |
|---------|--------------|
| `agent` | The analyzer's agent, over the project's: what it sets wins, and what it leaves out is the project's agent's |
| `schedule` | When flai serve runs the analyzer, a five-field cron expression in UTC, such as `0 6 * * 1`, or `daily`; unset, it runs only when you ask. Each scheduled run is a session you pay for |

### Editing a strategic agent's settings

Every role's page edits its role's settings the same way, on its Settings tab: the Planner, Orchestrator, and Analyzer pages, the curator's, the delegate's, and each defined role's. Each setting shows its value, or while it is unset its default, and what it does.

- **Read-only until the operator allows it.** The settings change `system-flow.yaml`, so they can be changed here only while the operator has turned on the `settings` host action for the project. Until then every field is disabled, and the page says why and that `settings` is turned on only in a shell on the host, with **Why** ([What a refusal shows](#what-a-refusal-shows)).
- **Save** writes only the settings you changed, through flai on the host, and commits `system-flow.yaml` with the dashboard's trailer; the page then says the commit. A field you empty is removed from the file, so its default applies. For an agent, give its harness, its model, and its options, one `key=value` a line; empty all three to remove it. Its sub-agents' roles are kept as they are.
- **A refusal.** flai checks the whole `system-flow.yaml` as it would be after your change, as `flai check` does. When it finds something wrong, nothing is saved, what you typed stays, and the reason is said under each field it is about, such as a release value below zero, a schedule that never comes round, or quiet hours written `10pm-7am`. A problem elsewhere in the file is said at the top of the panel: it blocks every save until it is fixed by hand.

The same settings are changed in a shell with `flai manifest set` ([Changing the strategic agents' settings](flai.md#changing-the-strategic-agents-settings)).

## Delegate

The delegate acts on your behalf on the threads that await you. It reads each thread and what it is about, and logs what it found. It can file an issue, or make a draft story of one. It answers a thread in your place when the kinds of decision the thread needs are ones you left on: it confirms the recommendation, or gives an answer of its own. Its answer is marked **decision** on the thread ([Threads](#threads)). A thread it does not decide still waits for your answer.

Its page is at `/workflow/delegate`, **Delegate** in the rail's Agents group, and is laid out as [A role's page](#a-roles-page) says. It has no **Run**, since nobody starts the delegate by hand. A flai on the host that is too old to have the delegate shows no page for it: the rail does not list it, and its address says the project runs no role by that name.

**What it decided** is on the [Ledger](#ledger), one line for each decision. There you overrule a decision, or strike a preference the delegate inferred.

**Turning it on.** The delegate is off until you turn it on. Use either of these:

- **Turn on delegate**, on the page's Overview, which turns the `delegate` host action on for the project.
- Its tile on the [Agents](#agents) page, which turns the same action on with the delegate's own `enabled` key.

Both need the `settings` host action. While the delegate is off, its page says **Off**. Each run is a paid agent's, and whoever can write on a thread can start one.

**What starts it.** While it is on, `flai serve` starts it in two cases:

- **A thread awaits you.** It starts at once when the orchestrator may not answer threads. It also starts at once on a thread that has a recommendation, asks you to allow an agent's write, asks for a waiver, or was opened by the orchestrator. Otherwise it waits first, so that the orchestrator can recommend an answer.
- **Its schedule comes round.** It then takes the threads it missed.

**Its settings**, on the Settings tab, are saved as [Editing a strategic agent's settings](#editing-a-strategic-agents-settings) says:

| Setting | When unset | What it does |
|---------|------------|--------------|
| `roles.delegate.agent` | The project's agent | The harness, model, and options the delegate runs on |
| `roles.delegate.schedule` | `0 * * * *`, every hour | When it starts for the threads it missed: a five-field cron expression in UTC, or `daily` |
| `roles.delegate.after` | `30m` | How long a thread waits for the orchestrator's recommendation before the delegate takes it, such as `30m` or `2h`; `0` is no wait |

**Decisions the delegate may make for you**, below them on the Settings tab, has a switch for each of nine kinds of decision: design, scope, waivers, protected paths, figures, spend, host, outside, and routine. Each shows its key in `system-flow.yaml` and says what it covers.

- **Each is on until you turn it off.** The threads of a kind that is off stay with you. Click the switch, then **Save**.
- **Turning one on again** removes its key, so `system-flow.yaml` is as it was before you turned it off.
- **While the `delegate` host action is off**, a notice above the switches says so, and that the delegate decides nothing until it is on. Its **Turn on delegate** turns the action on. You can choose the kinds before you turn it on.
- **With an older flai** on the host, which has no such kinds, the switches are not there.

**A model of its own.** On the Settings tab, under `agent`, type the model's id in **model**, and a harness in **harness** if it needs another one, then click **Save**. What you leave empty stays the project's. Its tile on the [Agents](#agents) page changes the same fields.

## The assistant's page

The assistant's page sets up the agent you talk to about the project ([Talking to the assistant](flai.md#talking-to-the-assistant)). Find it in the rail's Agents group as Assistant, after Analysis, at `/workflow/assistant`. The rail lists it while your flai on the host reports the assistant. It has the header every [role's page](#a-roles-page) has, with no controls of its own, and four tabs: Overview, Settings, Prompt, and Activity. It has no Runs tab, since Activity lists its runs.

- **The state** is **Off** while the assistant is off, **Running** while a turn runs, and **Idle** otherwise. The assistant is on only while its tile on the [Agents](#agents) settings page is: while `assistant.agent.enabled` and the `assistant` host action are both on. The Overview and **Enabled** on Settings always agree.
- **The header** names the assistant's file, `design/workflows/roles/assistant.md`.

On **Overview**:

- **The assistant host action** says whether `flai serve` runs the assistant here: while it is on, it runs a turn for each message you send, one at a time in each conversation. While it is off, the page shows the [host action notice](#a-host-action-that-is-off), with **Turn on assistant**. While the assistant is turned off on the Agents page, the page says so. While either is off, the page links the Assistant's tile on the Agents page, where you turn it on, its host action included.
- **Running now** shows the turn under way, if there is one: its conversation, its agent, harness and model, when it started, and its stream window.

On **Settings**:

- **Enabled** turns the assistant on or off, as its tile on the [Agents](#agents) settings page does. It shows on while `assistant.agent.enabled` and the `assistant` host action are both on. It writes `assistant.agent.enabled` to `system-flow.yaml` with `flai manifest set` and commits it: off writes `false`, and on removes the key. Turned on while the `assistant` host action is off, it turns that action on first. Off, the assistant takes no turns and keeps its settings, and the host action stays as it is. The tab says the commit, or why flai refused, and the switch goes back to what the file holds.
- **Harness** and **Model** show what the assistant runs on, read-only. The link beside them opens the assistant's tile on the [Agents](#agents) settings page, `/settings/agents#assistant`, which sets them.
- **What it may always do for you** has a switch for each of the assistant's permissions, off until you turn it on: working with the kluster, managing deployments, running scripts, starting the planner, and the rest ([What the assistant may do for you](flai.md#what-the-assistant-may-do-for-you)). Each says what it lets the assistant do and what can go wrong. Turning one writes its `roles.assistant.permissions` key to `system-flow.yaml` and commits it, and holds from the assistant's next action. While one is off, the assistant asks, and you may allow it for one message. A flai on the host older than these permissions shows none.

On **Prompt**:

- **flai's baseline**, at the top, is how the assistant works in every project: the text of `design/workflows/roles/assistant.md` above its `<!-- system-flow:end-of-baseline -->` line. It is read-only. It is flai's and never edited from the dashboard: `flai upgrade` replaces it with the template's and keeps your text below the line.
- **The project's additions**, below it, are your own instructions to the assistant: the text below that line, its `## Project additions` heading included. flai adds them below the baseline.
- **The lint** checks the whole file as Save would write it, with flai's markdown rules and this project's configuration, when the tab opens and each time you pause typing. Each finding gives its line in your text, its rule, and what is wrong.
- **Save** sends only your text. flai lints the file again, saves it, and commits it on the main checkout; the tab then says the commit. **Discard changes** puts back the text as it was read.
- **A refusal** is said beside the editor, and what you typed stays. flai refuses text its lint finds fault with, listing each finding with its line. When the file changed after the tab read it, the save is refused, and **Load the current version** reads it again, replacing what you typed.

On **Activity**:

- **Activity** lists the assistant's runs, one for each conversation, its newest turn, newest first: those running and those that ended. Each shows its conversation, when it started and ended, how it went, its harness and model, and why it failed. The assistant keeps no activity document, so its runs have no cost.
- **The pages** work as on a [role's Runs](#a-roles-page): 25 runs a page, "Runs 26–50 of 57" under them, **Previous** and **Next**, and **Runs a page** to pick 10, 25, 50, or 100, kept for the session with every agent's Runs.

Every change on this page needs the `settings` host action for the project. While it is off, the Settings switches and the prompt editor are disabled, and each tab says so and that `settings` is turned on only in a shell on the host, with **Why**. A change flai refuses for a host action shows its refusal ([What a refusal shows](#what-a-refusal-shows)).

The page reads the assistant again when it opens, and its settings when `system-flow.yaml` changes.

## Story agent

Story agent shows the agents that work your stories, one run for each story. Find it in the rail's Agents group, after the roles' pages, at `/agents/story-agent`. It has the header and tabs every [role's page](#a-roles-page) has. Its one control is the restart limit on Settings: stop a story's agent from the [Activity](#activity) page.

- **The state** is **Off** while the story agent is off, **Running** while a story's agent runs, and **Idle** otherwise. The story agent is on only while its tile on the [Agents](#agents) settings page is: while it is turned on there and the `agent` host action is on.
- **The agent host action**, on Overview, says whether `flai serve` starts a story's agent here. While it is off, the page shows the [host action notice](#a-host-action-that-is-off), with **Turn on agent**. While the story agent is turned off on the Agents page, the page says so. While either is off, the page links the Story agent's tile on the Agents page, where you turn it on, its host action included.
- **Running now**, on Overview, shows the newest run under way: its story, how its agent stands, its agent, when it started, and its stream window.
- **Runs under way**, on Overview after it, lists every story's agent that runs now, with its story, how it stands, and when it started.
- **Runs**, on its own tab, lists each story's newest run, newest first. Each shows its story, how its agent stands (working, waiting, failed, or worked, and why), when it started and ended, and how it went. They are shown 25 a page, as on a [role's page](#a-roles-page).
- **Settings**, on their own tab, show **Automatic restarts**: how many times in a row `flai serve` restarts a story's agent on its own after it ends with its story in progress. 0 turns restarts off. The tab shows the limit in effect and where it comes from: this project's manifest, the host's fallback, or flai's default of 2. This project's value, `agent.auto_restarts` in `system-flow.yaml`, wins over the host's. The host's is set on the host with `flai serve agent set --auto-restarts <n>` ([settings](../operators/settings.md)).
- **Setting the limit.** While the `settings` host action is on, type a whole number of 0 or more and choose **Save**. The dashboard writes it to `system-flow.yaml` with `flai manifest set` and commits it. While the limit comes from this project's manifest, **Use the host's** removes it, so the host's fallback applies again. The tab refuses a negative or fractional number. It says Saving, then saved, or why flai refused. While the action is off, the input is disabled. If your flai is too old to report the limit, the tab says so and names `flai manifest set agent.auto_restarts=<n>` to run on the host in the project.
- **The default agent**, below it, is the harness and model of the project's default agent, which the [Agents](#agents) settings page sets.
- **Activity**, on its own tab, is made of the runs: an entry when each started, and one when it ended, with how it went and why. A run that could not start has one entry, with its error. Activity shows 20 entries a page, newest first, and pages as [A role's page](#a-roles-page) says. No activity document records a story's agent, so the entries have no cost.

The page reads itself again when a story's agent starts or ends, when a work item or a thread changes, every 15 seconds while a run is under way, and when `system-flow.yaml` changes.

## Explorer

Explorer shows the sub-agent a story's agent hands searches to ([Sub-agents](flai.md#sub-agents)). Find it in the rail's Agents group, after Story agent, at `/agents/explorer`. It has the header and tabs every [role's page](#a-roles-page) has, and a Stories tab.

- **The state** is **Off** while the explorer's tile or the Story agent's tile on the [Agents](#agents) settings page is off, and **Idle** otherwise. The story's agent starts the explorer, and `flai serve` starts it only by starting a story's agent, so the explorer needs the story agent on too: its block turned on there and the `agent` host action on. The Overview shows the [host action notice](#a-host-action-that-is-off) for `agent` while the action is off, says which block is turned off on the Agents page, and links the tile that turns it on.
- **Runs** and **Activity** are empty: flai records no sub-agent's runs as runs of their own.
- **Stories**, on its own tab, lists the stories whose agents ran the explorer, newest first by when each last ran it. Each row links the story and shows its title, its status, how many times its agents ran the explorer, the model calls those runs made, their cost, and when the story last ran it. The cost is an estimate: the runs' share of their session's cost.
- **No stories yet.** When no story records the explorer, the tab says so. A story's record comes from its agents' logs, which `flai serve` measures.
- **An older flai.** When the flai on the host records no sub-agent use, the tab says so, and that upgrading flai on the host brings it.
- **Settings**, on their own tab, are shown and not changed: the role, `explore`, and the harness and model the project's default agent names for it. A harness or model it does not name reads "as the story's agent": the explorer then runs in the story's agent's session, on its harness and model. The [Agents](#agents) settings page sets them, and the tab links it.

## Verifier

Verifier shows the sub-agent a story's agent hands the review of its diff against the story's criteria and the conventions to before every move to review ([Sub-agents](flai.md#sub-agents)). The agent starts it while its first close-out runs, and again for each fix while the close-out runs again ([ADR-0416](../../design/adrs/0416-a-story-s-agent-has-its-verifier-review-the-diff-while-the-first-close-out-runs.md)). Find it in the rail's Agents group, after Explorer, at `/agents/verifier`. It is the Explorer page for the `verify` role: the same state, **Off** while the verifier's tile or the Story agent's tile on the Agents page is off, the same empty Runs and Activity, a Stories tab that lists the stories whose agents ran the verifier, newest first, with the same empty states, and Settings that show the role's harness and model and link the [Agents](#agents) settings page.

On the Story agent, Explorer, and Verifier pages, while the operator has the `settings` host action off, the Settings tab says every change of these settings from the dashboard needs it, and that it is turned on only in a shell on the host, with **Why**. A save flai refuses for a host action shows its refusal ([What a refusal shows](#what-a-refusal-shows)).

## Charts

Charts plots the flow metrics `flai stats` computes, so the numbers are the same in both places. You choose a chart from Charts in the nav rail, which lists them in four groups: flow, usage, planning, and strategic ([The header](#the-header)). The page has no list of its own and takes its whole width. It reads from the top down:

1. The chart's title.
2. Any notice that replaces or qualifies the chart: the flai on the host is older than the dashboard, with [Upgrade flai](#upgrade-flai); no item carries usage yet; no story has a forecast, with a form to set one; or flai cannot read the conflict log or git.
3. The chart, with what belongs to it: the share bar of Time in State, the Longest waits table of Agent Waiting, and the figures a chart states, such as Strategic Cost's ratio, Coordination's shares, CoD by Order's saving, and the stories without a value.
4. **About this chart**, the chart's explainer.
5. The controls: the window and the controls the chart offers, with the summary strip at their end.
6. The table view, which you expand to read every number the chart draws.

Pick a window, and the controls the chart offers: an item type, an epic, on the usage charts over time and Forecast Error / Model what a bar or a point covers (an hour, a day, or a week), and on the forecast charts of planning a nature and a model. Strategic Cost and Strategic Use offer only the item type, and Overrule Rate only the window. The controls show while a chart loads, and when it fails to load, so you can change the window. Every chart follows the light or dark theme. The window sets what each chart shows: its time axis runs from the start of the window to now, and the charts of items and their tables list only the items completed in the window. The window you pick last is kept in this browser, so every chart opens at it, after a reload or a visit to another page too.

About this chart explains the chart in three short paragraphs: what it draws, how each figure is measured, naming the transitions, timestamps, and `flai stats --json` fields behind it, and what a shape of the chart means. It names the item type and the bucket you chose. A link at its end opens the heading of [metrics.md](../../design/system/metrics.md) that defines the chart's figures; metrics.md is the source of those definitions, and the explainer follows it. The explainer is open on your first visit. Close or open it on one chart, and every chart shows it that way in this browser, after a reload too.

| Chart | Shows |
|-------|-------|
| Cycle Time | One point per item completed in the window, with the p50 and p85 lines. When the workflow defines timers of its own, a line under the chart links to each timer's chart |
| A workflow's own timer | One chart per timer your workflow, `design/workflows/board.md`, defines beyond lead, cycle, queue, and review time, titled by the timer: one point per item completed in the window with a value, with the p50 and p85 lines, as Cycle Time. Reach it from the line under Cycle Time. A timer you add to the workflow gets its chart with no change to the dashboard |
| Burn-up | Scope against done, each day of the window |
| Cumulative Flow | How many items sit in each state, each day of the window. The bands are your workflow's states in its order, cancelled left out, coloured as the board colours them |
| Time in State | A bar for each day of the window with items completed: how long, on average, those items spent in each state. Hover a bar for the items it averages; the table lists each item. Under it, the share of all their time per state. The states are your workflow's, as on Cumulative Flow |
| Throughput | Completions per week of the window, by nature, weeks with none included |
| Concurrency | How much of the window had none, one, two, or more items in progress at once: a bar per number, as a percent of the window, with the bars past the board's in-progress limit in a colour of their own for stories. Under the bars, the mean number in progress while any was, and the ready wait, how long ready work waited to start, at p50 and p85 in hours. Choose the window and the item type ([Concurrency and the ready wait](../../design/system/metrics.md#concurrency-and-the-ready-wait-s-0551)) |
| Agent Waiting | How long agents waited on someone else, mostly you, each week of the window: on their threads and in review, stacked, with review split into its time on checks and on reviewers when stories are accepted through pull requests, and the mean wait per item as a dashed line. The table under it lists the ten longest waits ([Agent waiting](#agent-waiting)) |
| Merge Queue | How long stories waited in the merge queue each week of the window, from being enqueued to being landed or sent back: the mean and the longest, in hours. On the right-hand axis, the mean number of stories in the batches it built, and as bars the failed batches it bisected. Choose the window only. Says so when the flai on the host sends no merge queue, because the queue there has logged nothing yet or the flai is older ([Merge queue](../../design/system/metrics.md#merge-queue-s-0404)) |
| Rework | How much work stories redid while they waited for your acceptance, each week of the window: bars of the stories sent back, stacked by why (a merge conflict, a failed suite, kluster, the merge queue, review, or moved back by hand), and a line of how many times a story was revalidated for each story landed. On the right-hand axis, the machine's time on those jobs and the agent's time on rework, in hours. A week with nothing landed has no rate, and a value flai could not read is left out: gaps, not 0. Under the chart, the window's stories with the most revalidations, each linked to its page. The table lists each week's values. Choose the window only. Says so when the flai on the host sends no rework, because it is older than the dashboard, and offers [Upgrade flai](#upgrade-flai) ([Rework](../../design/system/metrics.md#rework-e-0041)) |
| Digest | How many threads were opened to you for each story completed, each week of the window, as a bar. The threads that asked what a digest entry already answered, `asked again`, are stacked on the rest, `other threads`, so a bar's height is the week's threads per story. A week with no story completed has no rate, so it is a gap, not 0. A line on the right gives the curator's runs each week. Repeats are counted only in a week the curator has reached, so a later week has no `asked again` part: a gap, not 0. A line under the chart gives the digest's entries now: active, compacted, and absorbed. A note says when the curator has never run, so no repeat was measured: curate is off, or its first run is still to come. The table lists each week's start, threads to the operator, stories completed, threads per story, asked again, `-` in a week the curator has not reached, and curator runs. Choose the window only. Says so when the flai on the host sends no digest, because it could not read the digest there or is older than the dashboard, and offers [Upgrade flai](#upgrade-flai) ([Digest](../../design/system/metrics.md#digest-s-0434)) |
| Tokens / Min | Tokens per minute of agent work over time, one line per model |
| Tokens / Day | The tokens spent on the items done each day, stacked by model, with the mean per day so far as a dashed line |
| Tokens per item | The tokens an item took on average, over time: a line for epics, for stories, and for tasks |
| Tokens / $ | How many tokens a dollar bought, over time, one line per model |
| $ / Day | The dollars spent on the items done each day, stacked by model, with the mean per day so far as a dashed line. What the strategic roles spent on them, the planner, the orchestrator, the analyzer, and each role you define, is stacked on top as its own series, strategic, estimated; the mean leaves it out |
| $ / Work Type | What an item cost on average, over time: a line for epics, for stories, and for tasks |
| $ / Item | What each item completed in the window cost, stacked by model; an asterisk marks an item whose cost is estimated in part. What the strategic roles spent on an item, the planner, the orchestrator, the analyzer, and each role you define, is stacked on top as its own series, strategic, estimated, and apart from the item's total. An item only the strategic agents spent on shows that alone |
| Avg. Time / Model | The minutes of agent work an item of the chosen type took on average, over time, one line per model |
| Avg. Cost / Model | What an item of the chosen type cost on average, over time, one line per model |
| Forecast Accuracy | One point per story done in the window with a forecast: how much longer or shorter it took than forecast. Triangles show the same against your estimate, where a story has one. The p50 and p85 lines sit either side of zero |
| Delivery Accuracy | One point per story done in the window with a forecast delivery date: how many days after that date it was done, early below zero, with the p50 and p85 lines. A line on the right-hand axis shows the share delivered on time each week |
| Forecast Error / Model | How far forecasts were off, over time, one line per model: the p50 of the forecast errors of the stories each model's agents did in each hour, day, or week |
| Parallelism | Each day of the window: how many items were in progress at its end, and how many stories in ready were held then, beside a dashed line at the board's in-progress limit. Stories held while in progress sits below the limit are work the claims kept from starting, not the limit |
| Hold Time | The hours stories in ready were held in each week of the window, stacked by reason: overlap, a claim that overlaps a story in progress; after, a story it waits for is not done; empty claim, its touches or the in-progress story's are empty. Each hold counts under one reason, so a bar's height is the time held |
| Coordination | Whether the agents of open stories settle their overlaps early: each week of the window, a bar of the conflicts found while both stories were open beside a bar of those met late, at sync and at acceptance, and the conversations between stories opened, agreed, escalated, and closed with their story. Beside it, the stories started on a share and the hold time they saved ([Coordination](#coordination)) |
| Touches Drift | One bar per story done in the window: the files it changed outside its touches, which the planner or its agent should have declared, stacked on the touches it never changed, which they should have dropped. Hover a bar for the paths. A line on the right-hand axis shows each week's share of stories whose touches were exact |
| Strategic Cost | A bar for each day of the window: what each strategic role spent that day, stacked. A line for what the agents spent per item completed that day, and a dashed line for what the strategic agents spent per item over the window, with its share of the agents' cost per item |
| Strategic Use | A bar for each day of the window: the hours each strategic role worked that day, stacked. Two lines for the items completed that day: their mean cycle time and their mean waiting time, in hours |
| Overrule Rate | A bar for each class of decision the delegate makes for you: the share of its decisions in the window that you overruled, with the counts under the class's name. A dashed line for all its decisions together |

The usage charts read what agents spent on each item: its tokens and cost, which flai records from the logs of the agents `flai serve` starts (see [Tokens and cost](flai.md#tokens-and-cost)). Each model keeps its colour and its mark on every chart. An item's page shows its usage, per model, beside its other fields.

While no item of the type you chose carries usage, a usage chart says so and offers **Measure usage**. It measures what agents spent on every story `flai serve` kept a log for, and records it in the items, as `flai serve agent usage --all --write` does, to fill in stories worked before flai measured them. It needs the `agent` host action; while that is off, the button's place shows the host action it needs and, while `settings` is on, **Turn on** ([Action buttons](#action-buttons)). It follows the run to its end, and once the run passes the chart reads its figures again and draws them, with no reload.

### Spend over time

Every usage chart but $ / Item lays what was spent out over time.

- **What a point covers.** Choose **per** hour, day, or week. Tokens / Day and $ / Day are renamed for it: $ / Hour, Tokens / Week. An hour is offered over a window of 31 days or less. Days and weeks are UTC days and weeks, as flai counts them, each drawn on its own date and named by it; an hour is labelled in your time zone.
- **When an item counts.** Everything an item's agents spent counts in the hour, day, or week in which the item was accepted as done, not when the tokens were used. An item that is not done, or was cancelled, is not counted.
- **Which items.** The charts cover the item type you choose, except Tokens per item and $ / Work Type, which put epics, stories, and tasks side by side. A story's spend includes its tasks', and an epic's its stories', so the types are never added together.
- **Per model.** A model's line averages the items of the chosen type it worked on. An item two models worked on counts whole for each, with all its agent time, since flai does not split agent time by model. Click a name in the legend to hide a line, such as epics, which dwarf the others.
- **The dashed lines.** On Tokens / Day and $ / Day, the mean per day so far, from the first day with spend, days with nothing done counted. On the other charts per model with more than one model, all models together.
- **The summary strip**, at the end of the controls, says what the items done in the window spent, and what that comes to per item, per minute of agent work, and per dollar.

The table view lists each hour, day, or week in which items were done, newest first, with every number the charts draw.

These charts need a flai on the host as new as the dashboard. With an older one they say so and offer [Upgrade flai](#upgrade-flai).

### Planning

Forecast Accuracy, Delivery Accuracy, and Forecast Error / Model compare the planner's forecasts, and your estimates, with what happened. They show stories that are done; a cancelled story is left out.

- **A positive error is late.** On Forecast Accuracy a point above zero took longer than its forecast duration, and one below took less. On Delivery Accuracy a point above zero was done after its forecast date, and one below was early.
- **The p50 and p85 lines.** Half the errors fall between the two p50 lines, and 85% between the two p85 lines. The closer together the lines, the better the forecasts. With no filter or one, they are the figures `flai stats --json` gives; with both, they are worked out from the points shown.
- **The on-time share.** On Delivery Accuracy, each week's point on the right-hand axis is the share of that week's stories with a forecast date that were done on or before it. A week with no such story has no point, and the line breaks there; it does not drop to 0. Weeks start on Monday, UTC, and are drawn on their Monday's date.
- **Filters.** Narrow a chart to one nature or one model. A story's model is its agent's model; a story without one is listed as `(none)`. Forecast Error / Model shows every model, so it offers only the nature.
- **Which stories appear.** Only stories with a forecast. The planner sets one when it plans a story ([Drafts, cost of delay, and forecasts](flai.md#drafts-cost-of-delay-and-forecasts)). Until a story done in the window has one, the chart says so and offers a form to set one in place on an open story, since flai changes no story once it is done: pick the story, type the duration you expect it to take, such as `6h`, and, if you know it, the UTC time you expect it by, such as `2026-10-09T17:00:00Z`, then choose **Set forecast**. The dashboard saves it to the story through flai and says so; the chart counts it once the story is done. When flai refuses the forecast, the form shows why, and nothing is changed.

The summary strip, at the end of the controls, gives how many stories had a forecast, and the p50 and p85 of the forecast and delivery errors. The table view lists each story, newest first: when it was completed, its nature and model, its forecast, how long it took, and its forecast, delivery, and estimate errors.

Parallelism, Hold Time, and Touches Drift show what claims cost. A story in ready is held while its claim overlaps a story in progress, while a story it waits for is not done, or while either claim is empty (see [Held stories](#board) on the board, and [Touches](flai.md#touches)).

- **Held beside the limit.** On Parallelism, held stories on a day when in progress is below the limit could have started but for their claims. Held stories with in progress at the limit would have waited anyway.
- **Hold hours by reason.** On Hold Time, a hold with more than one reason counts under the one the board shows, `held (after)` before `held (overlap)`, so a tall overlap or empty-claim bar points at touches drawn too wide or left out.
- **Drift.** On Touches Drift, a file changed outside the touches is one the planner or the story's agent should have declared; a touch never changed is one they should have dropped. A story with neither had exact touches. A week with no story done has no share, and the line breaks there.
- **Controls.** These charts offer only the window. They need a flai on the host as new as the dashboard, and say so when it is older. Touches Drift is drawn from git: when flai cannot read it, the chart says so.

The table views list Parallelism by day, with in progress, held, and the limit; Hold Time by week, with each reason's time and the total; and Touches Drift by story, with both counts, then by week, with the stories done, how many had exact touches, and the share.

#### Coordination

Coordination, listed between Hold Time and Touches Drift, shows whether the agents of stories open at once settle their overlaps while both are open, rather than when one is accepted, which is what epic E-0018 set out to achieve ([Messages between stories](flai.md#messages-between-stories)). It reads `coordination` in `flai stats --json`; [metrics.md](../../design/system/metrics.md#coordination) defines each value.

- **Found early against met late.** Each week has a bar of the conflicts a trial merge found while both stories were open, and a bar of those a rebase met late: at sync, after another story was accepted, plus at acceptance.
- **How the conversations went.** Each week also shows the conversations between stories that were opened, agreed, escalated to you, and closed with their story. Agreed counts a share or a clean merge at sync; agreement in a reply, or a narrowed claim, is not recorded, so it is a floor.
- **Shares.** Beside the chart, the stories started on a share over the window, and the hold time they saved: how long each would have waited for the story holding it ([Asked about a hold](flai.md#asked-about-a-hold)).
- **How to read it.** More conflicts found early than met late, and more conversations agreed than escalated, means the coordination of E-0018 works: stories find their conflicts while both are open and settle them between themselves.
- **The conflict log.** The conflicts come from `.flai-cache/conflicts.jsonl` on the host, which flai writes from the release that brought it, so earlier weeks show none found or met. When flai cannot read the log, the chart says so and draws no conflicts; `flai stats` says why ([Flow metrics](flai.md#flow-metrics)).
- **Controls.** It offers only the window, as the other charts of claims do. With a flai on the host older than the dashboard, it says so and offers [Upgrade flai](#upgrade-flai).

### Cost of delay

The planning group also has three charts of cost of delay: what a week of waiting for a story costs, the value you set on it ([Drafts, cost of delay, and forecasts](flai.md#drafts-cost-of-delay-and-forecasts)). CoD Outstanding and CoD Incurred cover the item type you choose, stories or epics; CoD by Order always projects the ready stories, and offers only the window.

| Chart | Shows |
|-------|-------|
| CoD Outstanding | For each day of the window, the cost of delay per week of the stories in each column at the end of the day, stacked: the open states of your workflow, on the default board backlog, ready, in progress, and review, in the colours of Cumulative Flow |
| CoD Incurred | What waiting cost in each week of the window, as bars, with the mean per week so far as a dashed line |
| CoD by Order | What the stories in ready now will cost by the time each is pulled, under three orders: the board's pull order, by cost of delay, and by WSJF. One step line per order, rising at each story's projected pull. The time axis runs from now to the last pull, not over the window |

- **Stories without a value.** Under each chart, how many stories in each column have no cost of delay now. They add nothing to the sums, so a column full of them looks cheaper than it is.
- **The saving.** Under CoD by Order, each order's total, and what ordering the ready column by cost of delay or by WSJF, whichever is cheaper, would save against the pull order. Each story costs its value for every week from now until it is projected to be pulled, with no more stories in progress at once than the in-progress limit allows. When the pull order is already the cheapest, it says so. To take the saving, reorder the column with `flai order --by cod` or `--by wsjf` ([Ordering by a policy](flai.md#ordering-by-a-policy)), or drag the cards on the board.
- **Stories left out.** CoD by Order prices only the ready stories with both a cost of delay and a forecast duration, so the three totals cover the same stories. It names the others.
- **No in-progress limit.** Without one, every story is pulled at once, and every order costs nothing.

The table view lists each day, each week, or each projected pull, with the numbers the chart draws. These charts need a flai on the host as new as the dashboard; with an older one the page says so.

### Agent waiting

Agent Waiting, under Flow, shows the time agents spent waiting on someone else, mostly on you: for an answer on a thread, and for a story in review to be accepted or sent back. The exact definitions are in [metrics.md](../../design/system/metrics.md#waiting).

- **A bar** is a week of the window, Monday to Sunday, UTC, drawn on its Monday's date. It stacks the hours the agents of the items done that week waited on threads and in review. A wait counts in the week its item was done, not in the week it happened.
- **A thread wait** runs from a thread's first entry to the first reply by someone else. A recommendation does not end it; your confirmation does. Only the part while the story was in progress counts. **A review wait** runs from the move to review to the move out of it.
- **On checks and on reviewers.** When the project accepts stories through pull requests, two more series show the parts of review spent waiting on the required checks and then on the reviewers, from the forge state flai serve keeps ([ADR-0168](../../design/adrs/0168-under-pull-request-acceptance-flai-stats-reports-a-checks-wait-and-a-reviewers.md)). A checks wait runs from each push until no required check is pending. A reviewers wait runs from then until the first approval or requested change. They stack on review, which then shows the rest of it, so a bar is still as tall as the time waited. The tooltip's review is the whole review. In `local` mode, or with no kept forge state, the two series do not appear.
- **The dashed line** is the mean wait per item done that week, threads and review together. A week with nothing done has no point, and the line breaks there.
- **Filters.** Choose the item type. There is no epic filter, since flai adds up the waits over every epic.
- **The table** under the chart lists the ten longest waits with a part in the window, longest first: the story, whether it waited on a thread, in review, on checks, or on reviewers, the thread (`—` for checks and reviewers), when the wait started and when it ended, or `open`, the hours of it inside the window, and who it waited for: the one who answered the thread or moved the story out of review, the required check that finished last, or the reviewer whose review ended the wait. It lists stories in any state but cancelled, so a story waiting now is in the table before any bar holds it. When nothing waited in the window, it says so.

### Strategic

Strategic Cost and Strategic Use set what the strategic roles cost against the delivery they serve, so you can tell whether they pay for themselves. Each is one bar per UTC day of the window, the roles that worked in it stacked, each in its own colour: the planner, the orchestrator, the analyzer, and the curator first, then each role you define by name ([ADR-0249](../../design/adrs/0249-strategic-usage-is-per-role-a-role-s-activity-is-charged-by-its-role-file-s.md)). A role keeps its colour on its own page. They count the item type you choose. The figures are those of `strategic_days` in `flai stats --json`, defined in [Strategic use per day](../../design/system/metrics.md#strategic-use-per-day).

- **Strategic Cost, in dollars.** The bars are what each strategic role spent that day; hover one to see whether its cost is estimated in part. The solid line is what the agents spent on average per item completed that day, without the strategic agents; a day with nothing completed has no point.
- **The ratio.** The dashed line is what the strategic agents spent over the window, divided by the items completed in it. Its label gives that as a share of what the agents spent per item over the window, the `usage $… per item` that `flai stats` prints under "strategic agents in the window", beside their total and the items completed. At 10%, the strategic agents add a tenth to each item's cost. With nothing completed, or nothing spent by the agents, there is no ratio.
- **Strategic Use, in hours.** The bars are the hours each strategic role worked that day. The two lines cover the items completed that day: their mean cycle time, and their mean waiting time, the time each waited on its threads while in progress plus its time in review ([Waiting](../../design/system/metrics.md#waiting)). A day with nothing completed has no point.
- **Reading Strategic Use.** The return on the strategic agents' time is the waiting and cycle-time lines falling while their bars rise.

Under Strategic Cost, a line states the ratio, or why there is none. About this chart says how to read each of the two. The summary strip, at the end of the controls, gives what the strategic agents spent and worked over the window, and the items completed in it. The table view lists each day: each role's cost or hours, the total, the items completed, and the figures of the lines. When the flai on the host is too old to send these figures, the page says so and offers [Upgrade flai](#upgrade-flai).

Overrule Rate shows how often you overrule the [delegate](#delegate) in each class of decision, so you can judge which classes to leave on. The figures are those of `overrules` in `flai stats --json`, defined in [Overrule rate](../../design/system/metrics.md#overrule-rate-s-1143).

- **The bars** stand side by side, one per class. A bar's height is the share of the class's decisions in the window that you overruled. Under the class's name are its counts: `3 of 21` means you overruled 3 of 21 decisions.
- **No bar.** `0 of 12` means you overruled none of 12 decisions. `no decisions` means the delegate made none of that class, so there is no rate.
- **The dashed line** is the rate of all the delegate's decisions together, labelled with their counts.
- **Reading it.** Look at the counts first: one of two and ten of twenty are both 50%, and only the second says much. A decision nobody looked at counts as not overruled, so a low rate does not prove that the decisions were right. Only [an overrule](flai.md#overruling-a-decision) counts, not a reply that disagrees.
- **A decision in two classes** counts in both, and once in the total.
- **Turning a class off.** A link under the chart opens the delegate's Settings tab, which has a switch for each class.
- **Controls.** It offers only the window. With no decision in the window, the page says so in place of the chart. With a flai on the host older than the dashboard, it says so and offers [Upgrade flai](#upgrade-flai).

## Docs

Docs shows every markdown file under `design/`, `docs/`, and `wip/` in a collapsible tree. The rail's Documentation group opens it at two places: System at `design/system/README.md` and Conventions at `design/conventions/README.md`. Issues, in the Flow group, opens it at `design/issues/summary.md`. The analyzer's reports are there, in `design/analysis/`, one per run beside the folder's README, as experiments' results are in `design/experiments/`; a report's front matter names its focus and the window its figures cover, `from` and `to`. A document renders with its Mermaid diagrams, highlighted code, task-list checkboxes, and heading anchors; raw HTML in it, such as a `<div>` or a `<script>`, is shown as text, never run, here and wherever the dashboard shows markdown; links between documents open in the explorer, and a link to a heading lands on it. A wide table scrolls sideways inside the document. The front matter is shown in a panel above the text, and the threads on the document below it. When a story in progress or in review says it touches the document, the page names the story: an edit here may collide with that story's branch. When the dashboard can write, an **Edit** link opens the editor.

The tree sits at the left of the document, in a box that scrolls on its own. Under it, **On this page** lists the open document's headings, each nested under the heading it belongs to: click one to scroll to it. The heading you are reading is highlighted. On a wide window the tree and the headings are a column beside the document, and stay in view as you scroll; on a narrow one they are above it, the headings in a row you can scroll sideways.

The Issues page, `design/issues/summary.md`, shows the summary table, most expensive first, with each issue's class, title, count, average and total cost, and last report, and a last column, **Create Story**. Each open issue that no open story is already working has a checkbox there, none checked when the page opens; an issue a story is working shows that story instead. Check the issues you want stories for, or use **Select all**, above the table, to check every one and **Select none** to clear them. **Create Story for Selected Issues**, beside it, turns on once at least one issue is checked, when the dashboard can write. It makes a backlog story for each checked issue, linked to it, and names each story it made and each issue it could not, with flai's reason. The issues that now have a story show it in the column. This is what the review page's [Issues](#reviewing-a-story) section does when you accept a story, without accepting anything. When no open issue is left without a story, the bar above the table says so.

Below the table, the page lists the open issues that a story in progress or in review recorded on its branch and that main does not have yet. Each row shows the issue's ID and title, and the story that recorded it, linked, with its state, as in "recorded by S-0123, in progress, on its branch until accepted". Its checkbox makes a story from it, as the table's checkboxes do: check it and use **Create Story for Selected Issues**. The story is made in the backlog, and the issue, which now names it, is committed on the recording story's branch. **Select all** leaves these issues out. flai refuses, and the page says so, while the recording story's branch is in the middle of a rebase or its close-out is running: try again once that has ended. The commit moves the branch, so a recording story in review may need its checks run again before you accept it. An issue a story is already working shows that story instead of a checkbox. When no open story recorded such an issue, the list is not shown.

To report an issue, use **Report an issue** at the top of the Issues page, above the table. Give the problem as a sentence in **title**, and choose its **class**: `defect`, `blocker`, `efficiency`, or `impression`. If it happened in a story's work, name the story; give what it cost, such as `20m`, and a note if you have them. **Report** turns on once the title and class are given, when the dashboard can write. The page names the new issue, linked to its document, and the commit that recorded it, or says why nothing was committed. The table then shows the new issue, with its Create Story checkbox. When flai refuses the report, the page shows flai's reason and keeps what you typed.

An open issue's own page, such as `design/issues/I-0123-<slug>.md`, offers two actions below its front matter. **Record another occurrence** records that the issue happened again, with an optional story, cost, and note, and names how many times it has now occurred. **Close** closes the issue, and needs a reason: what closed it, such as a story ID or a fix, or why it no longer applies. Each names the commit that recorded it, or says why nothing was committed, and the page then shows the issue as it now stands. A closed issue offers neither action. When the dashboard is read-only, the form and the actions say so and change nothing.

### Editing documents

Every document page and every work item page has an Edit link when the dashboard can write. The editor shows the markdown on the left and, on the right, a preview drawn by the same renderer as the explorer, diagrams and code highlighting included.

What you can change depends on the file, and flai decides it, not the dashboard. Design and docs files are yours entirely: body and front matter, with the front matter checked when you save. For work items, narratives, and the board, flai owns the front matter, because it is the item's state; it is shown read-only and you edit the body. Move and block items from the board or with `flai`; change what a story or an epic says about itself from its own page, as described next. Generated files (`wip/agents/index.md`, `design/issues/summary.md`), threads, issues, and anything in the archive are not editable here, and the page says why.

Saving does three things. flai checks the repository with your change in place, and if the change introduces any finding, the save is refused, the findings are listed, the file is left as it was, and your text stays in the editor. If someone else changed the document after you opened it, an agent or a colleague, you get a conflict instead: the page shows what is there now against what you are saving, and you choose to load the current version, which discards your edits, or to save yours over it. Otherwise the file is saved and committed on its own, with you as the author, the line you typed under "What changed" as the subject, and a trailer naming the dashboard. For design and docs files the `updated` date is set to today unless you set it yourself. A project can turn the commit off with `dashboard.autocommit: false` in `system-flow.yaml`; the edit is then saved and left for you to commit.

When a story in progress or in review says it touches the document, the editor warns you, as the document page does, and asks you to tick a box before the first save: your edit lands on `main`, and that story's branch will meet it at its next sync. Click anywhere in the body and "Open a thread on" names the heading you are under, so a question can be attached to the section it is about. A thread on an item that is done, cancelled, or archived is refused ([Threads](flai.md#threads)): open it on a document or an open story instead.

**From a link.** A pencil beside a link to a markdown file, or beside a file name in code such as `design/system/overview.md:42`, opens the editor over the page you are on, with the cursor on that line. Following the link itself still shows the rendered document. Pages, threads, the analyzer's reports, and refusals on the board, an item page, and the review page have them. Files the editor cannot edit have none: the archive, threads, issues, and `wip/agents/index.md`. Close the editor to go back to the page. A link of the form `/edit/<path>?line=42` opens the editor in a tab of its own.

**On a story's branch.** On the page of a story in progress or in review, a design or docs file named in its body or its threads opens on the story's branch: the editor says `saves on branch story/S-nnnn`, and the save is committed there, in the story's worktree, not on `main` ([ADR-0145](../../design/adrs/0145-a-dashboard-save-may-name-a-story-and-is-then-committed-on-that-story-s-branch.md)). A file under `wip/` always opens on `main`, where it lives. The workflow file, `design/workflows/board.md`, saves only on a story's branch: on `main` the editor shows it read-only, and flai refuses its save there ([ADR-0301 §7](../../design/adrs/0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md)).

**Lint as you type.** Under the text the editor lists the markdown lint findings, each with its line, its rule, and the message, when it opens and after each pause in typing. Click one to put the cursor on its line. They are flai's subset of the markdownlint rules with the project's configuration; the project's markdown tier still decides when a story is accepted. With a flai on the host too old to lint, the list is not shown.

The editor asks before you leave, close it, or open another document with unsaved changes. Creating, renaming, and deleting documents is not something it does. Commits made here are not pushed; they reach the remote with the next publish, as a story accepted from the board does.

### Editing a story or an epic

A story's or an epic's page has an **edit…** button while the item is open (not done, cancelled, or archived). It turns the page into a form: the title, the nature, the tags, the topics beside them (one word each, comma separated; emptied, they are removed), and for a story what it touches (as you type a path, the box lists the paths that complete it, as on the [new item page](#creating-work)), the stories it waits for (**Waits for**: it stays held in ready until each is done), its parent epic, and its agent (the harness, the model, and options; what you save replaces the story's agent, and emptying all three removes it), and for a story or an epic the **Cost of delay** panel as on the new item page (clearing all three inputs removes them and leaves the planner's value, to be worked out again), with the body below as Markdown and a preview. The line at the top names what is not yours to change there, because it is the item's state and flai's: the ID, the type, the status (move the card instead), the owner, and the dates. On a draft story a warning says it cannot be moved to ready until you finalize it, with a **Finalize** button that finalizes it there and keeps what you have typed.

**A story's sub-agents.** When the story's agent names sub-agents, such as `explore`, the editor lists them below the agent, each with its harness, its model, and its options, such as `effort=medium`. **Remove explore's options** removes its options and **Remove explore** the sub-agent whole. Use the one the reason names when the story cannot start because its harness refuses either ([Who works a story](flai.md#who-works-a-story-its-agent)). The page says what saving does: a sub-agent whose options go keeps its model, or goes too when it set nothing else. The same button undoes it until you save. A story whose agent names no sub-agent shows nothing here, and sub-agents and their options are added with `flai edit`.

Save sends only what you changed, and flai on the host does the rest in one step. A new title is kept in step everywhere it appears: the file's name, the heading, the line in the parent's list, the story's narrative, and links to the old file name in other documents. A new parent must be an open epic; the story leaves the old epic's list and joins the new one. The repository is checked with your change in place, scoped to the item's story as `flai check --story` scopes it ([ADR-0197](../../design/adrs/0197-a-checked-edit-of-a-work-item-refuses-only-a-new-finding-inside-its-story-s.md)): if the check finds something the change introduces inside the story, say a story in progress left without acceptance criteria, nothing is changed, the findings are listed, and your text stays in the form. A finding outside the story, such as one on a file another agent is writing, does not stop the save. If an agent or someone else changed the item after you opened it, you get the same choice as for a document: load the current version, or save yours over it, and only the fields you changed are written over. Everything is committed in one commit, as you, with the dashboard's trailer.

An agent working on the story is told. Its `inbox` reports the edit with what changed (title, nature, tags, topics, touches, after, parent, cost of delay, goal, criteria, notes, or body), and one that is waiting hears within a second, so it reads the story again before it goes on.

Tasks are not edited here: they are the agent's to write. A task's page says so, and its body can still be opened as a document.

What you type and have not saved is kept in your browser. It survives leaving the Story section, a reload of the page, and the page's live updates. After a reload, the page opens the editor with your edits and says they are restored. A field you did not change shows its current value. Discard your edits with **Cancel**, or with **Discard them** on the notice. If someone else changed a field you changed too, Save gives you the usual choice: load the current version, or save yours over it.

### Unsaved edits

The dashboard keeps what you type in a form and have not saved, in your browser, per project. A live update, a move to another section, or a reload of the page does not lose it. These forms keep your edits:

- **The story and epic editor**, as the section above says.
- **The new item page and the new ADR form.** Reopened, they show what you typed, say your edits are restored, and offer **Discard them**. A link that names a type, a lane, or an epic still sets a field you left alone. Creating the item or the ADR forgets the edits.
- **The document editor**, per document and branch. Reopened, it shows your text and says it is restored. If the document changed on disk meanwhile, it says so, and Save shows the usual conflict. Saving, **Discard them**, or confirming that you close the editor or leave the page forgets the edits; a browser reload keeps them.
- **The deploy settings** on the Klusters and Deployments pages. A read of the settings changes only the fields you did not change, and a reload shows your unsaved fields again until you save.
- **An overrule and the reason of a strike** on the [Ledger](#ledger), per decision and per preference. The form opens with your text again. It is forgotten once flai has done what you asked, or when you click **Discard what you typed** on an overrule or **Cancel** on a strike. When a decision can no longer be overruled, your text stays for you to copy.

The edits stay in this browser only: another browser or a private window does not see them.

## ADRs

ADRs lists the architecture decisions with status, date, and which decisions supersede which; each opens in the explorer. When the dashboard can write, "+ new ADR" records a decision from there.

### Recording a decision

"+ new ADR" opens a form: a title (the decision, as a sentence), whether it is proposed or accepted, the existing decisions it supersedes or refines, chosen from the list, and the markdown, which starts from the sections of your project's `design/adrs/0000-template.md` with the preview beside it. You write no front matter. The number (one past the highest ADR in your checkout, on the main branch, in any story's worktree, or on any story branch, so two stories never take the same number), the file name, the front matter, the date, the row in `design/adrs/README.md`, `superseded_by` on a decision it replaces, and the commit (your git identity, with a flaiover trailer) are made by `flai adr new`. If `flai check` would report anything with the new record in place, nothing is created and your text stays in the form. Afterwards you land on the new ADR in the explorer, and the list shows it without a reload, with what it supersedes and refines.

A proposed ADR is a draft: it can still be edited, and its row on the ADRs page has an "accept" button, which sets it to accepted with today's date. An accepted ADR is immutable, here as everywhere: the editor will not open its body, and the way to change a decision is to record a new one that supersedes it. Nothing is pushed.

## Search

Search covers `design/` and `wip/` by default and `docs/` when you tick the box. Type an item ID, a title, or words from the body; each result shows where it is, its status, `Draft` after the status for a draft story, and a snippet around the match. It runs in flai on the host and matches item IDs, titles, tags, headings, and bodies, by prefix and with small typos forgiven; an item ID such as `S-0052` finds its item first. Results open in the explorer.

## Host

Host is the Updates page. Host in the rail's Configuration group links it, and so does the host flai badge in the top bar. It has four parts. When Restart, Upgrade, a serve restart, or a change to start at boot waits for the dashboard or the host to answer again and gives up, the area says so with **Check again**, which reads the status again and, once it answers, drops the message and shows what is running.

**Dashboard** shows what image and version the dashboard container is running, and, once the `dashboard` host action is on, Restart, Upgrade, and Stop; while it is off, the [host action notice](#a-host-action-that-is-off) and its **Turn on dashboard**. The version shown beside the image, `(dashboard <version>)`, is the one running, whatever tag the image names. **Check for updates** always works and changes nothing. It names both versions: `Dashboard 1.40.0 is running; 1.41.0 is available.`, or `Dashboard 1.41.0 is the latest.` An image that is not a signed flaiover release is named by its reference instead of a version. Restart and a successful upgrade stop the very container answering the page, so the page expects the connection to drop and shows "Reconnecting…" rather than an error, then says what came back once it does. An upgrade never touches the running container until the new image has proven itself healthy: if it does not, the page says so and nothing changed.

When another process holds the dashboard's published port, the Dashboard area shows the container as **port held**, not running: the container runs, but it does not answer on that port ([ADR-0393](../../design/adrs/0393-flai-host-prune-removes-the-flaiover-images-the-dashboard-does-not-run-the.md)). The holder is usually the `docker-proxy` of an old container Docker no longer lists. The area names its PID, the port, and the container address it forwards to, with `sudo kill <pid>` to stop it. When flai found no `docker-proxy`, it names `sudo ss -ltnp` to find the holder. Freeing the port needs root, so it stays in a shell on the host: stop the holder and the old container's `containerd-shim`, or restart the Docker daemon. The host's watch then starts the dashboard again on its own. The [operators guide](../operators/index.md#the-dashboards-watch) has the rest.

**Clean up** lists what `flai host prune` would remove on the host: the dashboard images the dashboard does not run, the agent images no served project needs, and the agent cache folders of finished stories. Each item shows its short ID and names, or its folder with its story and status, and its size, under its kind, with the count and total size below. Listing always works and changes nothing. Once the `host` host action is on, **Remove** asks once, then removes them; while it is off, the area shows the [host action notice](#a-host-action-that-is-off) and its **Turn on host**. flai lists again first and keeps anything that came into use since. The area then says what went and, for each item that did not, why, and lists again. Without the host action, the area shows the list and the [host action notice](#a-host-action-that-is-off) with **Turn on host**. With nothing left over, it says so.

**Addresses** lists the host names the dashboard accepts besides its own address: a tunnel's or a domain's name that reaches it, such as `flow.example.com, board.example.net:8443`. The address a request comes to is always accepted. Through any other, without its name here, live updates fail and the page keeps showing "Reconnecting…". Once the operator has run `flai serve enable settings --all-projects` on the host, the area has a field and **Save**, which sets `dashboard.allowed_hosts` on the host. flai refuses an entry that is not a host name, such as one with a scheme, a path, or a space: the reason shows under the field and nothing is written. The running dashboard keeps the list it was started with, so after a save the area says to apply it with Restart in the Dashboard area, which needs the `dashboard` host action: while that is off, the saved message carries the [host action notice](#a-host-action-that-is-off) and its own **Turn on dashboard**, after which it says Restart applies the list. While the running dashboard's list differs from the saved one, the area names both. Without the settings action for every project, it shows the list, read-only, and says that changing it needs that action, which is turned on only in a shell on the host, with **Why**. A name here does not let anyone in: every request still needs the dashboard's token. Setting it up from a shell is in the [operators guide](../operators/index.md#the-tunnel-expectation).

**flai host** shows the flai host process (S-0106): its version and pid, and a row each for `serve` and the MCP servers. Each row gives the state, the version, and the restart count, and the MCP row lists the projects served. **Check for upgrade** always works and changes nothing. Once the `host` host action is on (while it is off, the area shows the [host action notice](#a-host-action-that-is-off) and its **Turn on host**), each row has Start, Stop, and Restart, and one **Upgrade** installs the newest flai and has the host start serve and the MCP servers again from it. The dashboard reaches the host through serve, so it asks before stopping serve: only `flai host start serve` in a shell on the host brings serve back. A serve restart and an upgrade drop the page's connection, so the page shows "Reconnecting…" and then says what version came back. With no host running, the area says to start one with `flai host start`.

The flai host area's **Start at boot** line says whether the machine starts flai host when it starts, whether or not a host runs ([ADR-0390](../../design/adrs/0390-flai-host-autostart-installs-a-per-user-service-that-starts-flai-host-when-the.md)). It reads on, installed but not enabled, or off. On Linux with linger off, it says the host starts at your first login, not at boot. Where the platform cannot run the service, such as Windows or WSL without systemd, it gives the reason and the step that remains, with no switch. Once the `host` host action is on, the line has a switch. Turning it on runs `flai host autostart enable` on the host; when linger is refused, the line shows flai's reason. Turning it off removes the service and stops the host it runs, which may be the one the page reaches flai through: the page waits for a host to answer, and when none does, says to start one with `flai host start` in a shell on the host. A refusal shows under the switch, which stays as it was. While the action is off, the line shows the state with no switch, and the area shows the [host action notice](#a-host-action-that-is-off) with **Turn on host**. What the service is, and the steps that stay in a shell on Windows and WSL, are in the [operators guide](../operators/index.md#start-at-boot).

Each area has **Versions** beside its check, to go back to an earlier release or to any published one (S-0298). It always works and changes nothing: it lists the published releases, newest first. The Dashboard area marks the release running, the newest, and the configured tag. It marks **not deployable**, with flai's reason, a release with no digest list the host's flai can verify, such as one from before releases were signed: flai refuses to deploy it, so the page offers no way to. The flai host area gives each release's date and marks the installed one, the newest, and any below a served project's `flai.minimum`. It marks **not installable**, with flai's reason, a release whose signature the host's flai cannot verify, such as one from before releases were signed, which publishes no signature: flai refuses to install it, so the page offers no way to. Once the area's host action is on, each release other than the one running or installed, and not marked not deployable or not installable, has **Deploy**. It asks first, then deploys that release as Upgrade deploys the newest: the same "Reconnecting…" and the same report of what came back. For flai, the confirmation warns when the release is below a project's `flai.minimum`: `flai serve` leaves that project unserved, and flai's commands refuse it, until flai is at least the minimum again. A dashboard release deployed here applies to the container, not the configuration. It keeps running through restarts until the next Upgrade, which goes to the configured tag, or a start after a stop. The page has no control to pin a release; on the host, `flai config set dashboard.tag` does. The same lists and deploys from a shell are in the [update runbook](../operators/runbooks/update.md).

## Settings

The settings are five pages of the rail's Configuration group, which lists [Template upgrade](#template-upgrade) and [Host](#host) after them. Together they show how flai on the host is set up for this project and, once the operator allows it, change it. Each page has its own address:

| Page | Address | Sections |
|------|---------|----------|
| [Features](#features) | `/settings/features` | Host actions, Checks, Reminders |
| [Agents](#agents) | `/settings/agents` | A tile for each of the project's agents, and the chosen agent's pane |
| [File System](#file-system) | `/settings/file-system` | Shared paths, Import folders |
| [Projects](#projects) | `/settings/projects` | Projects, Sub-projects, Tokens |
| [Harnesses](#harnesses) | `/settings/harnesses` | The project's harnesses, each with its settings in tabs, and the host's command |

`/settings` opens Features. A link from when the settings were one page, such as `/settings#projects`, opens the page its anchor names, or Features for any other anchor, and keeps the project it names. Any other address below `/settings` is not found, and the error names the five pages.

Nothing changes until the operator runs `flai serve enable settings` on the host. The top of every page says whether settings can be changed here, for this project or for every project, or are read-only, and that `settings` is turned on only in a shell on the host, with **Why** ([What a refusal shows](#what-a-refusal-shows)). It also says that whoever holds the dashboard token can then change what flai runs on the host, as the operator, and that only a shell turns it off: `flai serve disable settings`. Each section that cannot be changed says so, with the same line. A change flai refuses for a host action shows its refusal under the section. Once `settings` is on, this project's own settings can be changed: its host actions, its agents, its shared paths, its sub-projects, its MCP token, and the command and harnesses that start its agents. The settings the host keeps for every project, its checks, reminder channel, import folders, and dashboard token, also need `flai serve enable settings --all-projects`, and so does a change to the command or a harness for every project. The same switch lets the [Planner](#planner), [Orchestrator](#orchestrator), and [Analyzer](#analyzer) pages change their agents' settings. When flai on the host keeps no settings for the project, each page says so.

Commands are written one argument a line, and are run exactly as written, with no shell in between. Each section says whether a change was saved, or why flai refused it, and the page then reads the settings again.

### Features

Host actions lists the host actions flai has, such as `push` and `kluster`, each with a checkbox and what it does. Tick one to turn it on for this project, or clear it to turn it off. `settings` itself is shown and changed only in a shell. An action on for every project is shown as such and not changed here.

The host actions that start an agent are not listed: `agent`, `plan`, `orchestrate`, `analyze`, `curate`, `assistant`, and the action each role file names. Each agent is turned on and off with its own tile on the [Agents](#agents) page, which turns its host action on with it, and the section says so with a link there. A flai on the host that does not say which agent each action starts has every action listed.

`kluster` is listed for every project. For a project whose `system-flow.yaml` has no `kluster:` block, turning it on writes one, and a `kluster.yaml` for it, and commits both; [Klusters](#klusters) leads you through the rest. Turning it on lets `flai serve` deploy each story that enters review into its own namespace of the project's cluster, check it there, tear it down when it leaves review, and promote main on each acceptance. It also lets the [Ops](#klusters) pages act. [The kluster host action](../operators/index.md#the-kluster-host-action-s-0577) says what runs and when.

Checks are this project's own: the commands run on a story in review, each with its name, and their time limit, kept for this project on this host. No other project reads them, and a change here changes no other project's. The section shows three things:

- Which checks and time limit this project's runs take, and where each came from: this project's own, its manifest's, or flai's default of 15 minutes.
- The manifest's `checks:` and `checks_timeout_minutes`, which apply where the project sets none of its own.
- The project's own checks, with **Save** to change one, **Remove** to delete it, and **Add check**, which takes a name and a command. The time limit, in minutes, bounds one run of every check together.

A check is a program run on the host, so changing one needs the `settings` action on for every project. While the host still holds a host-wide list from before each project had its own, the section says so and draws the two actions that settle it: **Move the checks**, which makes it this project's own checks, and **Clear the checks**, which asks first and then removes it for good. Each shows its outcome at its button, and the notice goes once the list is gone. Both need the `settings` action on for every project ([ADR-0341](../../design/adrs/0341-a-project-s-checks-and-timeout-are-named-in-its-manifest-and-may-be-overridden.md)).

Reminders is where `flai serve` reminds you of a thread that has awaited you, for every project on the host: a webhook, a shell command, or both ([Reminding the operator](../operators/index.md#reminding-the-operator-of-what-awaits-them)). The section shows:

- Whether a webhook is set, and its scheme and host.
- Whether a command is set, and the name of the program it runs.
- That with neither set, `flai serve` only logs a reminder.

It never shows the webhook's URL or the command, since either may hold a secret. Its fields start empty. **Save** sets what you type in them, and leaves an empty field as the host has it; the fields empty again once flai has the values. **Clear** asks first, then removes the channel. Changing it needs the `settings` action on for every project; until then the section is read-only and says that `settings` is turned on only in a shell, with **Why** ([What a refusal shows](#what-a-refusal-shows)). A refusal for a host action shows the buttons that resolve it. A flai on the host too old for the section gets a notice that offers [Upgrade flai](#upgrade-flai) in its place. In a shell on the host, `flai serve notify set` and `flai serve notify clear` do the same.

### Agents

The Agents page has a tile for each of the project's agents, in a rail at the left, or in a row above the pane on a phone. The tiles come in this order: Story agent, Explorer, Verifier, Planner, Orchestrator, Analyzer, Curator, Assistant, then each role a file under `design/workflows/roles` defines, by name ([ADR-0372](../../design/adrs/0372-an-agent-names-a-project-harness-by-its-name-an-adapter-type-still-resolving.md)).

Each tile shows:

- The agent's name, and `on` or `off`.
- Its model, whose id is its version, or `project's default: <model>` when its block names none.
- Its harness by name, or `project's default: <harness>` when its block names none. The story agent falls back to the host's command, else to `Claude Code (Default)`. Every other agent falls back to the story agent's harness and model.

The Agents page is where every agent is turned on and off. An agent is `on` when its `enabled` key is on and the host action that lets `flai serve` start it is on too: `agent` for the story agent, `plan`, `orchestrate`, `analyze`, `curate`, `assistant`, and `delegate` for the planner, orchestrator, analyzer, curator, assistant, and delegate, and for a role the action its role file names. The explorer and the verifier have no host action of their own. An agent whose key is on while its host action is off shows `off`, as `flai serve` does not start it.

Right-click a tile, press the keyboard's menu key on it, or long-press it on a phone or tablet to open its menu, which offers **Turn on** or **Turn off**. Shift with a right click keeps the browser's own menu. Turning an agent off writes its `enabled` key as `false` to `system-flow.yaml` with `flai manifest set`, and commits it; its host action stays as it is. Turning it on removes the key. When its host action is off, turning it on first turns that action on for the project, then writes the key, and in the same write turns off each other agent the same action starts whose key was on, so that only the agent you chose starts. When flai refuses the host action, nothing more is written, and the page says why. An agent that is off is not started:

| Tile | Its `enabled` key | Off, it turns off |
|------|-------------------|-------------------|
| Story agent | `agent.enabled` | Every story's agent in the project |
| Explorer, Verifier | `agent.roles.explore.enabled`, `agent.roles.verify.enabled` | That sub-agent in each story's session |
| Planner, Orchestrator, Analyzer, Curator | `planning.agent.enabled`, `orchestration.agent.enabled`, `analysis.agent.enabled`, `digest.agent.enabled` | Every run of that agent |
| Assistant | `assistant.agent.enabled` | Every turn of the assistant, in every conversation |
| A role | `roles.<name>.agent.enabled` | Every run of the role |

Choose a tile to show its pane beside the rail. The address keeps the chosen agent after `#`, such as `/settings/agents#planner`, so a reload or a link you share shows the same one. The pane has:

- **Enabled**, a switch, with the key it writes. For an agent a host action starts, a line under it names the action and whether it is on. Saving with Enabled turned on turns that action on as the tile's menu does.
- **harness**, a list of the project's default first, with what it falls back to, then each of the project's harnesses by name, from the [Harnesses](#harnesses) page. A harness that is turned off is listed, marked `(turned off)`. A name the agent's block gives that is not one of the project's harnesses is listed too, saying so.
- **model and version**, the model's id.
- **options**, one `key=value` a line.
- A link to the agent's own page: the [Story agent](#story-agent), [Explorer](#explorer), and [Verifier](#verifier) pages under `/agents/`, the others under `/workflow/`.

**Save** writes the agent to `system-flow.yaml` and commits it, and the pane says the commit. An emptied field is removed, so the project's default applies. What Save writes depends on the agent:

- The planner's, orchestrator's, analyzer's, curator's, assistant's, or a role's block, `planning.agent`, `orchestration.agent`, `analysis.agent`, `digest.agent`, `assistant.agent`, or `roles.<name>.agent`, is written whole with `flai manifest set`. It keeps `enabled: false` while the agent is off. Emptying every field of an agent that is on removes the block.
- The story agent's, explorer's, and verifier's harness, model, and options are the project's default agent, the `agent` block, which is written whole as `flai agent set --replace` writes it, with its other roles kept. Their **Enabled** is written with `flai manifest set`.

An options line that is not `key=value` is marked before anything is sent. When flai refuses a save, its reason shows beside the field it is about, **Enabled**, harness, model, or options, or above the form, and what you typed stays. A save that writes twice and is refused at the second says it saved in part.

A new project already has a default agent, `harness: claude-code`, from the template. A story whose agent and project name no harness starts on the host's command when one is set, else on flai's built-in default, `claude-code` with no model ([ADR-0261](../../design/adrs/0261-a-story-or-strategic-agent-that-names-no-harness-falls-back-after-the-project-s.md)).

Every change needs the `settings` host action for the project. While it is off, the page says so above the rail, and that `settings` is turned on only in a shell on the host, with **Why**. The tiles then open no menu, and the pane's fields and **Save** are disabled.

The Providers section is gone ([ADR-0369](../../design/adrs/0369-a-harness-carries-its-own-provider-and-the-host-s-providers-map-the-manifest-s.md)): a harness carries its own provider, and you edit it in the harness's block on the [Harnesses](#harnesses) page. An agent has no provider field.

When the planner runs again on its own is on the [Planner](#planner) page. Its Overview says whether the `plan` host action is on, which is whether edits to a planned story start the planner. Its Settings tab edits `replan` and `schedule`. [Running the planner](flai.md#running-the-planner) says what each does.

### File System

Shared paths lists the patterns in `claims.shared` in the project's `system-flow.yaml`: an overlap of two stories' claims inside one holds no ready story ([Shared paths](flai.md#shared-paths)). With the `settings` host action on, you can add a pattern or remove one. In a pattern, `*` matches within a folder, `**` across folders, and a plain path covers everything under it. flai commits each change. When flai refuses a pattern, because it is not valid or is listed already, the reason is shown beside the field. Check, which works even while settings are read-only, takes a path or a story's ID. For a path, or for each entry of the story's claim, it says which shared pattern the entry lies inside, or that none does. The section is missing while the host's flai is older than the one that brought shared paths.

Import folders lists the folders on the host whose git repositories the board offers to import, and whose repositories with a `system-flow.yaml` `flai serve` serves. **Add folder** adds one and **Remove** takes one away; removing one stops serving every project below it. Import folders are kept for every project on the host.

### Projects

Projects lists every project `flai serve` serves, with its key, name, and folder, and whether it is connected and since when, the last error, or why it cannot be served. A project below an import folder is served as soon as `flai serve` next looks, and joins the switcher without a reload. One it does not serve is listed under "Below the import folders or the folder flai serve was started in, not served" with why: you removed it, its `system-flow.yaml` has no key, or its key is served already for another folder. **Remove** asks first, then stops serving the project, as `flai serve project remove` does, and the switcher drops it without a reload; none of its files is touched. A registered project is unregistered, and the page says how to serve it again on the host. A project served because it is below an import folder, or below the folder `flai serve` was started in, says which folder serves it; removing it puts it on `flai serve`'s list of removed projects, and it moves to the not-served list as removed (S-0123). **Serve** on a removed project takes it off that list, as `flai serve project add` does, and the switcher gains it without a reload. On any other project not served, Serve asks `flai serve` to register it and shows the answer; for no key or a key served already that is a refusal saying what to fix. Removing a folder under Import folders, on the [File System](#file-system) page, stops every project below it at once. Serve and Remove need the `settings` host action on in the project served or removed, and where it is off each says so, and that it is turned on only in a shell on the host, with **Why**.

Sub-projects, headed "Sub-projects of this project" so that it is not taken for the projects above, lists the sub-projects under `projects` in this project's `system-flow.yaml`: the folders of the repository that are projects of their own, each with its name, its folder (path), its kind, such as `go` or `sveltekit`, and its tags ([Manage sub-projects](flai.md#manage-sub-projects)). With the `settings` host action on for this project, **Add a sub-project** takes a name, a path, which is the name's folder when left empty, a kind, with the kinds flai knows (`go`, `node`, `python`, `rust`, `sveltekit`, `svelte`, `template`) suggested as you type, and tags separated by commas. A folder the project lacks is created with a `README.md` in it, and the page says so. **Edit** on a sub-project opens its name, path, kind, and tags, and **Save** sends only what you changed; emptying the tags removes them, and moving it to a folder the project lacks creates that folder too. **Remove** asks first, then takes the entry out of `system-flow.yaml` and leaves its folder and the files in it as they are. flai commits each change. When flai refuses one, such as a name listed already or a kind missing, its words are shown under the section, and the form keeps what you typed. Until `settings` is on for the project, the section lists the sub-projects read-only and says that `settings` is turned on only in a shell on the host, with **Why**.

Tokens shows the address of the MCP server for agents over HTTP, or that it is not running. **Rotate the MCP token** makes a new one and shows it once: every agent connected over HTTP must be given it. **Rotate the dashboard token** keeps you logged in and shows the new login link once. Everyone else, and every agent using the token, is logged out. The dashboard token is kept for every project on the host.

### Harnesses

The Harnesses page lists the project's harnesses, the named entries its agents start on ([ADR-0367](../../design/adrs/0367-a-harness-is-a-named-entry-a-project-keeps-on-the-host-with-a-type-an-enabled.md), [Named harnesses](flai.md#named-harnesses-the-projects-list)), and changes them. `Claude Code (Default)` is always among them.

A rail at the left, a row above the settings on a phone, has a tile for each harness: its name, `on` or `off`, and how many of the project's agents use it over how many agents the project has, such as `3/5`. Hold the pointer over the count to see which agents use it, by role, such as `Used by story agent, planner`; an agent that is off is marked so ([ADR-0372](../../design/adrs/0372-an-agent-names-a-project-harness-by-its-name-an-adapter-type-still-resolving.md)). Choose a tile to show its settings beside the rail: its name, its type, whether it is on, and whether its entry is this project's own, every project's, read here, or the host's default.

The settings are in tabs, one for each group the harness's type takes:

- **General**, for every harness: its name and type, which do not change once it is added, and **enabled**, whether agents on it may start.
- **Program**: the program, empty for the adapter's own, and its arguments, what its agent may do, one a line. A `command` harness shows instead the host's command for this project and the name its agents work as, such as `agent-S-0001`, one argument a line, with `{story}`, `{root}`, `{model}`, and `{harness}` replaced; they are saved as the host's command.
- **Permissions**: the guard, `flai guard` or `none`, and `deny_protected`, each with what choosing it gives up and whether it changes anything on this harness, which it does not on one that runs `flai guard` or asks before a protected write. It also shows the folders outside the project its agents may read and write.
- **Container**, for a `container` harness alone: the image for each inner harness, the Docker network its agents join, and the folder holding your Claude login.
- **Provider**: where its agents' model calls go, empty for its adapter's own default ([ADR-0369](../../design/adrs/0369-a-harness-carries-its-own-provider-and-the-host-s-providers-map-the-manifest-s.md), [Where its model's calls go](flai.md#where-its-models-calls-go-a-provider)): the API it speaks (none, `anthropic-messages`, `openai-chat`, or `openai-responses`), its base URL, `key_env`, the name of the variable on the host that holds its key, `spend_key_env`, the name of the one that holds a key that reads its spend log, and its models, one `alias=name` a line. A line says `key set`, or that the variable is not set in `flai serve`'s environment and an agent on the harness is refused at start, and another the same of the spend key. The key itself is never shown or asked for: set the variable where `flai serve` runs.

A harness of a type flai has no adapter for shows General alone. The page cannot change the folders outside the project, the images, the network, or the login, so the Container tab is read-only: each of those fields shows the command on the host that sets it, such as `flai serve agent harness "Sandbox" --image <inner>=<image>`.

**Save** sends only what you changed; emptying a field clears it, and emptying the models clears the aliases. A models line that is not `alias=name` is marked before anything is sent. **Back to the defaults** drops every setting of the harness, its provider among them, so that its adapter's defaults stand. The address keeps the harness and the tab chosen, such as `/settings/harnesses?harness=Sandbox&tab=container`, so a reload or a link you share shows the same ones; the first harness and the first tab are the address without them.

**Add harness**, under the rail, takes a name and a type, `claude-code`, `command`, `container`, or `opencode`, and selects the new harness. A name is 1 to 64 characters, with no control character, no space at either end, and no leading `-`, and no other harness of the project has it. A name or a type that is refused, by the page before anything is sent or by flai, is said beside its field.

Right-click a tile, long-press it on a phone or tablet, or press its **⋯** button to open its menu:

- **Enable** or **Disable** turns the harness on or off. An agent on a harness that is off does not start.
- **Clone…** asks for a new name, then adds a copy of the harness with its type, its settings, and whether it is on.
- **Delete…** asks before it removes the harness and its settings. While any agent uses the harness it cannot be chosen, and says which agents to point at another harness first, on the [Agents](#agents) page. `Claude Code (Default)` is never removed, nor a harness this project reads from every project's settings: disable it instead.

**Test** runs flai's checks of the harness on the host, as `flai serve agent harness test` does ([Testing a harness before an agent starts on it](flai.md#testing-a-harness-before-an-agent-starts-on-it)), and changes nothing. It lists each check, such as the program, its version, the guard, the image, and the provider's key and base URL, as passed, failed, or skipped, with what flai found. A failed check's reason, and its fix, shows beside the field that fixes it, and that field's tab is marked `(fix)`.

Add, Clone, Enable, Disable, and Delete change this project's list alone. Save and Back to the defaults change this project's entry, which no other project reads ([ADR-0261](../../design/adrs/0261-a-story-or-strategic-agent-that-names-no-harness-falls-back-after-the-project-s.md)); tick **Save for every project on this host** above the rail to change the host-wide entry instead, which every project with none of its own reads. Every change needs the `settings` host action, `flai serve enable settings` for this project, and `flai serve enable settings --all-projects` for every project. While it is off, the page says so, and that it is turned on only in a shell on the host, with **Why**; the rail offers no menu, and Add harness, Save, and Back to the defaults cannot be pressed. Test is a read and works either way. When flai refuses a change, its reason shows beside the field it names, and the marked field's tab says `(fix)`.

Below the harnesses is the host's command, for agents whose harness falls back to it: the name its agents work as and the command, one argument a line, with **Save** and **Remove the command**, and beside each whether the value is this project's, every project's, or not set. The keys behind each field are in the [settings index](../operators/settings.md#flai-configuration).

## Template upgrade

Template upgrade upgrades the project to a newer version of its template. The upgrade runs on a branch and worktree of its own, and main does not change until you finish it ([An upgrade on its own branch](flai.md#an-upgrade-on-its-own-branch)). Find it in the rail's Configuration group, before Host, at `/template-upgrade`.

The page shows the template version the project is at, and the newest the template offers. When flai cannot tell the newest, it says why. You can read the page at any time; starting, accepting, finishing, and abandoning need the `template-upgrade` host action.

1. **Turn on the host action.** On the [Features](#features) page, tick `template-upgrade` under Host actions; or on the host, run `flai serve enable template-upgrade` in the project. With it on, `flai serve` also starts the merger for each upgrade you start: an agent that carries your project's own changes back over the new template, block by block ([The template-upgrade host action](../operators/index.md#the-template-upgrade-host-action-the-merger-s-1018)). If you start an upgrade while the action is off, the page says so, links Features, and shows flai's refusal, with **Turn on template-upgrade** ([What a refusal shows](#what-a-refusal-shows)); once it passes, the page reads the upgrade's state again.
2. **Start.** Click **Start template upgrade**. It is greyed out while the project is already at the newest. flai applies the new template on the upgrade's branch, and the page lists every file the upgrade changes.
3. **Read the files.** The files are listed at the left, or above the file on a phone, in folders as a file explorer shows them; click a folder to fold it. Each file says whether it is **Pending** or **Approved**, and shows an icon for each kind of line it holds. The top of the list counts the files pending and approved. Click a file to show it beside the list. The page opens on the first pending file.
4. **Read the colours.** Each line of the file shown has its number, an icon, and its text in a colour, as the legend above the lines says. Hold the pointer over an icon to read what it means.
   - **Blue**, a template icon: from the new template, and your project had not changed it.
   - **Green**, a person with a pen: your project's own, kept.
   - **Deep pink**, a person with a minus: your project's own, which the merge dropped.
   - **Red**, a file with a minus: the new template's, which the merge dropped.
   - **Orange**, a warning triangle: a conflict, where your project and the template both changed the same lines, which no one has settled.
   - **Gold**, a double tick: in a block that has a decision, such as one the merger settled.
5. **Look at the blocks.** Under each run of deep pink, red, or orange lines stands its block, with its number, what it is, and its decision. A block turns gold once it is decided, with the merger's note on how it settled it, and so do its lines. [Settle a block](#settle-a-block) says what you can do with one. A line marked **moved** is a template line your project keeps at another place.
6. **Accept the files.** Click **Accept** above a file to approve it as it is now. Click **Accept all** to approve every pending file at once. Accepting a file with an open block keeps the file as it is, so the lines the merge dropped stay out of it. A file that changes after you accept it goes back to pending.
7. **Finish.** **Finish** works once every file is approved. It lands the upgrade on main in one merge commit, and the page names the commit. It can take some minutes, since flai checks the project first. When flai refuses, the page shows why, such as a file that went back to pending.
8. **Or abandon.** **Abandon** ends the upgrade without landing it. The page asks first, since every approval and decision is lost, and main stays as it was.

The page follows the upgrade as it goes, with nothing to refresh: as the merger writes a file or settles a block, the list and the file shown change. While a button's action runs, the button says so and the others wait. Your flai on the host needs to be as new as the dashboard for this page; with an older one, the page says what it cannot do yet and offers [Upgrade flai](#upgrade-flai).

### Settle a block

A block is a run of lines the merge dropped, or a conflict, that you and the merger finish together, as on a code review page. Click a block's heading to fold it open or closed. An open block starts unfolded, and a settled one folded.

Unfolded, a block shows the merger's note, then the three versions it came from: the base, as the old template had it; the new template's; and your project's. Under them are its buttons. Hold the pointer over a button to read what it does.

- **Restore original** puts the dropped lines back in the file: your project's for a conflict or deep pink lines, and the new template's for red lines.
- **Approve erasure** keeps the file as it is, without the dropped lines. On a conflict it says **Approve merge**, and keeps the merge as it is on disk.
- **Discuss** opens the block's conversation with the merger. Write in the box and click **Send**. The merger answers in the conversation, and when it rewrites the block's lines, the file changes on the page, with nothing to refresh.

A block you restore or approve, or the merger merges, is settled: it turns gold, its lines turn gold, and it folds closed. Its heading says the decision and who made it, such as Approved by alex. You can open it again and choose otherwise. A file whose blocks are all settled says **All blocks settled** in the list. Settling needs the `template-upgrade` host action, as accepting does. While it is off, the buttons are greyed out and the block says so; you can still read its conversation.

## Merge page

A story's rebase onto main can stop on conflicts flai cannot settle. With the `rebase-merge` host action on, the merger takes them, and the stop becomes the story's rebase merge ([ADR-0400](../../design/adrs/0400-a-story-s-rebase-that-stops-on-conflicts-flai-cannot-settle-becomes-a-rebase.md)). The merge page, at `/merge/S-nnnn`, is where you settle what the merger leaves open. It is not in the rail. Reach it from the story:

- **The board card.** While the merge is open, the card shows a link: `merging: 2 blocks wait for you` in the warning colour, or `merging, as the merger works` while no block waits. Hold the pointer over it to read the round and how many files are not yet approved. The link goes once the rebase completes, or once its conflicts go to the story's agent.
- **The review page.** While the merge is open, a notice under the header says the rebase stopped on conflicts, the round, and how many blocks wait for you. Its **Open the merge page** link leads there.

The page shows the merge as the [Template upgrade](#template-upgrade) page shows an upgrade, with main in the template's place and the story in your project's:

1. **Read the merge.** A line names the story, with links to its item page and its review page. It gives the round, the story's commit being replayed onto main, main's commit, the branch, and who started the merge. Under it, the page counts the blocks that wait for you.
2. **Read the files.** The conflicting files are listed at the left, as on the Template upgrade page. The page opens on the first file with a block that waits for you. The colours are the same: blue lines are main's, unchanged by the story; green lines are the story's, kept; and orange lines are a conflict.
3. **Settle each open block.** Each block has **Discuss**, **Restore original**, and **Approve**, as [Settle a block](#settle-a-block) says. **Restore original** puts back the story's lines in place of main's. An open block waits for you: the rebase does not go on while one is open.
4. **Let the rebase go on.** There is nothing to accept or finish. A file is approved once none of its blocks is open, and once every file is, flai continues the rebase. The page says so.

The page follows the merge with nothing to refresh: as the merger writes a file or settles a block, the list and the file shown change. The review page's notice goes as soon as the rebase completes. With no merge open, the page says so and links the story's item page and review page.

Settling and discussing need the `rebase-merge` host action. On the [Features](#features) page, tick `rebase-merge` under Host actions; or on the host, run `flai serve enable rebase-merge` in the project ([The rebase-merge host action](../operators/index.md#the-rebase-merge-host-action-the-merger-on-a-storys-rebase-s-1027)). While it is off, the page says so and links Features, and the buttons are greyed out; you can still read the files and the conversations. The merge of a story in review does not stay open while it is off: `flai serve` hands it to the story's agent ([The rebase-merge host action](../operators/index.md#the-rebase-merge-host-action-the-merger-on-a-storys-rebase-s-1027)). A write flai refuses because it is off shows the refusal, with **Turn on rebase-merge** ([What a refusal shows](#what-a-refusal-shows)); once it passes, the page reads the merge's state again. Your flai on the host needs to be as new as the dashboard for this page; with an older one, the page says what it cannot do yet and offers [Upgrade flai](#upgrade-flai).

## License

License, at the foot of the nav rail, shows the Bytepunx Shield License: the terms the dashboard, flai, and the system-flow repository are distributed under. The text is the `LICENSE.md` the dashboard's image carries beside its server, so it is the license of the very dashboard you are looking at, and the same text `flai license` prints and the repository keeps at its root. It is the one page that asks flai on the host for nothing: the file is the dashboard's own, not the project's. An image built without the file says so instead.

## Design system

Design system, System in the rail's Design group, shows the project's design system as it stands: the design tokens in the file the manifest's `design.tokens` names, `design/system/design-system.tokens.json` by default, and the guidance beside them, `design/system/design-system.md`. You see the effect of the tokens in the browser without building or deploying the project.

- **Problems**: what flai found wrong in the token file, by line, as `flai check` reports it.
- **Preview**: sample components styled by the tokens, light and dark side by side: buttons, inputs, a form, a card, an alert per state, a table, navigation, and headings over body text. They are generic components, not the project's own, so they show its tokens, not its markup. The dashboard's own theme never reaches them, and switching it changes nothing in the preview.
- **Tokens**: each colour as a swatch with its contrast against the ground, `color.background`, in both themes; the colour pairs flai checks, with the ratio each must reach and whether it does; the type scale as sample text; the font stacks as your browser resolves them; and spacing, radii, and shadows drawn to size.
- **Guidance**: the guidance document, rendered.

A project with no token file is told so, with the path that is missing. When the dashboard can write, the page offers **Start the design system**, which writes the starter token file and guidance, and the design stylesheet when the manifest's `design.stylesheet` names one, as `flai design init` does, and commits them on the main branch with the dashboard's trailer. It needs no host action. Once it is done, the page reads the design system again and shows it. When flai refuses, as for a project whose guidance is there already, the button says why. The page follows a change to the token file or the guidance made elsewhere, as the other pages follow theirs.

### Changing tokens

**Edit tokens**, beside the page's introduction, opens the tokens for editing next to the preview. Nothing is written until you save.

- **Colours**: a picker and a text field for each theme. Type `#rrggbb` or `oklch(L C H)`, such as `oklch(52% 0.18 255)`.
- **Lengths**, such as spacing and radii: a number and its unit, `px` or `rem`.
- **Type scale**: each step's font size, as a number and a unit, and its line height.
- **Font stacks**: the font names, separated by commas.
- **Shadows and aliases** are read-only here. An alias follows the token it names, so change that one.

The preview, the token sheet, and the contrast follow each change as you type. When a colour leaves a pair below its threshold, 4.5:1 for text or 3:1 for controls, the colour says so beside its field: which pair, in which theme, at what ratio. A value flai would not accept stays in its field, marked with the reason, and changes nothing until you correct it. A changed token is marked, with **Reset** to take it back. A change to a light value reaches dark too, unless dark has a value of its own. In a token file with no dark context, a colour has one value for both themes: change its light value, because a dark change cannot be saved there.

**Save** writes your changes into the token file, leaves the rest of it as it was, and commits it on main, as saving a document does ([Editing documents](#editing-documents)). flai on the host saves it with `flai file save` ([flai.md § Edit a file that is not markdown through flai](flai.md#edit-a-file-that-is-not-markdown-through-flai)). When the manifest names a design stylesheet, flai writes the stylesheet from the new tokens and commits it with the token file in the same commit ([flai.md § The generated stylesheet](flai.md#the-generated-stylesheet)). The line under "What changed" becomes the commit's subject. flai checks the file first. If it finds a problem, the save is refused, the findings are listed, and your changes stay. If someone changed the token file after you started, you choose, as in the document editor: load the current version, which keeps your changes where its tokens still take them, or save yours over it.

**Discard changes** goes back to the saved tokens. **Done** closes the editor once nothing is unsaved. The page asks before you leave it with unsaved changes. A change to the token file made elsewhere while you edit updates the saved tokens and keeps your changes.

**Unsaved changes are kept in this browser**, per project, as you make them. They are not on the host: another browser does not see them. Reload the page, or come back to it later, and they are restored over the saved tokens, with "Your unsaved changes, kept in this browser, are restored: save or discard them." A save or **Discard changes** drops them. A Design page open in another tab of this browser takes up your changes too, and the Components page shows them as tried tokens ([Tried and saved tokens](#tried-and-saved-tokens)).

**Saving needs a flai that reads and saves the token file.** With a flai on the host older than the dashboard, the page says that this flai cannot save the token file yet and offers [Upgrade flai](#upgrade-flai). You can still change tokens and see the preview, but Save is off. Your changes stay in this browser until you discard them.

### Proposals

An agent proposes a change to the design system on its story's branch. **Proposals**, below the guidance, lists each open story whose branch changes the token file, the guidance, or both: its ID, linked to the story, its title, its state, and what it changes. `flai design proposals` lists the same ([flai.md § Proposals](flai.md#proposals)).

**Compare** shows the proposal beside the main branch's design system:

- **Preview**: the sample components styled by main's tokens and by the proposal's, side by side, each in light and dark.
- **Tokens that differ**: per theme, each token the proposal changes, adds, or removes, with main's value and the proposal's. A token differs when it renders differently, so an alias replaced by the same value is no difference.

Problems in the proposal's token file are listed above the preview. **Close comparison**, or **Compare** again, closes it. Compare is off while you edit tokens. If flai cannot read the story's design system, such as when its worktree is gone, the comparison says why.

To accept a proposal, accept its story on the board. Its branch is merged, the page shows its tokens as the project's, and it leaves the list. A cancelled story leaves the list too.

### Requesting a change

**Request a change** asks an agent for a change to the design system. Choose the epic, the nature, a title, and write what to change and why in your own words. **Request the change** makes a story under that epic and moves it to ready for a story's agent to pull ([ADR-0151](../../design/adrs/0151-the-operator-and-agents-change-a-design-system-by-edits-on-the-design-page.md)). The story has topic `design`, your words as its goal, and three criteria: the tokens changed as asked, the generated stylesheet in step with them, and the UI's tests passing. It claims the token file, and the stylesheet when the manifest names one, so a second request is held on the board until the first is accepted. Once its agent changes the tokens on its branch, the story shows under **Proposals**.

If flai refuses the story, your words stay and its findings are listed. If the story is made but cannot move to ready, the page says so and the story stays in backlog: move it from the board.

## Components

Components, the second page of the Design group, lists the project's Svelte components and renders the one you pick, live. The component renders from its sub-project's own Vite dev server, with the sub-project's own config, plugins, and stylesheet, so it looks as it does in the app. `flai serve` on the host runs that dev server for the page ([Render a component live](flai.md#render-a-component-live) in flai.md).

**The list.** At the left is each sub-project of the manifest, with its kind, and its components grouped by folder. The filter box matches a component's name or path. A sub-project that is not SvelteKit or Svelte is listed with its kind and no components. A component whose props flai could not read is still listed, marked `props unreadable`: hover over it for why. It can still be framed.

**The frame.** Pick a component to frame it. The address keeps your pick as `?p=<sub-project>&c=<path>`, so a reload or a copied link frames it again. The component renders with the props the props panel gives it. The frame is as tall as what the component draws, with a small margin around it, so the page scrolls to show all of it. A component wider than the frame scrolls sideways inside the frame. Only the component you picked last shows in the frame, and only its errors: a late answer about the one you picked before is ignored. Above it:

| Control | Choices |
|---------|---------|
| Theme | **Light**, **Dark**, or **Both**, side by side; it starts at the dashboard's theme |
| Width | **375**, **768**, or **1280** pixels, or **Fill**, the panel's width |

**Props.** The props panel lists the picked component's props, each with its name, its type and its default as the source writes them, and `required` when it must have a value. On a wide screen the panel sits right of the frames; on a narrower one, below them. Each change renders in the frame as you make it. The component is not mounted again, so it keeps its own state, such as an open menu or typed text. Each prop has a control by its kind:

| Kind | Control |
|------|---------|
| `string` | A text box. Emptied, it gives the empty string |
| `number` | A number box |
| `boolean` | A checkbox. It shows `not set` until you click it |
| A union, such as `'sm' \| 'md' \| 'lg'` | A list of its values, with **(not set)** first |
| An array, an object, or a type flai could not resolve | A JSON box. Any valid JSON is taken |
| `Snippet` | A text box. The component renders your text as the snippet's content, as text, not HTML |
| A function | No control. It shows **Logged**: its calls are listed under **Events** |

A control starts at the prop's default when the source writes the default as a plain value, such as `'md'`, `3`, `false`, or `[]`. Otherwise a JSON box starts with the empty shape of the prop's type, such as `[{"id": "", "title": "", "tasks": 0}]` for a list of stories. Fill in its values; the shape is sent as it stands, so the component gets what the box shows. Where flai cannot work out the type, the box starts at `[]`, `{}`, or `null`. Any other control starts empty, and the component's own default applies. A prop without a value is not sent, so it takes its default. **Reset** puts every prop back to its default or its empty shape.

Text that does not parse, such as JSON with a missing quote, stays as you typed it, with its error and `not sent` under it. While any prop's text does not parse, nothing is sent: the frame keeps the props it had, and the address is not changed.

A required prop without a value says `Required: give it a value`. Until each required prop has one, the frame's place says `<path> needs a value for <props>.` Svelte does not stop a component that lacks a required prop, so this is the page's own notice, not an error from the component.

**Events.** Under the props, **Events** lists the calls of the component's function props, newest first, up to the last 50. Each shows the time to the millisecond, the prop's name, and its arguments as JSON. An event argument shows as its type, and its detail for a custom event; an element as its tag, such as `<button>`. **Clear** empties the list. Picking another component empties it too.

The frame does not send the component's requests to the app's own server, such as a fetch of `/api/...`, which the dev server cannot answer. It answers each itself and lists it under **Events**. A fetch shows as `fetch`, with its method, its path, and the status it got. One that the **Answers** panel answers gets that answer (**Answers**, under [Examples](#examples)); any other is answered 501 Not Implemented, with an error that names it. A component that shows a request's error shows that one. An `EventSource`, a live stream, shows as `EventSource`, with its path and 200 when an answer sent its messages, or 501 when it failed without connecting. A `WebSocket` shows as `WebSocket`, with its path, and always fails without connecting, closing as a refused one does. The dev server's own socket, which brings a saved change to the frame, is not affected. Loading the component's own files and assets is not affected.

**Links that carry props.** The address keeps the props' values too, as `&props=`, so a reload, or the link opened in another tab, renders the component with the same props. The address has no `props` when no prop has a value. Picking another component drops the address's props, your changes, and the events: it starts at its defaults.

**The dev server.** Below the controls the page says whether its sub-project's dev server runs. **Start** starts it. A start can take up to a minute while Vite gets ready. While it runs, the page gives its address and **Stop**. A change you save to a component reaches the frame without a reload.

The page asks the host again every minute while it is open, and when a document of the project changes. Each ask keeps the dev server running: the host stops one that nobody has looked at for its idle time, 30 minutes by default. Each ask also reads the list again, so a component you add or remove shows within a minute.

**The frame needs a browser on the host.** The dev server listens on 127.0.0.1 only, so the frame loads only in a browser on the host machine, such as one at `127.0.0.1:4242`. From another machine the list shows, but the frame cannot load.

**Before it works.** The operator turns on the `components` host action for the project. Starting a dev server runs the sub-project's code as the operator; the [operators guide](../operators/index.md#the-components-host-action-s-0438) says what that means. Listing the components needs no action.

What the page can say:

| The page says | What it means |
|---------------|---------------|
| The components host action is off, with the [host action notice](#a-host-action-that-is-off) | The action is off for this project: **Turn on components** turns it on, and the page reads its state again. The list still shows; the dev server cannot start |
| This flai cannot show the components yet, with **Upgrade flai** | The flai on the host is older than the dashboard. The notice names the release that can, where known ([Upgrade flai](#upgrade-flai)) |
| An error in red under **Start** | The dev server did not start. flai's message is shown whole, with Vite's last lines of output. A sub-project without `vite` installed is refused with the fix: `npm install` or `pnpm install` in its folder |
| Its last dev server failed, with its output | The last dev server failed to start or exited on its own. Its last lines stay until one starts again |
| `<path>` did not render, in the frame's place | The component failed to import or render. The harness's message follows, and `at <file>:<line>:<column>` when it knows where. The frame comes back when the component renders again, such as after you save a fix, or when you pick another |
| Its props could not be read | flai could not read the component's props. It still renders, with no props |
| `<path>` needs a value for `<props>`, in the frame's place | Those required props have no value. Give each one in the props panel and the frame comes back |
| An error and `not sent` under a prop | Its text does not parse. Nothing is sent until it does |
| `Invalid JSON: …; not sent.` or `Not an array; not sent.` under **Answers** | The answers' text is not a JSON array. The frame keeps the last answers that were, until it is |
| No sub-project is Svelte, so there is nothing to frame | The manifest has no sub-project of kind `sveltekit` or `svelte` |
| Could not read the components | The host did not answer. What was shown stays until the next ask |

### Examples

An example is a named set of a component's props, kept in the repository, so a component that needs data renders without typing its props each time. Each component's examples are one file under `design/components/` ([Component examples](flai.md#component-examples) in flai.md).

**The list.** Above the props panel, **Examples** lists the picked component's examples by name, in its file's order. A component without any says "No examples yet." Click an example to load it: its props replace the panel's, and the frame shows the theme and the width it was saved with, when it was saved with one. The address keeps the props, as for any change. The example you loaded is marked.

**Answers.** Under the examples, **Answers** holds what the frame answers the component's requests to the app's own server with, as a JSON array, so a component that asks the server for its data, such as a list of threads, shows answered. Each answer gives the request's `path`, and its `method`, `status`, `headers`, and `body`, or, for an `EventSource`, its `events`; [Component examples](flai.md#component-examples) in flai.md gives the format. The first answer whose path and method match a request answers it; a request none matches gets 501. Loading an example loads its answers, or empties the box when it has none, and picking another component empties it. A change reaches the frame at once, for the requests the component makes after it: pick the component again, or click what makes the request, to see a request it made before. Text that is not a JSON array shows its error and `not sent`, and the frame keeps the last answers that were. The address does not keep the answers.

**Save as example** keeps the panel's props as an example, with the answers when **Answers** has any. Give it a name and click **Save**. It starts from the name of the example you loaded; a name the component already has says "Saving replaces the example of this name.", and the save replaces that example where it is, while a new name goes last. The example keeps the theme when the page shows **Light** or **Dark**, not **Both**, and the width when you picked one, not **Fill**. A function prop is never kept. The form says where the example goes: on main, or on the story's branch when **Source** names a story ([A story's components](#a-storys-components)). The save is committed there. A component's first example creates its file.

| The page says | What it means |
|---------------|---------------|
| Saved the example "`<name>`" | It is saved and committed, and listed |
| An error with findings | flai refused the save, such as for an example whose props do not fit the component. Your name and the panel's props stay; fix them and save again |
| The file changed while it was saved | Someone saved the file meanwhile. Save again to add yours to it as it is now |

With a flai on the host older than examples, the page lists none and offers no **Save as example** until flai on the host is upgraded.

### Tried and saved tokens

The frames show the design tokens you change on the Design page ([Changing tokens](#changing-tokens)): first as you try them, then once you save them.

**Tried.** While the Design page has unsaved changes, the frames render with them, in each theme. Above the frames the page says "Showing tried tokens: the Design page's unsaved edits, kept in this browser." Keep the Design page open in another tab and the frames follow each change as you make it, without a reload or a save. The tried tokens are the saved tokens with your changes laid over them, as the generated stylesheet would carry them. They show only in the browser you edited in.

**Drop tried tokens** drops those unsaved changes: the frames go back to the saved tokens, and the Design page has none to restore. A Design page open in another tab drops them too.

**Saved.** A save on the Design page writes the token file and, when the manifest names one, the design stylesheet, in one commit. The sub-project's dev server sees the stylesheet change and updates it in the frame: the component shows the saved value without a reload, and keeps its props and its own state. The save also drops the tried tokens, so what you see is what was saved. The stylesheet reaches the frame only when the sub-project's code imports it, such as through the setup module the components key names ([Render a component live](flai.md#render-a-component-live) in flai.md).

If the page cannot read the saved tokens to lay your changes over, it says "Could not read the saved tokens to lay the tried ones over", with why, and keeps what it last read.

### A story's components

The page can show a story's worktree instead of the main checkout, so you watch a component change as its agent saves it, before anything is merged.

**The source.** Above the list, **Source** offers **Main** and each story in progress or in review. Pick a story and the list, the dev server, and the frame are its worktree's. A component the branch adds is listed too. The address keeps the story as `?story=S-nnnn`, so a reload or a copied link opens the same source. Pick **Main** to go back.

**What the branch changes.** Under the source, **Changed on its branch** lists the components the story's branch changes, each marked `changed`; click one to frame it. In the list they are marked `changed` too, first in their folder. The branch's changes are its commits: a file the agent has saved but not committed is not marked, though the frame shows it.

**The story's dev server.** **Start** starts a dev server in the story's worktree, beside main's, on a port of its own. The first start in a worktree can take a few minutes: a worktree has no installed dependencies, so the host installs them first from the sub-project's lock file. The host stops a story's dev server when the story leaves review: when it is accepted, cancelled, or sent back. It also stops one nobody has looked at, as it does main's. The host runs at most three dev servers per project at once, main's and the stories' together, unless the operator sets another limit.

| The page says | What it means |
|---------------|---------------|
| An error below **Source**, in place of the list | The host refused the story: it is no longer in progress or in review, or it has no worktree. Pick another source |
| Could not read what its branch changes | The branch's diff could not be read. The list still shows, without marks |
| An error under **Start** naming `npm ci`, `pnpm install`, or `yarn install` | Installing the worktree's dependencies failed. The package manager's last lines follow |
| An error under **Start** naming `components.max_servers` | As many dev servers as the host allows already run, each named. Stop one, or ask the operator to raise the limit |

**From review.** On a story's review page, under **Changes on the branch**, a story whose branch changes a component names them, with **Open in Components**. It opens this page with the story picked.

## Ops

The Ops group holds the pages that run the project's local Kubernetes cluster, its kluster ([Running a project's kluster](../../design/system/kluster.md)), the images its agents run in, and the project's manual test tiers. Klusters is its first page, Deployments its second, Agent images its third, and Tests its fourth. The browser remembers whether you left Ops open, as it does the other groups.

### Klusters

Klusters, at `/ops/klusters`, sets up the project's cluster and then runs it, through flai on the host. Nothing on it needs a shell or a file edit, but for the two host steps [The kluster host action](../operators/index.md#the-kluster-host-action-s-0577) names: turning `settings` on, and installing the host's tools.

**Setting it up.** Until every step is done, the page opens with **Set up**, five steps that each say **Done** or **To do**. Once all are done, the steps fold away; open **Set up** to change any of them.

1. **The host's tools.** `kluster`, `docker`, and `kubectl`, each found, with its path, or missing, with what flai needs it for, how to install it on the host, and a link to its install guide. flai installs none of them.
2. **Turn kluster on.** **Turn kluster on** turns the `kluster` host action on. For a project with no `kluster:` block it also writes one, naming only the config file, writes that `kluster.yaml`, and commits both; the page says what flai wrote and the commit.
3. **The cluster.** The config file, with the cluster's name, provider, profile, and addons as kluster reads them. Choose the profile, the shared services kluster installs, before the first **Up**: `spire`, the default, `signet`, or `authstar`. **Save the profile** saves it. **Edit the whole config file** opens it for any other change, such as addons. The config path itself is a field below.
4. **Deploying stories.** The block's namespace, its build, deploy, teardown, and timeout, and **agent_namespaces**, the most stories in progress that may hold a namespace at once from deploys their agents asked for, 2 by default; 0 turns deploys before review off. Choose how the project builds: **one build command**, or **one build per component**, a row per image the project builds, each with a name and its command, which you add, remove, and reorder. A command is written one argument a line, the program first. **Save** saves the fields you changed, and flai's refusal shows beside the field it names. With no deploy command, the form says the cluster can run but no story is deployed yet. The scripts are your project's code: **Write these with an agent** makes a backlog story, under the epic you choose, for an agent to write them and name them here, and links it. The same form is the Deployments page's **Setup**, which a link below it opens.
5. **Bring it up.** **Up**.

While the `settings` host action is off, one notice says so and what it allows, that it is turned on only in a shell on the host, with **Why**, and to reload the page once it is on. Until then **Turn kluster on**, the block's fields, and the config path cannot be saved. The profile and the config file can.

**Running it.** Below the steps: the cluster's name, profile, provider, state, and age. The state is Running, Stopped, or Not created. When flai cannot read the cluster, the page shows flai's reason word for word. flai check's findings on the block are listed. **Nodes and pods** lists the cluster's nodes, with whether each is ready, and each namespace's pods, with their phase, how many containers are ready, and their restarts; the page reads them when it opens and after each job. **Turn kluster off** turns the action off, and tears nothing down. **Deployments** links the next page.

**Up and Down.** **Up** brings the cluster up; it is offered while the cluster is not running. **Down** takes it down, which deletes it with everything deployed in it, so it first asks: choose **Take it down** or **Keep it**. flai serve runs either in the background on the host, one at a time, and each takes minutes. While one runs, the page says so, shows the end of its output, and checks again every few seconds. The buttons wait until it ends. Then the page shows how it ended, and kluster's error when it failed. When flai refuses, such as while another up or down runs, the page shows flai's sentence word for word.

**When it cannot act.** While the kluster host action is off, the page says so in place of the buttons and points to step 2. With a flai on the host older than the page, the page says what it cannot do yet and offers [Upgrade flai](#upgrade-flai).

### Deployments

Deployments, at `/ops/deployments`, shows what runs on the project's kluster: main in the default namespace, and each story in a namespace of its own, such as `s-0581`. From here you set up how the project builds and deploys, deploy a story in progress or in review, run its checks, tear its namespace down, promote main, and watch each build and step as it runs, through flai on the host. The page acts only while the `kluster` host action is on.

At the top, badges say whether kluster is on, the cluster's name, how many story namespaces stories in progress hold against the limit, such as `1 of 2 story namespaces`, whether deploys are set up, and whether a job runs. The limit's badge takes the warning colour while a deploy refused for the limit is listed, and says `deploys before review off` when the limit is 0. A running job has **Follow it**, which opens its logs. Below, a rail on the page's left holds five sections. The address keeps the one you chose, such as `/ops/deployments#build`, so a link or the back button returns to it.

| Section | What it holds |
|---------|---------------|
| **Overview** | Each namespace, its deploy, and its actions, below |
| **Build** | One panel per component the project builds, below |
| **Logs** | The running or last job's output, then every step of a namespace, each with its live log |
| **Access** | How to reach each namespace for a demo, below |
| **Setup** | The form that sets what the project builds and how it deploys, the one the Klusters page's step 4 shows |

**Overview.** Main's row comes first, then each story's, in progress and in review alike, then the stories in progress or in review that are not deployed yet, each with its column. Each story's row shows:

| Field | What it says |
|-------|--------------|
| Story | The story's ID and title, linking its page, and its column: in progress or in review |
| Namespace | The Kubernetes namespace it runs in |
| Commit | The commit deployed, and whether it is the branch's head: at its head, or behind its head, with the head |
| Last deploy | Whether it is running, passed, or failed, in blue, green, or red. While it runs, the pulsing blue ship's wheel and the step that runs. Once it ended, the step that failed, when it ended, and who asked: the story's agent, flai serve for the review, the project's owner for one asked from this page, or a shell. **Its log** opens **Logs** at the step that failed, and the failed step's log beside it opens on [the log page](#a-log) |
| Last checks | Whether the checks run against the namespace is running, passed, or failed, in blue, green, or red. While it runs, the pulsing blue checklist and the check that runs. The commit it runs or ran at, and who asked. **Its log** follows the output live while the run runs, and folds once it ends; open it again to read it. A link beside it opens the whole log on [the log page](#a-log). Without a run since the deploy, it says none |
| Steps | A badge per step, each build, load, and deploy, with its state: pending, running, passed, failed, or skipped. A build's badge opens **Build**, any other **Logs**, at that step |

Main's row shows `main`, the namespace, the commit, when it was deployed, how it ended, and its steps.

The page reads the rows again as a deploy, a teardown, a promotion, or a checks run starts and ends, wherever it was started, without a reload.

**The limit.** Stories in progress may hold at most `kluster.agent_namespaces` namespaces at once, 2 by default; stories in review do not count. Above the rows, Overview says how many are live and which stories hold them, such as "1 of 2 story namespaces live for stories in progress: S-0663. Stories in review do not count." A story sent back from review keeps its namespace, and the namespace does not count while the story holds it, deploys in place included ([ADR-0349](../../design/adrs/0349-a-story-s-kluster-namespace-kept-from-review-whose-record-was-first-made-before.md)): the page names such stories after that line, such as "Kept from review, not counted: S-0093, S-0097.", and leaves them out of the count. A teardown and a new deploy after the send-back count as any. When the limit is 0, it says deploys before review are off. When flai refused a deploy for the limit, it names the newest: the story, who asked, and when, with flai's reason under it. A flai on the host older than the page shows neither the line nor the badge.

**Deploy, Run checks, Teardown, and Promote.** **Deploy** builds a story in progress or in review from its worktree, at its head, and deploys it into its namespace. It shows for a story that is not deployed, is deployed at a commit other than its head, or whose deploy failed or was interrupted. For a story in progress, flai serve queues the deploy as it does one the story's agent asks for: it counts against the limit, and flai refuses it while the limit is reached and the story has no namespace yet, saying which stories hold one. **Run checks** runs the project's checks against a namespace deployed at its head with a deploy that passed. flai serve queues it the same way, and flai refuses it while the `checks` host action is off. After the click, the page says what flai serve did with it: queued it, with how many jobs are ahead; found the story's job that waits or runs, such as its deploy, whose checks run as its tail; answered from the namespace's record, with the checks' commit and outcome; or held it until flai serve has restarted, with the reason. It names where the checks' log goes, or links the log from the record. For a story in review, flai serve runs the checks itself, so **Run checks** queues nothing, and the row says so beside the button. **Teardown** removes a story's namespace and what its deploy made, so it first asks on the row: choose **Tear it down** or **Keep it**. **Promote** deploys main's newest commit into the default namespace. flai serve runs one at a time on the host, in the background, and each takes minutes. While one runs, the page says so and checks again every few seconds; the buttons wait until it ends. When flai refuses, such as while another job runs, the page shows flai's sentence word for word.

**Build.** Choose a namespace; the running job's comes first. Each build is a panel: one for the project's build command, or one per component, so a project that builds three images shows three. Each panel shows its state, pending, running, passed, failed, or skipped, and how long it took. A line above them counts them, such as "3 builds: 1 passed, 1 running, 1 waiting". Open a panel to follow its log as it is written: it keeps to the end unless you scroll up, and keeps the newest 256 KB. The load of the images into the cluster comes after the builds, with the images it loaded. When one build fails, the deploy stops, and the builds after it say skipped.

**Access.** Each namespace, a story's in progress or in review alike, lists its services, each with the host it answers on inside the cluster and its ports. **Start** on a port asks flai serve to forward it: flai runs `kubectl port-forward` on the host, bound to `0.0.0.0` on a free port, and the page links the forward at the host you reached the dashboard on and that port. **Stop** ends it. A forward that ended on its own shows the end of its output. While any forward runs, the page says once that it is reachable by anything that can reach the host's network, with no sign-in of its own. Forwards end when flai serve stops; a teardown from this page stops its namespace's forwards first. When flai cannot list the services, such as when `kubectl` is not installed on the host, the page says why.

**When it cannot act.** While the host action is off the page says so and links the Klusters page's setup. With no `kluster:` block yet it shows only that notice. With no deploy command set, **Deploy** and **Promote** give way to **Set up deploys**, which opens **Setup**; **Run checks** and **Teardown** stay. With a flai on the host older than the page, the page says what it cannot do yet and offers [Upgrade flai](#upgrade-flai). With nothing deployed and no story in progress or in review, the page says so, and offers **Promote**.

### Agent images

Agent images, at `/ops/images`, shows the images the project's agents run in, and the image jobs `flai serve` runs on the host to pull, build, and layer them ([In a container: the container harness](flai.md#in-a-container-the-container-harness) in flai.md). An agent in a container waits for its image when the image is missing or stale; this page shows why, and starts the job again when it failed.

**Images.** A table lists each image: a harness image or the project's layer, for which inner harness, its name, where the name comes from (the project's layer, the host's own, or flai's default), whether it is on the host, and its state: `current`, `missing`, `stale`, with why, or `own`, the operator's own image, which flai never makes. Above it, the page says the flai version each image must hold. When flai cannot judge the images, such as when docker is not on `flai serve`'s path, the page says why.

**Jobs.** Below, **Running**, **Waiting**, and **Ended** list the jobs: the one that runs, those that wait their turn, and the last of each set of images that ended, newest first. Each job shows its ID, its state, passed, failed, or stopped once it ended, how long it ran, its images with what it did to each (pulled, built, layered, current, left, or own), its step while it runs, and when it was asked for, started, and ended. Open **Output** to follow its log as it is written, as a build's on the Deployments page; it opens by itself for a job that runs, or failed with output. The page checks again every few seconds while a job runs or waits.

**A failed job.** It shows flai's cause and the step that failed, in red, and **Retry**, which starts a new job for the project's images. With no job running, waiting, or failed and an image missing or stale, **Make the images** starts one the same way. When flai refuses, the page shows its sentence word for word under the button: while a job that makes the same images waits or runs, the sentence names it and the page shows it; when the project's agents need no image flai makes, it says so.

**When it cannot act.** Retry and Make the images need the `agent` host action on, the one that lets `flai serve` start agents (`flai serve enable agent`, or the Story agent's tile on the [Agents](#agents) settings page). While it is off, pressing either shows a notice that the action is off, with flai's refusal, such as **Turn on agent** ([What a refusal shows](#what-a-refusal-shows)), and both are disabled until it is on: once the Turn on passes, the page reads the images again. The images and jobs show either way. With a flai on the host older than the page, the page says what it cannot do yet and offers [Upgrade flai](#upgrade-flai).

### Tests

Tests, at `/ops/tests`, runs the project's manual test tiers and sets their schedules ([ADR-0391](../../design/adrs/0391-a-manual-tier-is-run-from-the-dashboard-s-tests-page-and-on-a-schedule-the.md)). A manual tier is one that `system-flow.yaml`'s `tests` marks `manual`: no change selects it, and neither a close-out nor the merge queue runs it. The system-flow repository's own are `gateway`, the paid gateway checks, and `race`, the Go suite under the race detector.

**The tiers.** The page lists each manual tier with its suite, its command, its schedule, or none, the next time the schedule comes round, and whether a run is under way. Below each is its last run: passed or failed, when it started and ended, its first findings, and a link to its whole log, which opens on [A log](#a-log). The last run is shown whoever started it: you here, the schedule, or someone in a shell with `flai test <tier>`. A wrong schedule in `system-flow.yaml`, such as one that does not parse, is listed above the tiers with flai's words.

**Run now.** **Run now** runs the tier in the project's main checkout on the host. While it runs, the tier shows running, and the page shows the run when it ends. Run now is disabled while a run of the tier is under way, whoever started it. flai's refusal or error shows word for word under the button, whole, with its lines kept: a run that failed before flai could read its answer shows the standard error it wrote.

**The schedule.** Type a tier's schedule and press **Save**: a five-field cron expression in UTC, such as `0 6 * * 1` for Mondays at 06:00, or `daily` for 00:00 UTC. **Clear** removes it, so the tier runs only when asked. The page writes the schedule to `system-flow.yaml` as `test_schedules.<tier>`, which needs the `settings` host action on. A schedule flai refuses shows its reason under the field; refused because `settings` is off, it says `settings` is turned on only in a shell on the host, with **Why**.

**When it cannot act.** Run now, and a schedule's runs, need the `manual-tests` host action on, which you turn on in [Features](#features). While it is off, the page says so, and Run now is disabled. A Run now refused because it is off shows flai's refusal, with **Turn on manual-tests** ([What a refusal shows](#what-a-refusal-shows)); once it passes, the page reads the tiers again. A schedule you set while it is off is kept, and runs once you turn it on. A tier whose spend the page knows, such as `gateway`, says what a run spends on the provider's key, since each run, by hand or on the schedule, spends it. A scheduled run that fails opens a thread to you in the [Inbox](#inbox), resolved once the tier passes again. A flai on the host older than 1.127.11 lacks the page's methods, and the page says so and offers [Upgrade flai](#upgrade-flai).

### Main checkout

Main checkout, at `/ops/checkout`, shows how git stands in the project's own checkout on the host, where accepted work lands and from where it is published, and has a button for what puts it right ([ADR-0429](../../design/adrs/0429-the-dashboard-puts-git-right-in-the-main-checkout-through-host-api-methods-that.md)). It reads the state when you open it and again when a button's run ends. Each button that changes something asks first.

**The branch.** The page names the branch checked out. When that is not main, accepted work lands on it unseen, so the [board](#board) says so at its top too, with a link here. The page lists the commits main lacks and says which change the board's files. There are two ways back, and both keep the commits on the branch and your uncommitted files as they are:

- **Take them to main** brings main to those commits and puts the checkout on main. It is offered only while main has no commit of its own since. It is never offered while a story's branch, on the host or as last fetched from the remote, holds any of those commits, even when another branch or none is checked out, since a story's commits reach main when you accept the story. The page names that branch.
- **Leave them on the branch** puts the checkout on main without them. When the checkout is on no branch, the button is **Leave them where they are**, and it is offered only when a branch or a tag holds the commits, since they would be lost.

When main lacks no commit, the button is **Go back on main**.

**The remote.** The page shows where publishing pushes. With no remote, type the URL of the repository on your forge, `https://`, `ssh://`, or `user@host:path`, and press **Add the remote**. Leave out any password or token: the host's git credentials sign in, and flai refuses a URL that holds one. It adds the remote once git can read it there, and pushes nothing. It needs the `push` host action.

**Changes set aside.** Each stash that **Set the changes aside** made is listed with the story it was for, when, and its files. **Restore the changes** puts them back in the checkout and keeps the stash. It restores nothing when they conflict with what was committed since, when the stash holds a new file that was committed since, when you have changed one of the files again, or when a file of your own stands where one would go. It names those files.

**Branches left on origin.** Each done or cancelled story whose branch is still on `origin`, as the last fetch saw it, has **Delete the branch on origin**. It deletes the branch only while it is at the commit the page shows. When someone pushed to it since, it is kept, and the page shows the new commit. It needs the `forge` host action.

A line at the top says when a rebase or a merge waits in the checkout. Until it is finished or abandoned there, nothing is restored and the branch is not changed.

### A log

A log path in a message, such as an agent's output when it started or failed, a job's progress, a step's log, or one named in flai's refusal or error, is a link. It opens the log page, `/ops/log`, which shows the log's path and its contents and follows it as it is written, so you read it here rather than in a shell on the host. It keeps the project the tab views. A log that is not written yet says so and shows once it is. flai reads only the project's own logs, those under its `.flai-cache` and those `flai serve` keeps for it, such as its agents' runs, image jobs, and checks runs; for any other path the page shows flai's refusal. A folder of logs, such as a deploy's steps' logs, is named but not linked; each step's log is linked with its step on Deployments' **Logs**.

## Theme

flaiover uses the brand palette in a light and a dark theme. It follows your system preference by default; the theme button in the top bar cycles system, light, and dark, and the choice is remembered per browser. Both themes are checked for readable contrast, and the charts use palettes validated for colour-vision deficiency in each theme.

## Agents on other machines

Agents do not work through the dashboard. They use flai's MCP server on the host: over stdio as `.mcp.json` sets up, or over HTTP after `flai mcp start` for an agent that cannot start a process there; setting that up is in [the flai guide](flai.md). What an agent does shows up here like anyone's work. The dashboard's own `/mcp` address, which served MCP until flaiover 0.22, now answers 410 and says so.
