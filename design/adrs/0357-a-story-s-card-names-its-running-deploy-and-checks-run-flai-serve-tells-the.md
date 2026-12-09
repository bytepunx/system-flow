---
id: ADR-0357
title: "A story's card names its running deploy and checks run, flai serve tells the dashboard as each starts, moves on, and ends, and the dashboard draws them as two pulsing blue indicators and follows their logs live"
status: accepted
date: 2026-12-09
supersedes: []
superseded_by: []
refines: [ADR-0340]
topics: [flai, dashboard, kluster]
---

# ADR-0357 A story's card names its running deploy and checks run, flai serve tells the dashboard as each starts, moves on, and ends, and the dashboard draws them as two pulsing blue indicators and follows their logs live

## Context

The operator cannot tell when a story's deploy or checks run is running, has failed, or has passed (S-0921). The board shows a story's agent and its close-out ([ADR-0340](0340-a-role-file-may-name-an-indicator-a-hue-and-an-icon-from-vocabularies-flai.md)), but nothing of its kluster jobs or its checks runs. The Deployments page asks `kluster.deployments` again only while a job it knows of runs. The review page follows a checks run only when the run was running as the page loaded.

These jobs start from many places: flai serve's kluster pass, a story's agent asking that pass, the dashboard's `checks.run` and `kluster.deploy`, and a shell. Their state lives under the project's `.flai-cache`:

- A kluster job holds the project's lock and names itself in `.flai-cache/kluster/job.json`. `kluster.Running` reads it, and counts it running only while the lock is held. The namespace's record, `.flai-cache/kluster/deployments/<namespace>.json`, lists the job's steps, each with its outcome and log.
- A checks run writes its state to `.flai-cache/checks/<story>.json` (`serve.ChecksOf`, `serve.ChecksRun`) as it moves from check to check, and its log to `.flai-cache/checks/<story>-<stamp>.log`. The state says `running` and the PID of the check that runs.

flai serve's watcher reports changed files only under the manifest, `design`, `docs`, and `wip` (`watchedPaths`). Nothing under `.flai-cache` reaches the dashboard until a page asks again. A job that dies leaves its file unchanged: `job.json` without its lock, or a checks state that still says `running`.

A story's rebase and resolve job already tells the dashboard as it moves on, through flai serve's `resolve` notification (`tellResolve`, S-0867), which flaiover relays on the live-events socket.

## Decision

A story's board card names its running deploy and its running checks run, flai serve tells the dashboard as each starts, moves to its next step, and ends, and the dashboard draws each as a pulsing blue indicator and follows its log live in a pane that folds.

### 1. The card

`board.get` gives a story's card two fields, filled as `cardCloseOut` fills `closeout`, for a story in a state of the active or the waiting kind:

- `deploy` is the story's namespace's kluster job of kind `deploy`, while `kluster.Running` names it.
- `checks` is the story's checks run, while its state says `running` and the PID it names is alive.

Each is `{"step": "<step>", "started": "<RFC 3339 UTC>"}` (`workitem.CardJob`):

- A deploy's `step` is the name of the step its record says is running: `build`, `build-<component>`, `load`, or `deploy`. It is empty before the first step starts.
- A checks run's `step` is the name of the check that runs, the state's `current`.
- `started` is when the job or the run started.

A card with neither has neither field. A teardown and a promotion fill no card.

### 2. The notifications

flai serve looks at each served project's kluster job and checks runs every second. It compares what runs with what ran at its last look, and tells the dashboard through its channel, as `tellResolve` tells `resolve`. Its first look after it starts tells nothing.

- `kluster` has `{project, kind, story, namespace, step}`, and `outcome` on an end:
  - `kind` is `deploy`, `teardown`, or `promote`; `story` is empty for a promotion.
  - `step` is `started` as the job starts, the name of a step as the record says it starts, or `ended` once `kluster.Running` no longer names the job.
  - `outcome` is the namespace record's outcome: `passed`, `failed`, or `interrupted`. It is left out when no record remains, as after a teardown that passed.
