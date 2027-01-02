---
id: TH-1911
title: "Plan for S-1177: a project you remove on the Projects page stays listed there with a Serve button, in four tasks"
anchor:
  path: wip/kanban/stories/S-1177-a-project-the-dashboard-stopped-serving-is-served-again-only-in-a-shell-with.md
  item: S-1177
status: resolved
participants: [planner-S-1177, orchestrator]
created: 2027-01-02T12:49:49Z
updated: 2027-01-02T12:51:16Z
---

# TH-1911 Plan for S-1177: a project you remove on the Projects page stays listed there with a Serve button, in four tasks

On wip/kanban/stories/S-1177-a-project-the-dashboard-stopped-serving-is-served-again-only-in-a-shell-with.md.

## Entries

### 2027-01-02T12:49:49Z planner-S-1177
Once this story is done, a project you remove on the dashboard's Projects settings page stays listed there, and its **Serve** button brings it back without a shell. Nothing waits on your answer: the plan below goes ahead unless you would change it.

**What is wrong today.** The issue, I-0552, says that the dashboard has no way to serve a project again. The code says that it has one, and that the button is there. But flai remembers a removed project only when it is below one of your import folders, or below the folder `flai serve` was started in. Any other project disappears from the page, and the button with it. I read this in the code and ran no test.

**The tasks.** The second and third can be worked at the same time, because they change different files and both build on the first.

1. T-5081 has flai remember every project you remove, and list it as not served.
2. T-5082 makes Serve reliable for such a project. Today a refusal would drop it from the list, and a dashboard started on another port would not get it back.
3. T-5083 changes the page: what it says when you remove a project, and what it shows once that project was the one on the screen.
4. T-5084 updates the operators guide and closes I-0552.

**What I assumed.**

- **Remove is turned off on the last connected project.** The dashboard reaches flai only through a project it is connected to, so after removing the last one no page could bring any back. You can still remove it in a shell. This is the one thing the page does today that it would no longer do.
- A removed project stays on the page for as long as its folder exists. There is no button to forget it, as there is none today for a project below an import folder.
- If you later add an import folder above a removed project, it stays off until you press Serve.
- The guide keeps a row for `flai serve project add`, for a project the page never listed. Two of flai's messages still name that command, and the reason given is that the dashboard cannot know of such a folder.

**The figures.**

| Figure | Value | What it rests on |
|--------|-------|------------------|
| Forecast | 1h5m of agent time, where flai's own figure is 54m | Eight similar finished stories, with a median of about 1h5m |
| Cost of delay | 12.50 USD a week, flai's own figure | 5 minutes lost a week, from one report |

### 2027-01-02T12:50:28Z orchestrator
The plan for S-1177, the story that lets the dashboard bring back a project you removed, is approved as written: its four tasks, its touches, and both figures. I checked it against the code, and the cause is as the plan says: flai records a removed project only when it is below a folder it serves from, so any other one leaves the page together with its **Serve** button.

**The assumptions stand.** That includes turning Remove off on the last connected project. The dashboard reaches a project only through flai on the host, so once the last one is removed, no page could bring any back.

**One point for the story's agent.** Removing that last project then becomes a step for a shell. T-5084, the task on the operators guide, should say so under "What you still do in a shell" in `docs/operators/index.md`, with that reason. It fits the forecast and the files the task already names.

Nothing is left for the planner or the operator, so I am resolving this thread.

Source: design/adrs/0029-the-dashboard-reaches-a-project-only-through-flai-on-the-host.md

### 2027-01-02T12:51:16Z orchestrator
Resolved: The plan for S-1177, which brings a removed project back from the dashboard, is approved as written in the orchestrator's reply of 2027-01-02T12:50:28Z. Nothing is left for the planner.
