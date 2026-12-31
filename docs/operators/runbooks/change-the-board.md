---
title: "Runbook: change the board"
updated: 2026-12-31
status: active
---

# Change the board

The board's states, the moves between them, the rules each move passes, and the timers are one file, `design/workflows/board.md` ([ADR-0301](../../../design/adrs/0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md)). It is code you run: change it in a story, and accept that story yourself. flai reads the file of the checkout it runs in, so the story's worktree runs the new board before main does ([ADR-0307](../../../design/adrs/0307-flai-reads-the-workflow-file-of-the-checkout-it-opens-refuses-to-open-a.md)).

## Before you start

1. Open a story for the change, and name `design/workflows/board.md` in its touches. Work in its worktree.
2. Find the file. A project with no `design/workflows/board.md` runs the baseline flai carries. The template's file is that baseline with the validating lane after review ([Run stories onto main through the validating lane](#run-stories-onto-main-through-the-validating-lane)). To change the board, add the file first, in the story's worktree:
   - copy `root/design/workflows/board.md` from the template repository, or
   - let `flai upgrade` add it, which it does for a project that lacks it.
3. Edit the front matter only. It is the whole workflow, and it replaces the baseline whole: flai merges nothing into it. The body is prose for people; flai reads none of it. Every field and its allowed values are in ADR-0301 §1, and the keys that name test suites in [ADR-0312](../../../design/adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md).

## Add a state

1. Add it to `states`, in board order, left to right. Give it a `kind`, which tells flai what it means:

   | Kind | The state is |
   |------|--------------|
   | `queue` | Waiting to be worked; nobody is on it |
   | `active` | Being worked; the story's agent runs |
   | `waiting` | Waiting on someone else; the agent's work is done |
   | `accepted` | Closed and delivered; nothing leaves it |
   | `cancelled` | Closed and not delivered |

   A `qa` state between `in-progress` and `review`:

   ```yaml
   states:
     - {name: backlog, kind: queue, initial: true, order: true}
     - {name: ready, kind: queue, order: true, limit: true}
     - {name: in-progress, kind: active, limit: true}
     - {name: qa, kind: waiting}
     - {name: review, kind: waiting, limit: true}
     - {name: done, kind: accepted}
     - {name: cancelled, kind: cancelled}
   ```

   `types` limits the state to some item types; it takes all three by default.

2. Add the moves into it and out of it. Every state must be reachable from the initial one, and must lead to the accepted or the cancelled state. Here the move to `review` becomes the move to `qa`:

   ```yaml
   transitions:
     # in place of the baseline's in-progress -> review
     - from: in-progress
       to: qa
       rules: [has-task, no-open-question, clean-worktree, rebased, criteria-ticked]
     - {from: qa, to: review, rules: [kluster-verified]}
     - {from: qa, to: in-progress, effects: [send-back], rules: [reason-given]}
     - {from: qa, to: cancelled, by: [cascade], effects: [cancel], rules: [reason-given]}
   ```

   `by` says who may make the move: `anyone` (the default), `operator`, `agent`, `flai`, `acceptance`, or `cascade`. `effects` says what flai does at the move: `commit`, `pull`, `accept`, `send-back`, `cancel`, or `reopen`. Stories keep exactly one `pull` move and one `accept` move. No two moves share a `from`, a `to`, and a type. The effects are in ADR-0301 §3.

3. For a WIP limit, give the state `limit: true`. The value is not in the workflow file: it stays in `wip/kanban/board.md`, which `flai board limit` and the board's lane menu set. A state with `limit: true` and no value there has no limit. `flai board limit <state> <n>` takes any state with `limit: true`, one you add or rename included, and refuses a state without it. A limit in `wip/kanban/board.md` on a state without `limit: true`, an alias of one, or a name the workflow lacks is dropped by the board's next write, so `flai check` reports it as `board.wip-state` at its line: give the state `limit: true` or remove the line.

   An added state of the `active` kind runs the story's agent as `in-progress` does, but `flai serve` stops the story's dev server there, since it still reads the baseline's kinds for that ([I-0402](../../../design/issues/I-0402-flai-serve-stops-the-dev-server-of-a-story-in-a-state-a-project-s-workflow-adds.md)).

4. Adding a state needs nothing else, even when the acceptance moves to leave from it, as it moves from `review` to `validate` when you add the lane. Your archived items keep the acceptance they recorded from the old state, and you edit none of them. `flai check`'s `item.sequence` passes over an archived item's acceptance from a waiting state the acceptance no longer leaves. An item still under `wip/kanban` is judged against the new board, as before.

## Add a rule to a move

