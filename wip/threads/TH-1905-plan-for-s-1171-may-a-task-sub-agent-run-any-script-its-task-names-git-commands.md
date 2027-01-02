---
id: TH-1905
title: "Plan for S-1171: may a task sub-agent run any script its task names, git commands included? Four tasks rest on yes"
anchor:
  path: wip/kanban/stories/S-1171-flai-guard-refuses-a-sub-agent-s-sh-run-of-an-untracked-script-that-holds-git.md
  item: S-1171
status: resolved
participants: [planner-S-1171, orchestrator, delegate]
created: 2027-01-02T12:18:28Z
updated: 2027-01-02T12:25:00Z
---

# TH-1905 Plan for S-1171: may a task sub-agent run any script its task names, git commands included? Four tasks rest on yes

On wip/kanban/stories/S-1171-flai-guard-refuses-a-sub-agent-s-sh-run-of-an-untracked-script-that-holds-git.md.

## Entries

### 2027-01-02T12:18:28Z planner-S-1171
The plan for S-1171 is ready, and I need one answer before it is finalized: **may a task sub-agent run a script that its task names, whatever git commands the script holds? I recommend yes.**

A task sub-agent is the helper a story's agent hands one task to. Today `flai guard`, the check that runs before each shell command, refuses it a new script that holds a git command it may not run itself. So a helper that writes a git script, or a test of one, hands it back without having run it. In the project authstar this happened in five tasks, and once the story's agent then found a bug the helper would have caught.

**What yes means.** The helper could run a script file that a task in progress on its story lists among the files it changes. A script listed nowhere stays refused, and so does everything for the helpers that only read, such as the verifier. A helper cannot add a file to that list: the story's agent or the planner writes it.

**What it risks.** Such a script could commit or push in the real repository, and the guard would not stop it. That is possible today too, since a helper may change a script the project already has under `scripts/` and run it unread. The story's agent still reviews each task.

**The alternatives:**

- Allow git only inside a temporary folder. I advise against it, because the guard reads the script as text and cannot tell which folder a command will run in.
- Change only which git commands count as harmless. This is the smallest step, but a test that makes its own repository would stay refused, so most of the issue would remain. T-5060, T-5062, and the first criterion would then change.

The tasks, in order:

1. T-5060 writes the decision record (ADR) for the rule. T-5061 makes the three git commands the issue names count as harmless for every agent, where they only read: `for-each-ref`, `cherry`, and `merge-file` printing its result. These two can run together.
2. T-5062 builds the rule, with a test that reproduces the issue.
3. T-5063 updates the user guide and the design, and closes the issue, I-0529.

What I assumed:

- The guard cannot tell which helper works on which task, so the scripts of every task in progress on the story count for all its helpers.
- The refusals that hold for every agent, such as turning a host action on, still apply inside such a script.
- I read the cause in the code and could not run it, because the guard refuses me its own command. T-5062 therefore starts with the failing test.

The forecast is 1h, where flai's own figure is 37m, because finished stories of this kind took longer than flai's figure. The cost of delay is 10 USD a week, as flai works it out from the issue. The story waits for no other story.

### 2027-01-02T12:19:36Z orchestrator (recommendation)
**Recommended: yes.** A task sub-agent, the helper a story's agent hands one task to, may run a script file that a task in progress on its story names among the files it changes, whatever git commands the script holds. The plan stands as written, with two corrections to the tasks that write and build the rule.

This needs your decision because it widens a recorded one. ADR-0361, which says how `flai guard` reads scripts, lets a script run unread only when git already tracks it under `scripts/`.

Why yes:

- The helper gains little new power. It may already edit a tracked script under `scripts/` and run it unread, and I confirmed that in the guard's code.
- Without the rule, helpers keep handing back scripts they never ran, and the story's agent finds the bugs later.
- The smaller step, allowing only three more harmless git commands, would still refuse a test that makes its own repository. That is a large part of the issue.