- `checks` has `{project, story, step}`, and `outcome` on an end:
  - `step` is `started` as the run starts, the name of a check as the state says it starts, or `ended` once the state no longer says running or its process is gone.
  - `outcome` is the state's: `passed`, `failed`, `timed-out`, `cancelled`, or `interrupted`. It is left out for a run whose process died with its state still saying running.

flaiover's `AgentHub` emits each as an event of the same name, the registry passes it on with the project's key, and the live-events socket sends `{type: "kluster", story, kind, step}` and `{type: "checks", story, step}`. `events.ts` gives its listeners `kluster(story, kind, step)` and `checks(story, step)`.

- The board reads `board.get` again on either.
- The Deployments page reads `kluster.deployments` again on either.
- A story's review page reads its checks run and its namespace again on either that names the story.

### 3. The indicators

Two built-in entries join the table in `flaiover/src/lib/indicators.ts`. Each pulses.

| key | label | hue | icon | the card shows it while |
|-----|-------|-----|------|-------------------------|
| `deploying` | deploying | blue | `helm` | the card has `deploy` |
| `checking` | running checks | blue | `checklist` | the card has `checks` |

- The tooltip names the step and how long the job has run.
- `helm` joins flai's icons, `roles.IndicatorIcons`, so a role file may name it too. The dashboard draws it as `@lucide/svelte`'s `ship-wheel`, a ship's wheel, not the Helm project's logo.
- `checklist` is in the list already, drawn as `list-checks`.

### 4. The live pane

The Deployments page and the review page show each deploy and each checks run as running, passed, or failed. Each has a pane that folds:

- The pane holds the run's output in a `LogFeed`, read through `log.read` ([ADR-0300](0300-the-dashboard-reads-a-log-flai-wrote-through-log-read-confined-to-the-project-s.md)). A deploy's is the log of the step that runs or last ran, from its record. A checks run's is the log its state names.
- The pane is open while the run runs, and follows its log live. It folds when the run ends. The operator can open or fold it at any time.

## Consequences

- The board, the Deployments page, and the review page show a job that starts anywhere: in flai serve, from the dashboard, or in a shell.
- A deploy or checks run that dies is shown ended within a second, because `kluster.Running` tries the lock and the checks look tries the PID.
- flai serve does one more look a second per project: a read of `job.json` and a try of the lock, a read of the running namespace's record, and a read of each checks state that changed.
- `hostapi` reads a checks run's state, which only `serve` reads today. `serve` imports `hostapi`, so the state's type and its read move to a package both can import.
- A dashboard older than flai passes over the two notifications and the two card fields. A flai older than the dashboard sends neither; the pages still read on load and on their own polls.
- A new built-in indicator is one entry in the table, as ADR-0340 says. `helm` is one more icon in both lists and in the contrast test.

## Alternatives considered

- **Watch `.flai-cache/kluster` and `.flai-cache/checks` and send `change`.** A file says nothing when its job dies: `job.json` stays without its lock, and a checks state stays `running`. Logs in the same folders change on every line. A `change` names a project file, and the dashboard would have to know `.flai-cache`'s layout to read it. Rejected.
- **Send the notifications from the code that runs each job, as `tellResolve` does.** It reaches only the jobs flai serve's kluster pass runs. A checks run from the dashboard or a shell runs in its own `flai checks run` process, which has no channel. Rejected.
- **The dashboard polls `board.get` while a job runs.** It does not know a job started until it asks, and every open board asks again every few seconds. Rejected.
- **One card field with a kind.** A story can have a checks run from a shell while its deploy runs, and the two have two indicators. Two fields, each as `closeout` is, keep one shape per indicator. Rejected.
- **The Helm project's logo for deploys.** The operator asked for a ship's wheel, not the branded logo, and lucide has `ship-wheel`. Rejected.