Add the rule's name to the move's `rules`. A rule is a check flai implements; the file names one and cannot define one. The rules, what each checks, the item types it applies to, and its default severity are in ADR-0301 §4. `flai check` lists the names when the file gives one it does not know.

Each rule refuses or warns by default. Set `severity` to change it for one move: `refuse` stops the move, `warn` lets it through and says why.

For example, the baseline's move to review refuses a story with a criterion neither ticked nor waived by you ([Waiving a criterion](../../users/flai.md#waiving-a-criterion)). To let such a story into review with a warning, give `{rule: criteria-ticked, severity: warn}` in that move's `rules`.

The rule `no-open-question` refuses a story whose narrative has an open question under `## Open questions`. It also refuses while a thread on the story, on one of its tasks, or on its narrative is open, or answered and not resolved ([ADR-0410](../../../design/adrs/0410-a-story-s-move-to-review-refuses-while-a-thread-on-it-is-open-or-answered-and.md)). It passes over the threads the move to review resolves itself: the answered threads the story's agent opened, and flai's send-backs to the agent ([Moving work](../../users/flai.md#moving-work)). A thread file flai cannot read refuses the move too. Give it `{rule: no-open-question, severity: warn}` to let the story into review with its threads named.

```yaml
  # the pull refuses a held story, where the baseline only warns
  - {from: ready, to: in-progress, effects: [pull], rules: [not-blocked, {rule: not-held, severity: refuse}, task-after]}
```

A rule applies only to the item types it names, and a move's `types` narrows it further. For a rule flai lacks, ask for a story that adds it.

A story that adds a rule to flai may name it on the board in the same story ([ADR-0427](../../../design/adrs/0427-flai-runs-a-workflow-file-that-names-a-rule-it-does-not-implement-without-that.md)). This matters only in a repository that builds flai itself:

1. The host's flai must carry ADR-0427: the first release whose notes name S-1109, or a newer one. An older flai refuses a file with a rule it does not know, and stops every command and `flai serve` on the project.
2. From the acceptance until the release with the rule is installed, the host's flai makes the moves without the rule, and warns at each, naming it. `flai check` with that flai reports the error `workflow.rule` on main.
3. Publish the release and install it. The first publish from it raises `flai.minimum`, and from then a flai that lacks the rule stops and names the release to install.

The rule `verified` comes with a move's `verify` ([below](#name-the-suites-a-step-runs)): you need not list it. List it in `rules` to place it among the others; listed on a move with no `verify`, it needs every suite.

## Choose what each step verifies

This board keeps the move to review and the acceptance to the fast suites. It runs the slow suites once before the acceptance, and again at the publish. It is the template's board with an `integration` state added and the suite keys changed. Its whole front matter:

```yaml
title: Board
updated: 2026-11-28
status: active
states:
  - {name: backlog, kind: queue, initial: true, order: true}
  - {name: ready, kind: queue, order: true, limit: true}
  - {name: in-progress, kind: active, limit: true}
  - {name: review, kind: waiting, limit: true}
  - {name: integration, title: Integration, kind: waiting, runs: {suites: [integration, smoke], kluster: [deploy, checks]}}
  - {name: done, kind: accepted}
  - {name: cancelled, kind: cancelled}
transitions:
  - {from: backlog, to: ready, effects: [commit], rules: [criteria-present, not-draft, after-done]}
  - {from: ready, to: in-progress, effects: [pull], rules: [not-blocked, not-held, task-after]}
  - from: in-progress
    to: review
    rules: [has-task, no-open-question, clean-worktree, rebased, criteria-ticked]
    verify: [static, behavior]
  - {from: review, to: integration, types: [epic, story], rules: [children-closed, criteria-ticked], verify: [static, behavior]}
  - {from: integration, to: done, types: [epic, story], by: [acceptance], effects: [accept], rules: [children-closed, criteria-ticked, kluster-verified], verify: [static, behavior]}
  - {from: review, to: done, types: [task], rules: [children-closed]}
  - {from: in-progress, to: done, types: [task], rules: [children-closed]}
  - {from: review, to: in-progress, effects: [send-back], rules: [reason-given, not-blocked, task-after]}
  - {from: integration, to: in-progress, effects: [send-back], rules: [reason-given, not-blocked, task-after]}
  - {from: in-progress, to: ready, rules: [criteria-present, not-draft, after-done]}
  - {from: ready, to: backlog}
  - {from: [backlog, ready, in-progress], to: cancelled, effects: [cancel], rules: [reason-given]}
  - {from: [review, integration], to: cancelled, by: [cascade], effects: [cancel], rules: [reason-given]}
  - {from: cancelled, to: backlog, effects: [reopen], rules: [parent-open]}
verify_at: {batch: [static, behavior], publish: [integration, smoke], ci: all}
timers:
  - {name: lead, title: Lead time, from: created, to: completed}
  - {name: cycle, title: Cycle time, from: {first: in-progress}, to: completed}
  - {name: queue, title: Queue time, sum: [ready], until: {first: in-progress}}
  - {name: review, title: Review time, sum: [review]}
```

What each step does on this board:

- **The move to review** gives `verify: [static, behavior]`. The close-out before it runs those two suites. The move refuses until both passed at the story's head, since the `verify` gives no `severity`.
- **The state `integration`** is of the `waiting` kind and sits between `review` and `done`. Its `runs` names the `integration` and `smoke` suites and the cluster's `deploy` and `checks`. A story entering it is rebased onto main, runs both suites, and is then deployed and checked ([Run suites and the cluster in a state](#run-suites-and-the-cluster-in-a-state)).
- **`review`** gives no `runs`, so a story entering it runs nothing and is not deployed.
- **The move on to `integration`** gives `verify: [static, behavior]` too. A close-out asked for in `review`, such as Rebase and resolve's, runs the suites the moves out of `review` need, so it runs only the fast suites. Were no move out of `review` to give `verify`, it would run every suite.
- **A failure in `integration`** sends the story back to `in-progress`, by the move with the `send-back` effect out of the state.
- **The acceptance** leaves from `integration` and gives `verify: [static, behavior]`. A change to main that only the slow suites select does not hold it in `integration` ([what the acceptance's gates read](../../../design/system/workflow.md#what-the-acceptances-gates-read-s-0808)).
- **The rule `kluster-verified`** moves from the move to review to the acceptance, since the cluster deploys the story on entering `integration`.
- **`verify_at`** gives the other points their suites. The merge queue's batch runs the fast suites. The publish runs the slow suites at main's head before it tags ([Run suites before a publish](#run-suites-before-a-publish)). CI runs every suite.

Three things the example shows:

- The file gives `verify`, `runs`, and `verify_at`, so flai reads it exactly as written. A key it leaves out names nothing. So `verify_at` gives `batch` and `ci` as well as `publish` ([Name the suites a step runs](#name-the-suites-a-step-runs)).
- The template's `integration` and `smoke` tiers are `all_only`. A state's `runs` and the publish run each suite as `--all` does, so those tiers run there.
- A cluster step is skipped where no cluster is configured: no `kluster:` block, no `deploy`, or the `kluster` host action off. The job records the skip, and a skip never holds the story. Without a cluster, entering `integration` runs the rebase and the two suites alone.

To see the suites each step ran:

- **The close-out and the move to review.** `flai verify S-nnnn --last` prints the story's last run, with a line naming its suites when it ran fewer than every suite ([Verify a story before review](../../users/flai.md#verify-a-story-before-review)). The dashboard's review page groups the tiers by suite, and names the suites each move out of the story's state needs and how each stands at the head ([Reviewing a story](../../users/flaiover.md#reviewing-a-story)).
- **Entering `integration`.** The review page shows the job as `Runs on entering integration`, with each step and how it went. Its record and log are under `.flai-cache/verify/jobs/`.
- **The publish.** `flai release --pending --dry-run` names the suites a publish would run, and runs none. Each tier's output is in `.flai-cache/publish/<UTC time>/<tier>.log`.

## Add a timer

A timer reads the moves every item already records, so it covers past items too. It is the time between two points, or the sum of the time spent in some states:

```yaml
timers:
  - {name: lead, title: Lead time, from: created, to: completed}
  # ... the baseline's other timers
  - {name: acceptance-wait, title: Acceptance wait, from: {first: review}, to: completed}
  - {name: qa-time, title: QA time, sum: [qa]}
```

A point is `created`, `completed`, `{first: <state>}`, `{last: <state>}`, or `{first: {kind: <kind>}}` and `{last: {kind: <kind>}}`. `until: <point>` bounds a sum. The fields are in ADR-0301 §5. `flai stats` reports the baseline's four as lead, cycle, queue, and review time, and each of the workflow's own timers after them, for past items too ([Workflow timers](../../../design/system/metrics.md#workflow-timers-s-0752)).

## Rename a state

flai never rewrites an item's `status` or its history. Give the state its new name and list the old one in its `aliases`, then rename it in every move and timer:

```yaml
states:
  - {name: doing, kind: active, limit: true, aliases: [in-progress]}
transitions:
  - {from: ready, to: doing, effects: [pull], rules: [not-blocked, not-held, task-after]}
```

flai reads an item that names `in-progress` as being in `doing`, counts its time there, and writes `doing` from then on. Keep the alias while any item, archived ones included, names it.

## Remove a state with items in it

Take the state and its moves out, and list its name in the `aliases` of the state its items go to:

```yaml
states:
  - {name: review, kind: waiting, limit: true, aliases: [qa]}
```

Its items read as being in `review`, and the time they spent in `qa` counts as time in `review`, in every figure and timer.

Changing a state's `kind` changes how flai reads all of the state's time, past time included.

## Name the suites a step runs

Each test tier in `system-flow.yaml`'s `tests` belongs to a suite: its `suite`, or its own name when it gives none. A project made from the template has `static`, `behavior`, `integration`, and `smoke` ([Run the tests for what changed](../../users/flai.md#run-the-tests-for-what-changed)). The workflow file names suites in three places ([ADR-0312](../../../design/adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md)):

- `verify` on a move: the suites a story's move needs its last `flai verify` to have passed.
- `runs` on a state: the suites, and the cluster's `deploy` and `checks`, that flai runs when a story enters the state.
- `verify_at` at the top level: the suites the merge queue's `batch`, the release's `publish`, and `ci` run.

Each takes `all`, every suite, or a list of suites. One suite is a list of one, `[static]`. A move by default refuses when its suites have not passed. To let it through with a warning, give `verify` as `{suites: ..., severity: warn}`.

The mapping form of `verify` also takes `when`, a map from a suite to a list of path patterns in the language a tier's `paths` uses ([ADR-0359](../../../design/adrs/0359-a-transition-s-verify-gives-when-path-patterns-per-suite-so-that-while-the.md)):

- While the merge queue can batch, a move by the transition needs a suite in `when` only for a story whose claim or changed paths match one of the suite's patterns. Otherwise the suite's tiers are left to the batch and recorded `queued`, which the move counts as passed.
- While the queue cannot batch, the move needs every suite `verify` names, `when` or not.
- Under `suites: all`, `when` conditions only the suites it names, so a suite added later is needed without condition.
- Under a list of suites, `when` names only suites the list names.
- `verify_at` and a state's `runs` take no `when`.

The baseline gives today's behaviour: the move to review needs every suite, at `warn`; the acceptance needs every suite; review runs the cluster's deploy and checks; and the batch and CI run every suite. A project that keeps the move to review and the acceptance to its fast suites, and runs the slow ones at publish:

```yaml
states:
  # ... the baseline's other states
  - {name: review, kind: waiting, limit: true, runs: {kluster: [deploy, checks]}}
transitions:
  # ... the baseline's other moves
  - from: in-progress
    to: review
    rules: [has-task, no-open-question, clean-worktree, rebased, criteria-ticked, kluster-verified]
    verify: {suites: [static, behavior], severity: warn}
  - {from: review, to: done, types: [epic, story], by: [acceptance], effects: [accept], rules: [children-closed, criteria-ticked], verify: [static, behavior]}
verify_at: {batch: [static, behavior], publish: [integration, smoke], ci: all}
```

A project that runs its slow suites before review only for a story that touches its code, and leaves them to the batch for the rest, gives them in `when` on the move to review and on the acceptance:

```yaml
transitions:
  # ... the baseline's other moves
  - from: in-progress
    to: review
    rules: [has-task, no-open-question, clean-worktree, rebased, criteria-ticked, kluster-verified]
    verify: {suites: all, severity: warn, when: {integration: ["src/**"], smoke: ["src/**"]}}
  - {from: review, to: done, types: [epic, story], by: [acceptance], effects: [accept], rules: [children-closed, criteria-ticked], verify: {suites: all, when: {integration: ["src/**"], smoke: ["src/**"]}}}
verify_at: {batch: all, ci: all}
```

The acceptance's `when` makes a hand acceptance wait, while the queue batches, for the tiers of those suites that the story's close-out left to the batch ([Accepting by hand while the queue batches](../../users/flai.md#accepting-by-hand-while-the-queue-batches)).

Once any transition's `verify` gives `when`, flai ignores `queue` and `when` on every tier in `system-flow.yaml`'s `tests`: remove them. `flai check` advises each tier that sets `queue` with `manifest.tests-retired`. Before then it gives the lines to write here, `when` included, and from then it says flai ignores the tier's keys. A suite whose tiers give different `when` lists gets their union, and the check says so. A suite that mixes a `queue` tier with `when` and a tier without `queue` gets no `when`: the check advises giving the `queue` tier a suite of its own ([what stands in place of queue and when](../../../design/system/workflow.md#what-stands-in-place-of-queue-and-when-s-0813)).

Since S-0807 a story's move and its close-out read `verify` ([The move needs the suites passed at the head](../../users/flai.md#the-move-needs-the-suites-passed-at-the-head)):

- A move by a transition with `verify` runs the rule `verified` at `verify`'s severity. It needs the story's last `flai verify` to have passed each suite `verify` lists at the head of the story's branch. On the baseline the move to review warns until every suite passed there.
- The close-out runs the tiers its paths select of the suites the moves out of the story's state need, every suite when one of them gives `all` or none gives `verify`. With the example above it runs `static` and `behavior` alone. `flai verify S-nnnn --all` runs every suite.
- The acceptance runs no `verified`.

The acceptance's gates read the `verify` of the move with the `accept` effect: a story waits in review, and the merge queue holds it, only for the suites that list names, and `flai accept --dry-run` names a listed suite its last `flai verify` did not run ([what the acceptance's gates read](../../../design/system/workflow.md#what-the-acceptances-gates-read-s-0808)).

The merge queue's batch runs the suites `verify_at.batch` names, over the merge of its stories.

A state's `runs` decides what `flai serve` runs when a story enters the state, as [run suites and the cluster in a state](#run-suites-and-the-cluster-in-a-state) says.

`flai test --at <point>` runs the suites `verify_at` names for `ci`, `batch`, or `publish`, for a project's CI or by hand ([Run a project's suites in CI](../../users/flai.md#run-a-projects-suites-in-ci)).

The publish runs the suites `verify_at.publish` names, as [run suites before a publish](#run-suites-before-a-publish) says.

The keys need a flai that knows them. The first publish from the flai release that carries them raises `flai.minimum` in `system-flow.yaml`, and from then an older flai stops before it reads the file, naming the release to install ([Keeping the host's flai current](../index.md#keeping-the-hosts-flai-current)). Before that publish, an older flai refuses a file that uses them with its parse error, an unknown field.

`when` inside `verify` is such a key too: the first publish from the release that carries it raises `flai.minimum` to that release, and an older flai refuses a file that gives it.

## Run suites and the cluster in a state

A state's `runs` is what `flai serve` runs each time a story enters the state, with no agent ([what a state's runs starts](../../../design/system/workflow.md#what-a-states-runs-starts-s-0810)). It runs one job per entry. The job rebases the story's branch onto main, runs each suite the state names, then the cluster's steps it names. A story entering a state whose `runs` names `deploy` is deployed there into its kluster namespace, and its checks run there when `runs` names `checks` ([kluster.md](../../../design/system/kluster.md#what-happens-when)). No other state deploys it. The baseline names the cluster's steps on review alone, so on the baseline a story is deployed when it enters review. The template's board names them on the validating lane alone.

An `integration` state between `review` and `done`, which runs the `integration` suite and deploys and checks the story on the cluster before you accept it:

```yaml
states:
  # ... backlog, ready, and in-progress as in the baseline
  - {name: review, kind: waiting, limit: true}
  - {name: integration, kind: waiting, runs: {suites: [integration], kluster: [deploy, checks]}}
  # ... done and cancelled as in the baseline
transitions:
  # ... the baseline's other moves, less its review -> done for epics and stories
  - {from: review, to: integration}
  - {from: integration, to: done, types: [epic, story], by: [acceptance], effects: [accept], rules: [children-closed, criteria-ticked], verify: all}
  - {from: integration, to: in-progress, effects: [send-back], rules: [reason-given, not-blocked, task-after]}
  - {from: integration, to: cancelled, by: [cascade], effects: [cancel], rules: [reason-given]}
```

Here `review` gives no `runs`, so a story entering it runs nothing and is not deployed. The acceptance now leaves from `integration`, so the acceptance and the merge queue take stories from there.

- **A pass** leaves the story in the state.
- **A failure** sends the story back by the move with the `send-back` effect out of the state, here `integration` to `in-progress`. A rebase that stops on conflicts or a suite that fails opens a thread `Acceptance sent back: S-nnnn's job on entering integration: ...`. A failed deploy or checks run opens the kluster's own thread. `flai serve` starts the story's agent on the thread, and runs the job again when the story is back in the state. A state with no `send-back` move out of it keeps the story where it is, and the job records why.
- **A cluster step that cannot run** is skipped, and the job records why: no `kluster:` block, no `deploy`, the `kluster` host action off, or, in a state of the `active` kind, no agent namespace free. A skip never holds the story.
- **The `kluster-verified` rule** is checked by the move whose transition names it, at the severity it gives. The baseline names it at `warn` on `in-progress` to `review`. Give it `{rule: kluster-verified, severity: refuse}` to stop a move whose namespace is not deployed and checked at the head ([Add a rule to a move](#add-a-rule-to-a-move)).

`flai serve` keeps the job's record and log under `.flai-cache/verify/jobs/`, as `S-nnnn.state.json` and `S-nnnn.state.log` ([the close-out job](../../../design/system/flai-cli.md#the-close-out-job)).

## Run stories onto main through the validating lane

The template's board has the validating lane, `validate`, after `review` ([ADR-0394](../../../design/adrs/0394-a-validating-lane-a-state-of-the-waiting-kind-after-review-with-a-wip-limit-of.md)). It is a state of the `waiting` kind with a WIP limit, and the only state a story's or an epic's acceptance leaves from. It lands stories on main one at a time, each verified over the main it lands on.

- **Approval.** A story waits in `review` for your approval. Your acceptance of a story in review approves it and lands nothing, from `flai accept`, `flai move <story> done`, the board, or the review page. So does the orchestrator's under `accept_reviews`, and `flai queue add`. `flai queue remove` withdraws an approval.
- **The pull.** `flai serve` moves approved stories into the lane, first approved first, while the lane is under its limit. No agent may make that move; you may, by hand.
- **The job.** On entry, the lane's state job rebases the story onto main, runs the `integration` and `smoke` suites, then the cluster's deploy and checks. When they pass, `flai serve` lands the story as its approver, with `flai accept <story> --lane <job>`.
- **Main moving.** When main moves by paths that overlap the story's change, the job starts again over main's new head. The approval is kept, and nothing is sent back.
- **When a story lands.** `flai serve` rebases each story waiting in `review` whose branch main's new paths overlap, at once, and syncs each story in progress the same way ([ADR-0401](../../../design/adrs/0401-when-main-s-head-moves-flai-serve-rebases-each-story-waiting-before-the.md)). A clean rebase leaves the story in `review` with its approval and its place in line, and its close-out runs again only the tiers main's overlapping paths select. A rebase that stops on conflicts goes to the merger while the `rebase-merge` host action is on, or else to the story's agent on a thread `Rebase stopped: S-nnnn`, and the story stays in `review`. Until the rebase is finished and a close-out has passed at its head, an approved story's card in review says why the lane passes it over: `rebase_unsettled`, then its stale verify. So a story usually enters the lane already rebased.
- **Failures.** A failing suite, or a failed deploy or checks run, sends the story back to `in-progress` with a thread for its agent, and frees the lane at once. A rebase in the lane that stops on conflicts returns the story to `review` with its approval kept, frees the lane, and goes to the merger or the story's agent as above; it sends the story back only when neither can take it. A landing refused for the story's own reason, such as an open thread, returns it to `review` without its approval.
- **Where you see it.** `flai serve journal` lists each rebase it asked or handed over under `resolve.job` (`asked`, `handed to the merger`, `handed to its agent`), each return from the lane under `lane.returned`, with `approval by <who> kept` for a conflict, and each sync of a story in progress under `stream.synced`. The board's lane gives each story's last exit from the lane, with `kept` naming whose approval a return kept. Nothing reaches you for a conflict alone: only the blocks the merger leaves open wait for you ([The rebase-merge host action](../index.md#the-rebase-merge-host-action-the-merger-on-a-storys-rebase-s-1027)).
- **The merge queue.** While the board has the lane, the merge queue builds no batch, and `merge_queue.batch_max` and `merge_queue.coalesce` do nothing. `flai check` advises `workflow.lane-merge-queue` on each of them in `system-flow.yaml`; remove them, or keep them for a board without the lane. `--strict` passes over the advice. `flai queue hold` holds the lane's pull.

How `flai serve` runs it, step by step, is in [the validating lane](../../../design/system/workflow.md#the-validating-lane-e-0041). What you see of it on the dashboard is under [Board](../../users/flaiover.md#board) and [Reviewing a story](../../users/flaiover.md#reviewing-a-story).

To carry the lane over to a board of your own, change these lines of the baseline's front matter as the template's file does:

```yaml
states:
  # ... backlog, ready, and in-progress as in the baseline
  - {name: review, kind: waiting, limit: true}
  - {name: validate, aliases: [validating], kind: waiting, limit: true, runs: {suites: [integration, smoke], kluster: [deploy, checks]}}
  # ... done and cancelled as in the baseline
transitions:
  # ... the baseline's other moves, less its review -> done for epics and stories and its review -> cancelled
  - {from: review, to: validate, types: [story], by: [flai, operator], rules: [children-closed, criteria-ticked]}
  - {from: review, to: validate, types: [epic], rules: [criteria-ticked]}
  - {from: validate, to: done, types: [epic, story], by: [acceptance], effects: [accept], rules: [children-closed, criteria-ticked, kluster-verified], verify: all}
  - {from: validate, to: in-progress, effects: [send-back], rules: [reason-given, not-blocked, task-after]}
  - {from: validate, to: review, types: [epic, story], rules: [reason-given]}
  - {from: [review, validate], to: cancelled, by: [cascade], effects: [cancel], rules: [reason-given]}
```

`review` runs nothing here: the cluster deploys the story when it enters the lane. An epic follows its last story into the lane, so the epic's move there has no `children-closed` rule; its acceptance keeps it. A task never enters the lane.

### Rename a lane named validating

The template first named the lane `validating`, titled Validating. A board that still has that name works as before, and `flai upgrade` does not say it lacks the state. To take the new name, in a story, once no story is in the lane:

1. Give the state's line the name `validate` and `aliases: [validating]`, and remove its `title`, as above. A column with no title shows the state's name.
2. Write `validate` in every move that names `validating`.

Leave the limit in `wip/kanban/board.md` as it is: flai reads a limit under `validating` as the limit of `validate`, and the board's next write names it `validate`. `flai move <story> validating` still takes the old name; `flai board limit` takes `validate` alone ([Rename a state](#rename-a-state)).

### Set the lane's limit

The lane's limit lives in `wip/kanban/board.md`, as every limit does. Set it with `flai board limit validate <n>`, or **Change WIP limit…** in the lane's menu on the dashboard's board. A lane with no limit set, or 0, has the limit 1. `flai serve` never pulls past it; a move by hand past it warns and is made.

`wip/kanban/board.md` is the main checkout's. Set the limit there once the story that adds the lane is accepted: until then main's board has no such state, and the board's next write drops a limit set for it. Meanwhile the lane has 1.

### What a limit above 1 trades away

With a limit of 1, each story is rebased, verified, and landed over the main it lands on, and nothing lands under it. With 2 or more, the stories in the lane run their jobs side by side. Each landing moves main under the others, and they can overtake and stale each other again, as stories in review do on a board without the lane. A job whose story main's move overlaps starts again, so a higher limit can spend more on restarted jobs than it saves in waiting. Raise it only when the lane's wait is longer than its restarts would cost.

### Take the lane out

In a story, as for any change to the board:

1. Move the transition with the `accept` effect back to leave from `review`: `{from: review, to: done, types: [epic, story], by: [acceptance], effects: [accept], rules: [children-closed, criteria-ticked], verify: all}`.
2. Remove the `validate` state and every move into or out of it, and take it out of the cascade's `from`.
3. Put `validate`, and its alias `validating`, in `review`'s `aliases`, so that an item whose history names either reads as having been in review ([Remove a state with items in it](#remove-a-state-with-items-in-it), ADR-0301 §6).
4. Give the cluster's steps back to review, `runs: {kluster: [deploy, checks]}`, and `kluster-verified` back to the move to review alone, if you want them as the baseline has them.
5. Once the story is accepted, remove the lane's line from `wip_limits` in `wip/kanban/board.md`. `flai check` reports it as `board.wip-state` until then, and the board's next write drops it.

The merge queue then builds batches again, under its host action and its keys.

## Run suites before a publish

Since S-0811 a publish runs the suites `verify_at.publish` names before it tags anything ([ADR-0312](../../../design/adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md) §6). The baseline names none, so a publish runs no tier until you add the key.

1. In the story's worktree, add `publish` to `verify_at` in the front matter of `design/workflows/board.md`. Keep `batch` and `ci`: a key you leave out names nothing.

   ```yaml
   verify_at: {batch: all, publish: [integration, smoke], ci: all}
   ```

   `publish: all` runs every suite. A suite no tier has is `workflow.suite` in `flai check`.
2. See what a publish would run: `flai release --pending --dry-run` names the suites and their tiers and runs none.

From then on `flai release --pending`, the board's Publish, and the orchestrator's `release_publish` run those suites at the main branch's head once something is pending and the remote's check passes. Each suite runs every tier of it but manual ones, as `flai test --suite <suite> --all` does, in the order you named them. Each tier's whole output is kept in `.flai-cache/publish/<UTC time>/<tier>.log`. `flai push --pending` does not run them.

When a tier fails, nothing is applied, committed, tagged, or pushed, and `flai release --pending` exits 5. Its last line names the tier, its suite, the head, and the log:

```text
publish refused: tier smoke of suite smoke failed at 1a2b3c4, which verify_at.publish in design/workflows/board.md runs before a release, so nothing was applied, committed, tagged, or pushed; its whole output is in /home/me/project/.flai-cache/publish/20261118T091500Z/smoke.log: fix it on the main branch, then run flai release --pending again
```

The board's Publish shows the same message as a refusal, and the host journal records the publish as `refused`. A suite that cannot be run, such as one no tier has, is refused the same way with exit 5.

To recover:

1. Read the log the message names.
2. Fix the cause on the main branch, through a story as for any change, or fix the tier itself if it is what broke.
3. Run `flai release --pending` again, or Publish from the board. It runs the suites again at the new head.

## Before the story is accepted

1. In the story's worktree, run `flai check --strict`. It checks the branch's file, and the items against it. The codes are `workflow.file`, `workflow.rule`, `workflow.timer`, `workflow.state`, `workflow.unreachable`, `workflow.dead-end`, `workflow.no-pull`, `workflow.no-accept`, `workflow.item`, `workflow.suite`, and `workflow.suite-unnamed`; what each means and what clears it is under [Check the repository](../../users/flai.md#check-the-repository).
2. Fix every error. While the file has one, but `workflow.rule` and `workflow.suite`, every command run in that checkout and `flai serve` refuse to open the project, and the MCP server refuses each tool call, naming the finding:

   ```text
   open the project at <root>: its workflow file cannot be run: <path>:<line>: <code>: <message>; fix the file, or remove it to run the baseline workflow flai carries
   ```

   Only `flai check` still runs. With `workflow.rule`, a rule this flai does not implement, commands run, and each move skips the rule with a warning. Correct the name, or upgrade flai if a newer one has the rule. A warning, `workflow.unreachable`, stops nothing. Neither does `workflow.item`, an item naming a state the file lacks: add that name to an `aliases`.

   The two suite findings stop nothing either; `flai check` reports them, and `--strict` fails on them. `workflow.suite`, an error, is a suite the file names that no tier in `system-flow.yaml`'s `tests` has: name a suite a tier gives, add `suite: <name>` to the tier it belongs to, or give `all`. `workflow.suite-unnamed`, a warning, is a suite with a tier that is not `manual` which nothing in the file names, so no step runs it: name it in a `verify`, a `runs`, or `verify_at`, give `all` somewhere, or mark its tiers `manual: true`. A file that gives none of `verify`, `runs`, and `verify_at` reads as the baseline's and gets no `workflow.suite-unnamed`.
3. Look at the board in the worktree: `flai board` there shows the branch's columns. A move made there follows the branch's file, but writes the item in the main checkout, where the old board still runs: an item moved into a new state is a `workflow.item` finding on main until the story is accepted. To try moves freely, copy the file into a scratch project made with `flai new`.
4. Commit, and move the story to review. Accept it yourself. A story that changes the file is the operator's to accept, never the orchestrator's or the merge queue's (ADR-0301 §7), and flai enforces both. `flai accept` refuses anyone but you, the orchestrator's dry run lists the blocker `workflow_file`, and `flai queue` lists the story not eligible with the kind `workflow_file` and never batches it; while the queue batches, your acceptance lands it by hand. `flai doc save` without `--story`, and so the dashboard's save on main, refuses the file, and takes it only on a story's branch.
5. Once it is accepted, main runs the new board: the main checkout's commands, `flai serve` at its next look, the MCP server at its next call (it reads the file again when it changed), and the dashboard through `flai serve`. A story's worktree runs its own branch's file until it takes main in.

## If main's file cannot be run

Every command on main refuses, and `flai serve` logs the finding once. Run `flai check` in the main checkout for the finding. Revert the commit that brought it (`git revert <commit>`), fix the field the finding names, or remove the file to run the baseline, and commit. Then make the change again in a story.

## When the template's baseline changes

`flai upgrade` adds the file only to a project that lacks it, and never writes it after. When the template's baseline changed since the last upgrade, `flai upgrade` lists the file as `keep` and says so, as `--dry-run` does. The lock then records the new baseline, so the next upgrade is silent until it changes again.

```text
the template's baseline design/workflows/board.md changed: the project's file is kept, carry the change over to it in a story
```

When the template's board has a state yours lacks, by its name or an alias, the same line names it, with its kind and whether it has a WIP limit. For the lane:

```text
the template's baseline design/workflows/board.md changed: the project's file is kept, carry the change over to it in a story; the template's board gained the state validate (a waiting state with a WIP limit), which the project's board lacks: carry it over in a story
```

Compare the template's file with yours, and carry over what you want in a story, as above. The lane's lines are under [Run stories onto main through the validating lane](#run-stories-onto-main-through-the-validating-lane).

The template's file gained `verify`, `runs`, and `verify_at` in S-0806. A file you kept from before gives none of them, and flai reads it as giving the baseline's: every suite at `warn` on the move to review, every suite on the acceptance, the cluster's deploy and checks on each state an acceptance leaves from, which is review in the baseline, and every suite at the batch and in CI. It runs what it ran before, and `flai check` warns about no suite. Once you give any one of the keys, flai reads the file as it is written, and a key you leave out names nothing, so carry all three over together ([Name the suites a step runs](#name-the-suites-a-step-runs)).