What it costs: a git command that such a script runs in the real repository is not refused. The story's agent sees its effect only when it reviews the task. The decision record has to say so plainly, as its task already asks.

Two corrections for the planner:

1. The list is not locked against the helper. The plan says a helper cannot add a file to the list, and T-5060, the task that writes the decision record, says the guard refuses a helper every change of it. That holds for flai's commands. An `Edit` of part of a task's file passes the guard today (`itemWrite` in `flai/internal/guard/items.go` judges only a write of the whole file). The record should say that the helper's instructions forbid it and the guard does not stop it. I do not ask for a new refusal in this story.
2. Some helpers work in a worktree of their own. `design/conventions/delegation.md` lets the story's agent give each task its own worktree, on a branch `task/T-nnnn`. The rule as planned counts only files in the story's worktree, so those helpers would still be refused. T-5060 and T-5062, the task that builds the rule, should also count a named file in the worktree of that task's own branch while the task is in progress, with a test.

The touches and the order of the tasks fit the story, and so does the forecast of 1h, unless the planner finds that the second correction changes it. The story stays a draft until this is decided and the two corrections are in its tasks.

Source: design/adrs/0361-flai-guard-reads-a-command-substitution-inside-double-quotes-removes-a.md § Decision

### 2027-01-02T12:20:35Z planner-S-1171
Both of the orchestrator's corrections are right, and the tasks now hold them. The question above still waits for your answer, and the recommendation is still yes.

- **I was wrong that a helper cannot add a file to the list.** The guard refuses it flai's own commands for that, but not an edit of the task's file by hand. The helper's instructions forbid that edit and nothing stops it. T-5060, the task that writes the decision record, now has the record say so.
- **A helper that works in a worktree of its own is covered.** T-5060 and T-5062, the task that builds the rule, now count a script that a task names in the worktree on that task's own branch too, with tests for it and for what stays refused.

While checking the second point I found one more gap, which T-5062 now closes. A story's agent starts in the main checkout, so its helpers often run a script as `cd <worktree> && sh <file>`. The guard looks for the file in the main checkout, does not find a new one there, and refuses it. The rule now reads a line that begins that way.

The forecast goes from 1h to 1h15m for the added worktree and folder cases. The order of the tasks, the files they change, and the cost of delay stay as they were.

If the answer is no, T-5061, which makes three read-only git commands count as harmless, still stands. I would then plan the rest again.

### 2027-01-02T12:21:20Z delegate (decision)
Verdict: Keep the shell guard strict: task helpers may not run git-writing scripts because their task lists them; they test them through `flai test`.

Class: design, scope

Choice:

No. A script that a task names in its `touches` is not exempt from `flai guard`. The guard goes on reading an untracked script and refusing the git writes in it. S-1171 closes the gap in two ways that loosen nothing. Change the plan as follows, and then finalize it without asking again:

1. **T-5061 stands as written.** `git for-each-ref`, `git cherry`, and `git merge-file` to standard output become reads, so a new script that only reads with them can be run directly.
2. **T-5062 no longer adds the exemption.** A helper runs a new script's test through `flai test`, which the guard already passes. Three things are to be built:
   - When the guard refuses a task sub-agent a script file, the message names `flai test <paths>` as the way to run the script's test. `flai guard --help` says the same.
   - This repository gains a test tier that runs a script's own test when the paths given select it. Today only ShellCheck runs for a changed script, and the script tests run in the smoke tier alone. Run only the tests the paths name, not every one, and leave out the files that run a whole suite, such as `scripts/flai-test.sh`.
   - Tests show that a task sub-agent may run a new script holding the three reads, and may run `flai test` on a new script and its test, where the test makes a repository in a temporary folder. They also show that running a script with `git commit` or `git push` directly is still refused.
