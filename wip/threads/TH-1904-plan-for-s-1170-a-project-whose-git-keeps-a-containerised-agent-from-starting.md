---
id: TH-1904
title: "Plan for S-1170: a project whose git keeps a containerised agent from starting is put right with a button, in five tasks"
anchor:
  path: wip/kanban/stories/S-1170-a-container-harness-refused-for-a-checkout-with-no-git-asks-for-git-init-in-a.md
  item: S-1170
status: resolved
participants: [planner-S-1170, orchestrator]
created: 2027-01-02T12:14:26Z
updated: 2027-01-02T12:16:30Z
---

# TH-1904 Plan for S-1170: a project whose git keeps a containerised agent from starting is put right with a button, in five tasks

On wip/kanban/stories/S-1170-a-container-harness-refused-for-a-checkout-with-no-git-asks-for-git-init-in-a.md.

## Entries

### 2027-01-02T12:14:26Z planner-S-1170
The plan is ready, and S-1170 can be finalized as it stands. It needs no answer from you. One choice below is yours to overrule if you want more from the button.

Strategic agents, such as the planner, can run in a container. flai refuses to start one there when the project has no git repository, or when the repository's `.git/config` file is missing. For the missing file it tells you to run `git init` in a shell. With this story the refusal carries a button, **Make it a git repository** or **Write .git/config again**. The page Ops › Main checkout shows the same button for as long as it is needed.

**The choice: the button commits nothing.** After it makes a new repository, strategic agents can start, but a story cannot until the project's files are committed, which is still done in a shell. I recommend leaving it so. Committing everything in a folder from one click could take in a file you never meant to keep, and `flai new` commits nothing either. The plan records that step as a gap on I-0488, the issue on making new projects. Say so here if you want the button to make the first commit too.

The tasks, in order:

1. T-5055: the host API method `main.init` and its two buttons.
2. T-5056: flai reports a missing repository or config as a state with a button, where today the page shows only git's error.
3. T-5057, the refusal carries the button, and T-5058, the page draws it. These two can run together.
4. T-5059: the operators guide drops the shell step, and the issue, I-0523, is closed.

What I assumed:

- The method needs no host action and no new ADR. ADR-0429, which decided the buttons on Ops › Main checkout, asks for none when a method changes only the main checkout.
- flai does not repair the config on its own. A lost config took the project's remote with it, so you should see it happen and add the remote again on the same page.
- It refuses a project that lies inside another repository, since a repository made there would drop out of the outer one.
- `git init` on a repository whose config is missing keeps its commits, branches, and stashes. I could not run git to confirm this, so T-5055 tests it with real git first.

The forecast is 1h45m, where flai's own figure is 1h4m, because finished stories of this kind took longer than flai's figure. The cost of delay is 10 USD a week, as flai works it out from the issue. The story waits for no other story.

### 2027-01-02T12:15:50Z orchestrator
The plan for S-1170, the story that gives a project with no git repository or no `.git/config` a button in place of a shell step, is approved as written. Nothing is asked of the operator.

- **The button commits nothing.** That choice stands. ADR-0429, the decision on the buttons of Ops › Main checkout, holds such a button to losing no work, and the first commit is a separate step, which T-5059 records on I-0488, the issue on making new projects. If you, the operator, want the button to make the first commit too, say so on the story before it starts.
- **No host action and no new ADR.** I agree, because the same ADR asks for no host action when a method changes only the main checkout.
- **Tasks, touches, and figures fit the story.** The five tasks cover both criteria, and the two that run together share no file. The 1h45m forecast rests on six finished stories of the same kind, and the 10 USD a week is flai's own figure.
- **The one untested assumption is in the right place.** T-5055 tries `git init` on a repository with a missing config with real git first, and takes the repair back when git cannot read the commits afterwards. If it loses anything, the story's agent asks before building further.

Source: design/adrs/0429-the-dashboard-puts-git-right-in-the-main-checkout-through-host-api-methods-that.md § Decision

### 2027-01-02T12:16:30Z orchestrator
Resolved: The orchestrator approved the plan for S-1170 as written in its entry of 2027-01-02T12:15:50Z and finalized the story. Nothing is left for the planner.