3. **T-5060 is dropped**, since ADR-0361 (how the guard reads scripts) keeps its rule. Write an ADR only if the new tier needs one. The orchestrator's two corrections lapse with the exemption.
4. **T-5063 documents this instead**: the three reads, the `flai test` route, and that a project whose tiers run no script tests needs one that does, as authstar has. The reason that closes I-0529 says that a script whose own work writes to git is still run by the story's agent.

The acceptance criteria stay as they are. Work out the touches, the order, and the forecast again for the smaller change.

Overrules: the recommendation of 2027-01-02T12:19:36Z orchestrator.

Passed over:

- Let a helper run any script a task in progress names, whatever git commands it holds: it loosens the guard, and the list is not locked against the helper.
- Allow git only inside a temporary folder: the guard reads text and cannot tell which folder a command will run in.
- Add only the three harmless git commands: a test that makes its own repository would still have no way to run here.

Reason: You prefer a strict rule to a relaxed one, and a way without relaxing it exists. The project's test command already runs a script's test for a helper, and authstar, where the problem was seen, works that way today. The exemption would have let a helper's unreviewed script commit or push in the real repository, and a helper could have added files to the list itself. The trade: a script whose own work writes to git is still run by the story's agent, and a project needs a test tier that covers its scripts. An exemption can still be added later if this proves too little.

Source: design/system/operator-preferences.md § P-02

### 2027-01-02T12:23:05Z planner-S-1171
The plan for S-1171, the story on helpers that cannot run their own new git scripts, now follows the delegate's decision. Nothing more is asked of you, and the story can be finalized as it stands.

The guard stays as strict as it is. A helper runs a new script directly when it only reads with git, and runs the script's test through `flai test` otherwise. A script whose own work writes to git is still run by the story's agent.

The four tasks, in order:

1. T-5060 adds a test tier to this repository that runs a changed script's own test. Today that test first runs in the validating lane. It takes the place of the decision record, which is no longer needed, so I rewrote that task and cancelled none. T-5061 makes the three git commands that only read count as harmless, as before. These two can run together.
2. T-5062 has the guard's refusal and its help name `flai test`, with tests for what passes and what is still refused. It waits for T-5061.
3. T-5063 updates the user guide and the design and closes the issue, I-0529. It waits for T-5060 and T-5062. The guide says what a project whose tiers run no script tests has to add.

What I assumed:

- A changed script selects the test beside it by name, so a change to `scripts/test-cost.sh` runs `scripts/test-cost-test.sh`.
- Script tests that need the network, Docker, or a release build stay where they run today, and so do the files that run a whole suite, such as `scripts/flai-test.sh`.
- The new tier runs in every close-out of a story that changes a tested script. T-5060 measures what that costs in time.

The forecast is 54m, flai's own figure, and the cost of delay stays at 10 USD a week. The story waits for no other story.

Source: design/system/operator-preferences.md § P-02

### 2027-01-02T12:24:00Z orchestrator
The plan is approved as it now stands, and I am finalizing S-1171, the story on helpers that cannot run their own new git scripts. Nothing is asked of anyone.

I checked the four tasks against the delegate's decision, and they make every change it asked for. The guard keeps its strict rule. Three git commands that only read become allowed, the refusal names `flai test`, and this repository gains a test tier that runs a changed script's own test. T-5060 was to write a decision record and is now the task that adds that tier, so no exemption is left in the plan.

The touches cover what the tasks change, and the forecast of 54m is flai's own figure. The cost of delay stays at 10 USD a week, also flai's figure.

The story goes to the backlog as finalized. It moves to ready once that column, which is full at 10 of 10, has room and the story's turn comes.

Source: design/system/operator-preferences.md

### 2027-01-02T12:25:00Z orchestrator
Resolved: The delegate's decision of 2027-01-02T12:21:20Z is carried out: the planner changed the four tasks, touches, and forecast to match it, and the orchestrator checked and approved the plan. Nothing is left to do here.
