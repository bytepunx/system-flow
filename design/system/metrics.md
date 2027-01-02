---
title: Flow metrics
updated: 2027-01-02
status: active
topics: [cli, dashboard, analysis]
---

# Flow metrics

Everything the dashboard charts is derived from work item front matter. This document defines each derived value so `flai stats` and `flaiover` compute the same numbers.

## Derived timestamps per item

An item's figures are readings of its history: its `created` and its recorded transitions ([ADR-0004](../adrs/0004-workflow-states-and-transitions.md)), read against the project's workflow, the baseline's unless it has its own ([ADR-0301](../adrs/0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md)). Lead, cycle, queue, and review time are the values of the workflow's timers of those names, and time in state a sum per state, as [ADR-0305](../adrs/0305-lead-cycle-queue-and-review-time-and-time-in-state-are-readings-of-the-workflow.md) defines them. The state names below are the baseline's.

| Value | Definition |
|-------|------------|
| `created` | Front matter `created` |
| `committed` | `at` of the first transition into the state the workflow's `commit` transition moves to, `ready` |
| `started` | `at` of the first transition into the state the workflow's `pull` transition moves to, `in-progress` |
| `completed` | The timer point `completed`: `at` of the last transition, while the item's state is of kind `accepted` or `cancelled` (`done`, `cancelled`); none while it is open, so an item moved back out of `cancelled` is not completed until it closes again ([ADR-0055](../adrs/0055-a-story-moves-back-one-column-from-ready-in-progress-review-or-cancelled-and.md)) |
| `state_intervals` | The workflow's initial state, `backlog`, from `created` to the first transition; then, for each transition, the interval from its `at` to the next transition's `at`, labelled with the state entered. The last runs to now, and is left out while the item's state is of kind `accepted` or `cancelled` (ADR-0305 §1) |
| `blocked_total` | Sum of `blocked` intervals, open intervals end at now |

## Per item durations

| Metric | Timer on the baseline | Formula | Answers |
|--------|-----------------------|---------|---------|
| Lead time | `lead`: `from: created`, `to: completed` | `completed - created` | How long from idea to delivered |
| Cycle time | `cycle`: `from: {first: in-progress}`, `to: completed` | `completed - started`; a state added between `in-progress` and `review` is inside it | How long once someone started |
| Queue time | `queue`: `sum: [ready]`, `until: {first: in-progress}` | Sum of the `ready` intervals in `state_intervals` that end at or before `started`, with no value unless the item was in `ready` before `started`; `started - committed` for an item never moved out of `ready` but to `in-progress` ([ADR-0190](../adrs/0190-an-item-s-queue-time-is-the-seconds-it-spent-in-ready-before-it-started-so-a.md)) | How long ready work waits, leaving out a stretch back in backlog. Reported at p50 and p85 as the ready wait ([Concurrency and the ready wait](#concurrency-and-the-ready-wait-s-0551)) |
| Review time | `review`: `sum: [review]` | Sum of the `review` intervals, the open one up to now; reported as `wait_review_seconds` ([Waiting](#waiting)) | How long finished work waits for acceptance |
| Time in state | `sum: [<state>]` for each state of the workflow, not a timer of the file | Sum of `state_intervals` per state, keyed by the state's name | Where the process spends time |
| Blocked time | None: a figure for every item | `blocked_total` | How much of cycle time was waiting |
| Estimate error | None | `(cycle time - estimate) / estimate` | How good estimates are, when present |

A timer between two points has no value while either point is none; a sum has none for an item never in its states (ADR-0305 §3). A timer's `counts` says which completed items its aggregates take: `accepted`, the baseline's for all four, leaves cancelled items out of the lead, cycle, and queue time aggregates, which count them in the cancellation rate instead. A workflow that renames a state names the new one in its timers, and the figures follow. The field names in `flai stats --json` stay the same on every workflow.

`flai stats --json` lists every item of the report's type, open or closed, under `items`, each with these values.

## Aggregates

Computed over a window (default 30 days, by `completed`) and groupable by `type`, `nature`, and `parent`. `flai stats --json` gives the report's type as `type`, its now as `generated_at`, and the window as `window_days` and `window_start`. The aggregates over every item of the type are under `summary`, and with `--by`, those of each group under `groups`, one summary per group, in the same shape ([ADR-0343](../adrs/0343-metrics-md-defines-wip-as-the-one-count-flai-stats-reports-and-names-the-stats.md)).

- **Throughput**: items completed per week, one bucket per ISO week of the window, a week with nothing done among them with zero (S-0166). The buckets are `throughput`, each with `week`, `start`, `done`, and `by_nature`; the mean per week is `summary.throughput_per_week`.
- **Cycle time distribution**: median, 85th percentile, and max. The 85th percentile is the number used for forecasting. It is `summary.cycle_time`, beside `summary.lead_time` and `summary.queue_time`.
- **WIP**: one count, `summary.wip`: the items of the report's type in a state of kind `active` or `waiting` when the report is made, `in-progress` and `review` on the baseline ([ADR-0343](../adrs/0343-metrics-md-defines-wip-as-the-one-count-flai-stats-reports-and-names-the-stats.md)). It is not windowed. No field carries WIP over time; the Cumulative Flow chart shows it per day, from `cfd`.
- **Flow efficiency**: `(cycle time - blocked time) / cycle time`, averaged, `summary.flow_efficiency`.
- **Cancellation rate**: cancelled over cancelled plus done, `summary.cancellation_rate`.
- **Time-in-state share**: total time per state as a share of total lead time, the chart that shows which part of the process to optimise, `summary.time_in_state_share`.
- **Burn-up**: per day of the window, the items created so far and those done, under `burnup`: the whole type under `all`, and the items of each parent under its ID, a story's epic.
- **Cumulative flow**: per day of the window, the items in each state at the end of the day, `cfd`, each point a `date` and its `counts` by state.
- **Aging**: the items in a state of kind `active` or `waiting` now, oldest first, `aging`: each with its `age_seconds` since it started, and `over_p85` when that is past `summary.cycle_time`'s 85th percentile.

## Workflow timers (S-0752)

A workflow file defines its timers in its front matter. Each is the time between two points of an item's history, or the time the item spent in the states it names ([ADR-0301](../adrs/0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md) §5 has the forms, the points, and the fields). The baseline's four, `lead`, `cycle`, `queue`, and `review`, are the per-item durations above, under their own field names. A workflow's own timers are the others its file defines, in file order. A workflow that redefines one of the four changes that figure and adds no own timer ([ADR-0317](../adrs/0317-flai-stats-reports-a-workflow-s-own-timers-under-timers-each-item-s-seconds-in.md)).

An own timer is valued per item as the four are, from `created` and the transitions ([ADR-0305](../adrs/0305-lead-cycle-queue-and-review-time-and-time-in-state-are-readings-of-the-workflow.md) §3). It needs no new data, so a timer added to the file has values for every past item, archived ones included. Over the window it is a distribution of the same shape as cycle time, taken over the group's items completed in the window that its `counts` takes and that have a value: with `accepted`, items in a state of kind `accepted`; with `closed`, items of kind `cancelled` too. With no such item the distribution is zeros, as cycle time's is.

`flai stats --json` gives them in three places:

| Field | Holds |
|-------|-------|
| `timers[]` | One entry per own timer: `name`, `title`, `types`, and `counts`, the defaults filled in |
| `items[].timers` | The timer's name to its value in seconds, for each timer whose `types` take the item's type and that has a value for it. Open items count, a sum's open interval up to now. Absent when empty |
| `summary.timers`, `groups[].timers` | The timer's name to its distribution, `count`, `p50_seconds`, `p85_seconds`, `max_seconds`, and `mean_seconds`, for each timer whose `types` take the report's type |

The text report prints each own timer's distribution under its `title`, after cycle time, lead time, and ready wait, in each summary. The baseline has no own timer, so on it the three fields are absent and `flai stats` prints what it printed before S-0752.

## Usage (S-0143, S-0163)

What agents spent on items, from each item's `usage` front matter ([work-hierarchy.md](work-hierarchy.md), [ADR-0051](../adrs/0051-work-items-record-the-tokens-and-cost-their-agents-spent-measured-from-the.md)), and how it is laid out over time ([ADR-0053](../adrs/0053-usage-is-charted-as-spend-over-time-in-buckets-for-every-item-type-at-once-and.md)). An item without `usage`, or with an empty one, has no usage values and is left out of every usage aggregate.

What strategic agents spent on an item, its `usage.strategic` ([ADR-0083](../adrs/0083-a-planner-activity-s-usage-is-charged-to-the-item-it-planned-and-the-items.md)), is reported beside the agents' figures and apart from them: it is never added to any agent figure, total, per-model value, series, or rate below, and an item that carries only `strategic` has its agents' values at zero and is left out of every agent aggregate, as an empty usage is. [Strategic usage](#strategic-usage) defines its values.

| Value | Definition |
|-------|------------|
| Tokens | Sum over the item's models of `input + output + cache_read + cache_write` |
| Cost | Sum over the item's models of `cost`, in US dollars |
| Agent minutes | `seconds / 60` |
| Token rate | Tokens over agent minutes; absent when `seconds` is 0 |
| Per model | The same for each model the item lists: its tokens, its cost, and its tokens over the item's agent minutes |
| Estimated | The item's `estimated` |
| Priced by | The item's `priced_by`, where its cost came from: `gateway`, `harness`, or `estimate`; absent when the item names none. [Where a cost came from](#where-a-cost-came-from-s-0358) defines it and how an item without one reads |
| Empty wakes | The item's `usage.empty_wakes`, 0 without one: on a story, the [empty wakes](#waiting) its agents' logs held when flai serve last measured it; on an epic, its stories' summed; a task carries none ([ADR-0105](../adrs/0105-a-story-s-empty-wakes-the-wait-for-events-calls-of-its-agents-that-timed-out.md), S-0272). Their aggregates are under [Waiting](#waiting), not here. The turns of the story's agent, `usage.turns`, are not among the usage values; they are under [Turns](#turns-s-0293). Nor are its sub-agent runs, `usage.subagents`, under [Sub-agent runs](#sub-agent-runs-s-0958) |

Aggregates cover the items of the report's type that entered `done` in the window and carry usage; cancelled items are left out:

- **Totals**: items, tokens, cost, agent seconds, whether any is estimated, and where their cost came from: the cost per source and the set's source, as [Where a cost came from](#where-a-cost-came-from-s-0358) defines them.
- **Per model**: for each model, the items it worked on, its tokens and cost over them, and its tokens over the agent minutes of those items.
- **Completion against time and cost**: the items in order of `completed` (then ID), each point carrying `completed`, the ID, and the cumulative count of items, tokens, and cost up to and including it. Per model, the same over the items that model worked on, counting that model's tokens and cost. Reported for scripts; no chart draws it since [ADR-0057](../adrs/0057-the-dashboard-charts-agent-time-and-cost-per-item-per-model-over-time-instead.md).

### Where a cost came from (S-0358)

An item's `usage.priced_by` names where its agents' cost came from ([ADR-0132](../adrs/0132-a-story-s-cost-comes-from-its-provider-s-spend-log-when-it-has-a-provider-from.md), S-0357). The provider whose spend log prices a run is the one the run's harness carried at its start, as the run's record keeps it ([ADR-0369](../adrs/0369-a-harness-carries-its-own-provider-and-the-host-s-providers-map-the-manifest-s.md) §3). Its three sources run from the least certain to the most:

| Source | Meaning |
|--------|---------|
| `estimate` | flai estimated the cost from its rates, or apportioned it |
| `harness` | The harness reported the cost itself, as Claude Code does from its own price table |
| `gateway` | The provider's spend log charged it: what the gateway billed for the run's calls |

| Rule | Definition |
|------|------------|
| Sum | An item summed from its children, or a set of items, has the least certain source among those whose usage has models: `estimate` below `harness` below `gateway`. Usage without models adds nothing to it. While none of them names a source, the sum names none either |
| Read source | What a source rule reads: `priced_by` when the item names one; otherwise, as usage written before S-0357 reads, `estimate` when `estimated` is true and `harness` when it is not |
| Mark | What a reader shows beside a cost: `(gateway)`, `(harness)`, or `(estimated)` for the item's or the set's `priced_by`; with none, `(estimated)` when `estimated` is true and nothing otherwise, as before S-0358 |
| Cost by source | Over a set of items, the sum of their agents' cost under each item's read source, every source present, zero when none of the set's cost came from it. The three add up to the set's cost |

A sum uses the read source of each part only once a part names one, so a set of items written before S-0357 names no source and is marked as it was. `priced_by` is the agents' cost's alone: what strategic agents spent is always estimated and stays apart ([Strategic usage](#strategic-usage)). Costs by source are not rounded, as cost is not.

### Strategic usage

Strategic usage is per role ([ADR-0249](../adrs/0249-strategic-usage-is-per-role-a-role-s-activity-is-charged-by-its-role-file-s.md)). A kind is a role the project defines under `design/workflows/roles`, or a built-in agent, and a role's activity is charged, when it is logged, by the rule its role file names in `charge`, under the role's name:

- `item`: to the item its run was started for, as `flai serve` recorded the run, and to the items above it, as a planner activity is charged to the item it planned ([ADR-0083](../adrs/0083-a-planner-activity-s-usage-is-charged-to-the-item-it-planned-and-the-items.md)). A role run for a formula's instance is charged to the instance.
- `named`: split evenly between the work items its entry names, each share to its item and the items above it, as an orchestrator activity is ([ADR-0095](../adrs/0095-an-orchestrator-activity-s-usage-is-charged-evenly-to-the-work-items-it-named.md)).
- `issues`: split evenly between the issues it names, as an analyzer activity is (below).
- `none`: to nothing, as a curator activity is.

The baseline role files give the planner `item`, the orchestrator `named`, the analyzer `issues`, the curator `none`, and the delegate `named`; a built-in agent with no role file keeps that rule. An entry's tokens and cost are those of its `models`, as an agent model's are.

| Value | Definition |
|-------|------------|
| `items[].usage.strategic` | One entry per kind the item's `usage.strategic` lists, in its order (`planner`, `orchestrator`, `analyzer`, `curator`, then every other role by name): `kind`, the role's name, `tokens`, `cost`, `seconds`, and `estimated`, `true` since every charge is apportioned. `[]` when the item's usage has no `strategic` |
| `usage.strategic` | Over the items of the report's type that entered `done` in the window and carry `strategic`, cancelled ones left out: `items`, their count; `tokens`, `cost`, and `seconds`, the sums over every kind; `estimated`, whether any entry is; and `kinds`, the same per kind (`kind`, `items` that carry it, `tokens`, `cost`, `seconds`), in the order planner, orchestrator, analyzer, curator, then every other role by name, only the kinds present. Always present: zeros and `kinds: []` when no item carries any |

An item with `usage` that carries only `strategic` has `items[].usage` with `tokens`, `cost`, and `seconds` 0 and `models: []`.

Since S-0227 ([ADR-0100](../adrs/0100-an-analyzer-activity-s-usage-is-charged-evenly-to-the-issues-it-names-under.md)) an activity under the `issues` rule, such as the analyzer's, is split evenly between the issues it named and charged to each, under the issue's own `usage.strategic`, in the shape an item's has. When `flai issue story` makes a story from an issue, the story carries the issue's entries, and so does its epic; the issue keeps them. `flai stats` counts each spend once in its totals:

- An issue's usage counts while no story was made from it.
- Once a story was made from it, the story's entry counts, under the items, and the issue's does not.
- A story was made from an issue when the issue's `## Remediation` holds the line `Story S-nnnn remediates this issue, created from it at <time>.`, which `flai issue story` writes, and that story is among the items the report reads, archived ones included. With more than one such line, the first story the items hold is the one. A story that only links or names the issue carries none of its usage.

| Value | Definition |
|-------|------------|
| `strategic_issues` | One entry per issue that carries `usage.strategic`, whatever its status, in order of ID: `id`, `title`, `status`; `story`, the story made from it, `""` for none; `counted`, `true` while no story was made from it; and `strategic`, its entries as `items[].usage.strategic` gives an item's. All time, not windowed. `[]` when no issue carries any, or the project has no issues folder |
| `strategic[].issues` | What the issues carry of the kind that no story does: the sum, over the issues with `counted` true, of the cost of their entry of the kind and of its `seconds`. `strategic[].project` leaves it out ([Strategic agents](#strategic-agents-s-0206)) |

An issue's usage is never in the agents' figures, the per-model figures, `usage.strategic`, `usage.spend`, or `strategic_days`: an issue is not an item and is never done in a window. Its usage reaches those only through the story made from it.

### Cost per agent hour and expected cost

| Value | Definition |
|-------|------------|
| `usage.cost_per_agent_hour` | The project's mean cost of an hour of agent work: the sum of the agents' cost over the sum of their `seconds` in hours, over every story, whatever its status, archived ones included, whose `usage` has `source: log` and `seconds` above 0. Not windowed, and of stories whatever the report's type. What strategic agents spent is left out. Absent when no story qualifies |
| `items[].expected_cost` | What the item is expected to cost: `cost`, its `forecast.duration`, or else its `estimate`, in hours, times `usage.cost_per_agent_hour`; `from`, `forecast` or `estimate`, the one used; and `estimated: true`. Present on any item, open or closed. Absent when the item has neither duration, or there is no cost per agent hour |

### Spend over time (S-0163)

Spend is laid out in buckets, for epics, for stories, and for tasks, whatever the report's type. Each type is summed over its own items: a story's usage holds its tasks' and is never added to them.

| Term | Definition |
|------|------------|
| Bucket | An hour, a day, or an ISO week starting Monday, in UTC, named by its start. A day unless asked otherwise. An hour needs a window of 31 days or less |
| An item's bucket | The one that holds the moment it entered `done`. Its whole usage counts there, its agents' figures and its strategic ones apart |
| Series | For a type, one point per bucket from the bucket of the first item of that type done in the window with usage, agents' or strategic, to the bucket that holds now. An item that carries only strategic usage starts the series as one with agents' usage does, so its bucket is a point whose agents' values are zero. A bucket with no such item is a point of zeros. A type with no such item has no points |

A set of items, whether those of a bucket, of a type over the window, or of either that one model worked on, has these values:

| Value | Definition |
|-------|------------|
| Items, tokens, cost, seconds | Their count and the sums of their tokens, cost, and agent seconds. For a model: the items it worked on, its own tokens and cost, and those items' agent seconds |
| Estimated | Whether any of them is |
| Priced by, cost by source | Their sum's source and their cost per source, as [Where a cost came from](#where-a-cost-came-from-s-0358) defines them. A model's set has neither |
| Tokens per item | Tokens over items: the mean an item took |
| Cost per item | Cost over items |
| Minutes per item | Agent seconds over items, in minutes: the mean agent time an item took. Absent also when none of them took agent time ([ADR-0057](../adrs/0057-the-dashboard-charts-agent-time-and-cost-per-item-per-model-over-time-instead.md)) |
| Tokens per minute | Tokens over agent minutes |
| Tokens per dollar | Tokens over cost |
| Mean tokens, mean cost | Of a bucket only: the running mean per bucket, the sum from the first bucket of the series to this one over the number of those buckets |

A value is absent when its divisor is zero.

Each type over the window, and each point of its series, also has `strategic`: `items`, the items among them that carry strategic usage, and `tokens`, `cost`, and `seconds`, what strategic agents spent on those, summed over every kind ([ADR-0083](../adrs/0083-a-planner-activity-s-usage-is-charged-to-the-item-it-planned-and-the-items.md)). It is always present, zeros when nothing was spent, and no other value of the type or the point counts it: the values above, the models, and the running means are the agents' alone.

`flai stats --json` carries each item's usage under `items[].usage`, with its `strategic` list and, since S-0272, `empty_wakes`, and its expected cost under `items[].expected_cost`; and the aggregates under `usage`: `items`, `tokens`, `cost`, `seconds`, `estimated`, `models`, `done`, `by_model`, since S-0163 `bucket` (`hour`, `day`, or `week`) and `spend`, and since S-0225 `strategic` and `cost_per_agent_hour`. `spend` has the keys `epic`, `story`, and `task`, each with the values of its items over the window (`items`, `tokens`, `cost`, `seconds`, `estimated`, `tokens_per_item`, `cost_per_item`, `minutes_per_item`, `tokens_per_minute`, `tokens_per_dollar`), the same per model under `models`, its `strategic`, and the series under `buckets`: each point has `at`, the same values, `mean_tokens`, `mean_cost`, its `models`, and its `strategic`. A rate is `tokens_per_minute`. `tokens_per_hour`, sixty times that, stays beside it on items and models for what was written to flai 1.25.

Since S-0358, `items[].usage` carries `priced_by` when the item names one, and leaves it out otherwise; `usage`, each type under `spend`, and each of its `buckets` carry `priced_by`, their sum's source, left out when it names none, and `cost_by_source`, always present, an object with the keys `gateway`, `harness`, and `estimate`, each a cost in US dollars. Per-model entries carry neither.

## Strategic agents (S-0206)

What each strategic role spent, the planner, the orchestrator, the analyzer, the curator, and every role the project defines, from their activity documents under `wip/agents` ([agent-narrative.md](agent-narrative.md), [ADR-0079](../adrs/0079-the-planner-the-orchestrator-and-the-analyzer-each-log-their-activities-in-one.md)). A role's activity's cost is also charged by its role file's rule ([ADR-0249](../adrs/0249-strategic-usage-is-per-role-a-role-s-activity-is-charged-by-its-role-file-s.md), [Strategic usage](#strategic-usage)): under `item` to the item its run was started for and the items above it, as the planner's ([ADR-0083](../adrs/0083-a-planner-activity-s-usage-is-charged-to-the-item-it-planned-and-the-items.md)); under `named` split evenly between the work items it named and charged to each and the items above it, as the orchestrator's ([ADR-0095](../adrs/0095-an-orchestrator-activity-s-usage-is-charged-evenly-to-the-work-items-it-named.md)); under `issues` to the issues it named, and carried to the story made from an issue, as the analyzer's since S-0227; under `none` to nothing, as the curator's ([ADR-0196](../adrs/0196-the-curator-runs-behind-the-curate-host-action-and-takes-in-what-the-archive.md)). The activity documents and the items are two views of one spend, never added together. What of a document's totals neither the items nor the issues carry is its role's project strategic total: the activities under `none`, those that named no work item or issue, those under `item` whose run had no item, those logged before their role was charged, and any charge that failed. Each entry splits its totals between `items`, `issues`, and `project`, so that the three add up to the document's, to a hundredth of a cent; the project total is worked out here, not written anywhere.

`flai stats --json` carries them under `strategic`, a list with one entry per role the project defines and per document that exists, in the order planner, orchestrator, analyzer, curator, then every other role by name, and an empty list when there is neither. A role with no document yet is listed with zeros, `last_run` `""`, and an empty `log`. The totals are the document's front matter as written, over all time, not the window's; only `log` is windowed. `flai stats` prints the totals, one line per role with what the items carry, what the issues carry, and the project total beside them, and nothing when there are no roles or documents; then one line per issue that carries strategic usage, with its cost and seconds per kind and whether it counts on the issue or on its story. An unreadable document stops `flai stats` with its path and what is wrong, as an unreadable item does.

| Field | Source | Precision |
|-------|--------|-----------|
| `kind` | `kind`: the role's name, `planner`, `orchestrator`, `analyzer`, `curator`, or a role the project defines | |
| `cost` | `accrued_cost`, in US dollars | Four decimals, as written |
| `seconds` | `accrued_seconds`, wall-clock | Whole seconds |
| `activities` | `tasks_completed`, the number of activities logged | |
| `last_run` | `last_run`, when the newest activity ended; `""` before the first | UTC, to the second |
| `items.cost`, `items.seconds` | What the items carry of the kind: the sum, over the items at the top of the hierarchy, those with no parent or a parent that does not exist, archived ones included, of the cost of their `usage.strategic` entry of the kind, its models' costs summed, and of its `seconds`. Each charge is on its item and every item above it, so the items at the top carry every charge once. Zeros when no item carries the kind | Four decimals; whole seconds |
| `issues.cost`, `issues.seconds` | What the issues carry of the kind that no story does: the sum, over the issues from which no story among the items was made, of the cost of their `usage.strategic` entry of the kind, its models' costs summed, and of its `seconds` (S-0227). Zeros when no such issue carries the kind | Four decimals; whole seconds |
| `project.cost`, `project.seconds` | The kind's project strategic total: `cost` less `items.cost` and `issues.cost`, and `seconds` less `items.seconds` and `issues.seconds`, never below zero. Zero below zero, when the items and the issues carry more than the document holds, as when a document is restored from an older commit | Four decimals; whole seconds |
| `log` | The log entries that ended in the window, from its start to the report's now, both included, oldest first | |
| `log[].at` | When the activity ended, the entry's heading | UTC, to the second |
| `log[].seconds` | The entry's wall-clock seconds | Whole seconds |
| `log[].cost` | The entry's cost, in US dollars | Four decimals, as written |
| `log[].estimated` | `true` when the cost was apportioned or priced rather than reported; absent otherwise | |
| `log[].items` | The IDs of the items the activity touched; `[]` for none | |

Their cost and use per day, beside delivery, are in [Strategic use per day](#strategic-use-per-day).

## Planning, waiting, and claims (S-0205)

What the planner's figures, the operator's cost of delay, waiting, and claims come to, for the charts of E-0016 ([ADR-0081](../adrs/0081-flai-stats-reports-forecast-error-cost-of-delay-waiting-holds-touches-drift-and.md)). Each value is of the report's type, as the other aggregates are: a story's here, an epic's with `--type epic`. Per-item values are under `items[]`, absent when an input is. The aggregates are under `forecasts`, `cost_of_delay`, `waiting`, and `claims`, one key per section below. The aggregates cover the items of the type completed in the window, cancelled ones left out, unless a row says otherwise. A series by the day runs from the day that holds the window's start to the day that holds now, one point per day; one by the week, from the ISO week that holds the window's start to the one that holds now.

### Forecasts and estimates

The planner's `forecast` and the human's `estimate` against what happened ([ADR-0074](../adrs/0074-work-items-carry-planning-data-a-story-s-draft-flag-an-epic-s-or-story-s-cost.md)). A positive error is later or longer than forecast.

| Per item | Definition |
|----------|------------|
| `forecast_seconds` | `forecast.duration` |
| `forecast_error_seconds` | Cycle time minus `forecast.duration` |
| `delivery_error_seconds` | `completed` minus `forecast.delivery` |
| `estimate_error_seconds` | Cycle time minus `estimate`. `estimate_error` stays beside it, the same over the estimate |
| `model` | `agent.model`, `(none)` without an agent or a model, on every item ([ADR-0111](../adrs/0111-flai-stats-gives-each-item-the-model-its-forecasts-are-grouped-under.md)) |

`forecasts` has `forecast`, `delivery`, and `estimate`, each over the items with that error: `count`, `p50_seconds`, and `p85_seconds` of the absolute error, and the same per nature under `by_nature` and per story agent model, the item's `model`, under `by_model`. A set with no items has `count` 0 and no percentiles.

### Cost of delay

The `cost_of_delay.value` of an item is what a week of waiting for it costs, in the project's currency ([ADR-0080](../adrs/0080-a-cost-of-delay-stamps-its-inputs-and-its-value-apart.md)). An item waits while it is in `backlog` or `ready`. Its value today is used for all of its history: flai keeps no older values.

| Value | Definition |
|-------|------------|
| `items[].cost_of_delay` | Its `value`; absent without one |
| `items[].cost_of_delay_incurred` | Its value times the seconds it spent in `backlog` or `ready`, up to now, over 604800 (a week) |
| `cost_of_delay.days[].outstanding` | Per column, `backlog`, `ready`, `in-progress`, and `review`, the sum of the values of the items in it at the end of the day (23:59:59 UTC), every column present |
| `cost_of_delay.days[].without_value` | Per column, the same four, the number of the items in it at the end of the day that have no value, every column present, 0 when none (S-0213, [ADR-0112](../adrs/0112-flai-stats-counts-the-open-items-without-a-cost-of-delay-value-per-column-and.md)). The items are those `outstanding` sums over: of the report's type, stories by default and epics with `--type epic`, archived ones included. A task carries no value and is never counted, so with `--type task` every count is 0 |
| `cost_of_delay.days[].incurred` | Over every item, its value times the seconds of the day it spent in `backlog` or `ready`, over 604800. Today ends at now |
| `cost_of_delay.weeks[]` | `week`, `start`, and `incurred`, the same over the week's seconds. The window's first week is whole |
| `cost_of_delay.order` | The ready column's cost of delay projected until each story is pulled, under the pull order, by cost of delay, and by WSJF. Defined below |

Each day point has `date`; each amount is rounded to two decimals once summed. Items without a value add nothing to the amounts; `without_value` counts them, so their absence shows.

#### What the pull order costs (S-0213)

`cost_of_delay.order` projects what waiting for the stories in `ready` now will cost before each is pulled, under three orders, so the dashboard can show what ordering by cost of delay or by WSJF would save ([ADR-0112](../adrs/0112-flai-stats-counts-the-open-items-without-a-cost-of-delay-value-per-column-and.md)). It is always of the ready stories, whatever the report's type. It is a projection from now, not a series over the window: the window does not filter it, and its time axis runs from `at` to `horizon` ([ADR-0054](../adrs/0054-every-chart-spans-the-window-chosen-its-time-axis-runs-from-the-window-s-start.md) covers the series over the window).

| Value | Definition |
|-------|------------|
| `at` | The report's now, `generated_at`, to the second: the projection's start |
| `horizon` | The latest pull of any point of the three series; `at` when no story is placed |
| `series[]` | One entry per order, always all three, in the order `current`, `cod`, `wsjf` |
| `series[].by` | `current`: the board's pull order of the ready column. `cod`: the `cod` policy order of S-0217, value per week, highest first. `wsjf`: the `wsjf` policy order of S-0217, value over `forecast.duration` in hours, highest first ([flai-cli.md](flai-cli.md), `flai order --by`) |
| `series[].points[]` | The first point is `{at, incurred: 0}`, with no `id`. Then one point per placed story, `{at, id, incurred}`: `at` its projected pull, and `incurred` the cumulative cost of the stories pulled up to and including it. The points after the first are in order of pull, ties in the order's sequence |
| `series[].total` | The last point's `incurred`; 0 when no story is placed |
| `saving` | `current`'s `total` less the lower of `cod`'s and `wsjf`'s. Negative when the pull order is already cheaper than both |
| `cheaper` | The order with that lower total, `cod` or `wsjf`; `cod` on a tie |
| `left_out` | The IDs of the ready stories that are not placed, in pull order; `[]` for none |

A story is placed when it has both a `cost_of_delay.value` and a `forecast.duration` that is a positive Go duration. Every order places the same stories, so their totals compare: WSJF needs the duration, and cost of delay needs the value. The ready stories without either are in `left_out` and in no series.

The `cod` and `wsjf` orders are S-0217's policy orders, `flai order --by cod` and `--by wsjf`, applied to the placed stories taken in pull order: ties keep the pull order. A story placed by hand does not keep its place in them (S-0219): they are the policies' own orders.

A story's cost is its value times the seconds from `at` to its pull, over 604800, as `items[].cost_of_delay_incurred` counts it. A story waits only while it is in `backlog` or `ready`, so its cost ends when it is pulled, not when it is delivered.

Each order is played out as `flai forecast` plays out the pull order ([strategic-agents.md § Forecast](strategic-agents.md#forecast)), on lanes, the board's `in-progress` limit:

| Stories | Played out |
|---------|------------|
| In progress | Each holds a lane until its start plus its duration times its busy factor, never before now: its own `forecast.duration`, else the duration `flai forecast` works out. More than the limit free a lane only once enough have finished to bring the count under it. A lane no story holds is free at `at` |
| In review | Hold no lane |
| Placed, in the order's sequence | Each is pulled when the lane that frees first is free, but not before the delivery, as played out here (its start plus its duration times its cycle factor), of any story in its `after` that is in progress or was placed before it in this order; it holds the lane for its `forecast.duration` times its busy factor |
| Backlog, and ready stories left out | Not played out |

The busy and cycle factors are those `flai forecast` works out for the story from history, 1 with too little. With no `in-progress` limit, `flai forecast` pulls every story at once, and so does the projection: every pull is at `at`, and every order costs nothing.

Times are UTC, to the second; a pull is rounded up to the second, and its cost counts to the rounded time, so each point can be recomputed from the JSON. The costs are summed unrounded and each `incurred` is rounded to two decimals when written. `saving` is the difference of the written totals, rounded to two decimals, and `cheaper` compares the written totals. With no story placed, each series has only its first point, every `total` and `saving` are 0, and `cheaper` is `cod`.

### Waiting

The time a story's agent waited for someone else: on its threads while it was in progress, and in review. The orchestrator's replies (S-0220) are told apart from the rest ([ADR-0091](../adrs/0091-a-recommendation-ends-no-thread-wait-and-flai-stats-reports-the-waits-the.md)): a recommendation ends no wait, and the waits that the orchestrator's answers, the operator's confirmations of a recommendation, and `flai serve`'s confirmations of one the operator left unanswered past `orchestration.permissions.confirm_after` ([ADR-0206](../adrs/0206-flai-serve-confirms-an-orchestrator-recommendation-the-operator-left-unanswered.md)) ended are counted apart. A wait goes on while the operator still has to answer or to act ([ADR-0435](../adrs/0435-a-thread-s-wait-goes-on-past-the-delegate-s-leave-and-past-a-decision-whose-act.md)): the delegate's leave ends none, and a decision of the delegate's whose act only the operator can carry out ends none until they write or the thread is resolved. Beside them, the empty wakes count the turns a story's agent spent waking from `wait_for_events` to nothing (S-0272), the turns that S-0272's ending on an open question saves. Under pull-request acceptance, the time in review is also split by whom the story waited on there: the required checks, then the reviewers (S-0396, [ADR-0168](../adrs/0168-under-pull-request-acceptance-flai-stats-reports-a-checks-wait-and-a-reviewers.md)).

| Value | Definition |
|-------|------------|
| A thread's wait | From its first entry to the first later entry by another author that is not a recommendation ([ADR-0090](../adrs/0090-a-thread-entry-is-marked-a-recommendation-in-its-heading-and-cites-its-source.md)), a leave, or a decision with an act. A thread nobody else answered waits until `updated` once resolved, and until now while open; one whose only replies are recommendations or leaves waits on in the same way, until the operator confirms one or someone answers. A leave is the entry in which the delegate leaves the thread to the operator, and a decision with an act is the delegate's that names what only the operator can carry out ([ADR-0433](../adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md) §§ 6, 7). After a decision with an act, the wait ends at the operator's next entry, the manifest's owner's or the story's owner's, or when the thread is resolved, whoever resolves it, and at nobody else's entry in between; the operator is then the one awaited ([ADR-0435](../adrs/0435-a-thread-s-wait-goes-on-past-the-delegate-s-leave-and-past-a-decision-whose-act.md)). Any other decision ends the wait as an answer does |
| Who ended a wait | The orchestrator, when the entry that ended it is by `orchestrator`, the author name of the orchestrator's run (ADR-0087); by timeout, when that entry is by `flai serve` and confirms a recommendation, a line of it starting with the words `Confirmed the recommendation of` and a space ([ADR-0206](../adrs/0206-flai-serve-confirms-an-orchestrator-recommendation-the-operator-left-unanswered.md)); confirmed, when another author's entry confirms one so, the operator's alone; anyone else otherwise |
| `items[].wait_threads_seconds` | The seconds of the union of the waits of the threads anchored to the item or one of its tasks that fall in its `in-progress` intervals, whoever ended them. Absent with no such thread |
| `items[].wait_threads_orchestrator_seconds` | The same over only the waits the orchestrator ended: the seconds of their union that fall in the item's `in-progress` intervals. Time in which such a wait overlaps one someone else ended counts here, so it is never more than `wait_threads_seconds`. Present, 0 or more, whenever `wait_threads_seconds` is |
| `items[].wait_review_seconds` | The seconds it spent in `review`, the open interval up to now. Absent if it was never in review |
| A checks wait | From each push of the story's head, an event of kind `head` in its kept forge state ([ADR-0167](../adrs/0167-flai-serve-reads-each-pull-request-s-required-checks-and-reviews-into-kept.md)), to the first read at or after it after which no required check is `pending`: the `at` of that read's events, replayed in order, each check's state carried from read to read. A head whose required checks had all finished when it was first read, or that has none, waits 0. The next push ends it, at the push, if it is still open |
| A reviewers wait | From the end of a checks wait to the first later event of kind `review` whose state is `approved` or `changes-requested`. One that starts with an approval standing, the latest state of some reviewer, ends as it starts; a requested change standing does not end it, since it stands until its reviewer reviews again, which is what the wait after the fix's push waits for. The next push ends it, at the push, if it is still open. The first approval ends it: the forge contract does not carry how many approvals the main branch's rule requires |
| `items[].wait_checks_seconds` | The seconds of the item's checks waits that fall in its `review` intervals, an open one up to now. Present, 0 or more, when the project is under pull-request acceptance and the item has kept forge state under `.flai-cache/forge/status`; absent otherwise, and always in `local` mode, which loads none |
| `items[].wait_reviewers_seconds` | The same over its reviewers waits. Present exactly when `wait_checks_seconds` is |
| An empty wake | A call by a story's agent itself to the flai MCP tool `wait_for_events` whose result reports `timed_out: true`, no events, and no changed paths ([ADR-0105](../adrs/0105-a-story-s-empty-wakes-the-wait-for-events-calls-of-its-agents-that-timed-out.md), S-0272). On the neutral events a harness's reader turns its log into ([ADR-0130](../adrs/0130-every-harness-meets-flai-through-neutral-contracts-an-adapter-s-capabilities-a.md)), it is a `ToolCall` of `wait_for_events` with no `ParentCall`, so the story's own agent's, paired by its ID with its `ToolResult`, which is not an error and whose text's first JSON object has `timed_out` true, `events` and `changed` empty, and `end` not true. A sub-agent's call, a call refused or failed, a call that answered `end: true`, and a call with no result in the log are not. Claude Code's reader maps its stream-json onto these: the `ToolCall` is a `tool_use` named `mcp__flai__wait_for_events` in an event without `parent_tool_use_id`, and the `ToolResult` is the `tool_result` whose `tool_use_id` is the `tool_use`'s ID, an error when it is `is_error`. flai serve counts them over every log of the agents it started for a story each time it measures the story's usage, and writes the count as `usage.empty_wakes`; `flai stats` reads that, never the logs. A turn whose every call is an empty wake is also a turn of the `empty_wakes` class ([Turns](#turns-s-0293), S-0293): `usage.empty_wakes` counts calls, the class counts turns |
| `items[].usage.empty_wakes` | The item's `usage.empty_wakes`, 0 when its usage has none; with `items[].usage`, absent when the item carries no usage ([Usage](#usage-s-0143-s-0163)) |
| `waiting.empty_wakes` | `count`, the sum of `items[].usage.empty_wakes` over the items of the report's type completed in the window, cancelled ones left out, the items `waiting.weeks[]` counts; and `mean`, `count` over the number of those items that carry agents' usage, those `usage.items` counts, absent when none does. Always present, `count` 0 when none carries any. Stories measured before S-0272's release carry none and count 0 |

`waiting.weeks[]` has `week`, `start`, `items` (those completed in the week), `empty_wakes`, the sum of `items[].usage.empty_wakes` over those items, 0 when none, and `threads`, `review`, `checks`, and `reviewers`, each with `total_seconds`, their sum over those items, and `mean_seconds`, the sum over `items`. `checks` and `reviewers` sum `wait_checks_seconds` and `wait_reviewers_seconds`, an item without them counting 0, so they are 0 in a project in `local` mode or with no kept forge state; they are parts of `review`, never taken out of it. `threads` also has `orchestrator`, `confirmed`, and `timeout`, present in every week, each with `count`, the number of the waits of those items that the orchestrator, the operator's confirmation, or `flai serve`'s confirmation by timeout ([ADR-0206](../adrs/0206-flai-serve-confirms-an-orchestrator-recommendation-the-operator-left-unanswered.md)) ended and that have some part in the item's `in-progress` intervals, and `total_seconds`, the sum over those items of the seconds of the union of those waits that fall in the item's `in-progress` intervals; for `orchestrator` that is the sum of `wait_threads_orchestrator_seconds`. `confirmed` counts the operator's confirmations alone. Each part is a union of its own waits, so with overlapping waits the parts can add up to more than `threads.total_seconds`; each is at most it.

`waiting.longest[]` lists the longest waits of the window on their own, for the table under the agent-waiting chart (S-0215, [ADR-0114](../adrs/0114-flai-stats-lists-the-longest-waits-of-the-window-each-with-its-story-its-thread.md)). Its waits are those of the items of the report's type that are not cancelled, in whatever state, not only those completed in the window: a thread's wait, as above, of each thread anchored to the item or one of its tasks, a review wait for each interval the item spent in `review`, from a transition to `review` to the next transition, or to now while it is there, and, where the item has `wait_checks_seconds`, each of its checks waits and reviewers waits as above. Each wait is listed on its own, never merged with the item's other waits. A wait is listed when `seconds` is more than 0; the ten with the most `seconds` are kept, most first, ties going to the earlier `started`, then to `item` and `thread` in ID order, a review wait after a thread's, a checks wait after a review wait, and a reviewers wait after a checks wait. The list is always present, empty when no wait has a part in the window.

| Field | Definition |
|-------|------------|
| `item` | The item's ID |
| `kind` | `thread`, `review`, `checks`, or `reviewers` |
| `thread` | The thread's ID; absent for a review, checks, or reviewers wait |
| `started` | When the wait started: the thread's first entry, or its creation without entries; the transition to `review`; the push, or the end of the checks wait |
| `ended` | When the wait ended: the entry that ended the thread's wait, or the thread's `updated` once it was resolved with no such entry; the transition out of `review`; the read at which the checks had finished, the review that ended it, or the next push. Absent while the wait is open |
| `seconds` | The part of the wait inside the window, from its start to now; for a thread's wait, only the part of that which falls in the item's `in-progress` intervals, as `wait_threads_seconds` counts it; for a checks or reviewers wait, only the part that falls in the item's `review` intervals |
| `awaited` | Who the agent waited for: the author of the entry that ended the thread's wait, `flai serve` for a wait its confirmation by timeout ended ([ADR-0206](../adrs/0206-flai-serve-confirms-an-orchestrator-recommendation-the-operator-left-unanswered.md)), and the operator, the manifest's owner or else the story's, for a wait for their act that ended when someone else resolved the thread (ADR-0435); the `by` of the transition out of `review`; the required check that finished last; the reviewer whose review ended it. Absent while the wait is open, for a thread resolved with no entry that ended its wait, for a checks wait of a head with no required check or whose checks had finished when it was first read, and for a wait the next push ended |

`flai stats` prints the waiting section only when an item of the type was completed in the window. Under pull-request acceptance, below its line for review it prints `on checks` and `on reviewers`, each `total` and `mean` over the completed items as the review line has them, from `waiting.weeks[].checks` and `reviewers`; in `local` mode it prints neither. After those lines it prints one line for the empty wakes, indented and labelled as they are, `empty wakes  total 12 · mean 1.5 per item with usage`: `waiting.empty_wakes.count`, then its `mean` to one decimal, the part from the `·` on left out when `mean` is absent.

### Claims and touches

What claims cost in holds and parallelism, and how far a story's declared touches were from what it changed ([ADR-0046](../adrs/0046-a-ready-story-whose-claim-overlaps-an-open-story-s-is-held-yellow-and-with-its.md)). Since S-0214, the stories held per day, the time held per week by reason, and the weekly share of stories whose touches were exact, for the Parallelism, Hold Time, and Touches Drift charts ([ADR-0113](../adrs/0113-flai-stats-reports-held-stories-per-day-held-time-by-reason-per-week-and-the.md)).

| Value | Definition | Precision |
|-------|------------|-----------|
| `items[].held_seconds` | The seconds a story in `ready` was held by the hold rules (`overlap`, `no-touches`, `after`), replayed at every creation and transition of a story or task, up to now, from the states of the time and today's touches and `after`: flai records neither a hold nor older touches. Absent for an item that is not a story or was never in ready | Whole seconds |
| `claims.limit` | The board's `in-progress` limit today; absent when it has none | |
| `claims.days[]` | `date`; `in_progress`, the items in `in-progress` at the end of the day (23:59:59 UTC); and `held`, the stories in `ready` that the hold rules hold then, as the replay of `items[].held_seconds` finds them: under the states of the last creation or transition at or before that moment, today's up to now. Only stories are held, so `held` is 0 in a report of another type | `YYYY-MM-DD`; whole counts |
| `claims.weeks[]` | One point per ISO week: `week` and `start`, as `cost_of_delay.weeks[]` has them, then `held_seconds`, `stories`, `exact`, and `exact_share` | `start` is `YYYY-MM-DD`, a Monday |
| `claims.weeks[].held_seconds` | Per reason, `overlap`, `after`, and `no-touches`, the seconds of the week that stories in `ready` spent held under it, summed over the stories of the report's type, as the replay of `items[].held_seconds` finds them; every reason present, 0 when none. A hold counts under the one reason it is named by, `held (after)` or the like: `after` when a story it names in `after` is not done, whatever else holds it; otherwise the reason of the first story in progress, by ID, whose claim holds it, `no-touches` when that story's claim or its own is empty and `overlap` when the two overlap. So the reasons sum to the time held in the week. The window's first week is whole, and this week ends at now | Whole seconds |
| `claims.weeks[].stories` | The stories of `claims.drift[]` completed in the week, from the window's start to now, cancelled ones left out | Whole count |
| `claims.weeks[].exact` | Those of them whose touches were exact: `outside_count` and `unchanged_count` both 0 | Whole count |
| `claims.weeks[].exact_share` | `exact` over `stories`. Absent when `stories` is 0: a week without such a story has no share | From 0 to 1, not rounded |
| `claims.drift[]` | One entry per story of the report that a commit names, by ID: `id`, `committed` (the files its commits changed), `outside` (those under none of its touches), and `unchanged` (its touches no committed file is under), each a sorted list of paths, with `outside_count` and `unchanged_count` | Sorted lists of paths; whole counts |

A story's commits are those on the main branch and the `story/` branches whose subject names it in brackets, `[S-nnnn]`, merges left out; their files under flai's folders are left out, since flai writes them: the `wip` folder, and the `digest`, `analysis`, and `issues` folders of the `design` folder ([ADR-0284](../adrs/0284-the-touches-drift-leaves-out-the-folders-flai-writes-wip-and-the-design-folder.md)). Its touches are its own and those of its tasks not cancelled, a project's name or tag read as its path, as a claim reads them, leaving out each touch that is one of flai's folders or lies under one. So a digest entry an acceptance swept in, the issue a story was made from, or a `wip` touch counts on neither side, and a story whose committed files all lie under flai's folders has no entry in `claims.drift[]`. A file is under a touch that is the file or a folder that holds it. When git cannot be read, `claims.drift` is absent and `flai stats` says so on stderr, and so are `stories`, `exact`, and `exact_share` in every week; `held_seconds` is still there.

The replay has no trial-merge judge ([ADR-0230](../adrs/0230-a-ready-story-whose-claim-overlaps-a-story-in-progress-is-held-only-when-a.md)). It counts a story whose claim overlaps as held by `overlap`, as the claims alone give it, even when a clean trial let it start.

### Concurrency and the ready wait (S-0551)

How many stories ran at once over the window, and how long ready stories waited to start ([ADR-0231](../adrs/0231-flai-stats-reports-the-share-of-the-window-with-n-stories-in-progress-at-once.md)). Both keys, `concurrency` and `ready_wait`, are at the top of `flai stats --json`, beside `claims`. T-2410 implements them to these names.

| Value | Definition | Precision |
|-------|------------|-----------|
| `concurrency.window_seconds` | The seconds from `window_start` to `generated_at` | Whole seconds |
| `concurrency.limit` | The board's `in-progress` limit today, as `claims.limit`; absent when it has none | Whole count |
| `concurrency.seconds[]` | Entry n, from 0, is the seconds of the window in which exactly n items of the report's type were in `in-progress`, from their `state_intervals`, archived and cancelled items included. An interval counts its part inside the window, and an open one ends at now. A story in `review` is not in progress. The array runs from 0 through the larger of `limit` and the most items in progress at once in the window, every entry present, 0 when none | Whole seconds |
| `concurrency.share[]` | Entry n is `seconds[n]` over `window_seconds`, so the entries sum to 1 | From 0 to 1, not rounded |
| `concurrency.mean_busy` | The mean n over the seconds with n of 1 or more: the sum of n times `seconds[n]` over the sum of `seconds[n]`, n from 1. Absent when nothing was in progress in the window | Not rounded |
| `ready_wait.count` | The items whose queue time `summary.queue_time` counts: of the report's type, completed in the window, cancelled ones left out, with a queue time | Whole count |
| `ready_wait.p50_seconds` | The 50th percentile of their queue time ([Per item durations](#per-item-durations), [ADR-0190](../adrs/0190-an-item-s-queue-time-is-the-seconds-it-spent-in-ready-before-it-started-so-a.md)), equal to `summary.queue_time.p50_seconds`. Absent when `count` is 0 | Seconds, nearest rank |
| `ready_wait.p85_seconds` | The 85th percentile of the same, equal to `summary.queue_time.p85_seconds`. Absent when `count` is 0 | Seconds, nearest rank |

The ready wait is the queue time under the name the board uses. `flai stats` prints the summary's queue time line as `ready wait`, and under it one line of the shares as whole percents, then the mean to one decimal: `in progress  0 42% · 1 29% · 2 26% · 3 2% · 4 0% · 5 0% · mean 1.6 while busy`. The part from `mean` on is left out when `mean_busy` is absent.

### Strategic use per day

`strategic_days[]` lays the strategic agents' activity beside delivery, for the Strategic Cost and Strategic Use charts. One point per day, each with:

| Field | Definition | Precision |
|-------|------------|-----------|
| `date` | The day | `YYYY-MM-DD` |
| `agents` | Per role, by its name, with an entry that ended that day: `cost`, `seconds`, and `estimated` when any entry was | Four decimals; whole seconds |
| `cost`, `seconds` | The sums over the kinds | Four decimals; whole seconds |
| `completed` | The items of the report's type completed that day | |
| `cost_per_item` | The agents' usage cost of those on which agents spent, over their number; strategic usage is left out | Four decimals; absent when agents spent on none |
| `cycle_time_seconds` | The mean cycle time of those with one | Absent when none has one |

The Strategic Use chart's mean waiting is worked out by the dashboard, not sent by `flai stats` ([ADR-0219](../adrs/0219-metrics-md-charts-says-what-the-dashboard-draws-with-a-row-under-its-catalogue.md)): the mean over the items of `items[]` done that UTC day, cancelled ones left out, of `wait_threads_seconds` plus `wait_review_seconds` ([Waiting](#waiting)), an absent wait counting 0. A day with none has no mean.

## Turns (S-0293)

How a story's own agent spends its turns, so that what E-0017 moves from the agent into flai shows per story and over time ([ADR-0116](../adrs/0116-when-flai-measures-a-story-s-usage-from-its-logs-it-classifies-each-turn-of-the.md)). Each time flai serve measures a story's usage from the logs of the agents it started for it, it classifies every turn of the story's own agent and writes the counts per day as `usage.turns` ([work-hierarchy.md](work-hierarchy.md)). `flai stats` reads that, never the logs.

| Term | Definition |
|------|------------|
| A turn | On the neutral events a harness's reader turns its log into ([ADR-0130](../adrs/0130-every-harness-meets-flai-through-neutral-contracts-an-adapter-s-capabilities-a.md)), one `Call` of the story's own agent, a `Call` with no `ParentCall`, with the `ToolCall`s it makes, when it makes at least one. A harness may log one call over several lines, each an event with the call's message ID, so a turn is gathered by message ID: its `ToolCall`s are those of every event with its ID. A sub-agent's call is not a turn, nor is a call that makes no `ToolCall`. Claude Code's reader maps its stream-json onto these: a `Call` is an `assistant` event, its message ID `message.id`, and the story's own agent's when the event has no `parent_tool_use_id`; its `ToolCall`s are the message's `tool_use` blocks. Claude Code repeats a message once per content block, so a turn's calls are gathered across the repeats of its ID. The reader keeps tool names as Claude Code writes them, `Bash`, `Edit`, `Write`, `MultiEdit`, and the flai MCP tools as `mcp__flai__<tool>`, and the classes below match those names |
| A turn's day | The UTC date of the first event of its message ID |
| A turn's class | The first of the classes below that it matches. A turn counts once, whatever its calls: a turn that runs a test and moves a task is a test run |

| Class | A turn of the class |
|-------|---------------------|
| `test_runs` | Has a Bash call that runs a test, lint, or format tool by hand: `go test`, `go vet`, `gofmt`, `golangci-lint`, `vitest`, `svelte-check`, `eslint`, `prettier --check`, `markdownlint`, the `make` test and lint targets, or the scripts behind them. They are found in the command with heredoc bodies and quoted strings removed. `flai test`, `flai verify`, and the close-out are not test runs |
| `hand_edits` | Has a call that edits a story's narrative, a task, or a story by hand: an Edit, Write, or MultiEdit of its file, or a Bash call that names its path and writes, with `sed -i`, `perl -i`, `tee`, a redirection, or a Python script that writes |
| `empty_wakes` | Every call is a `wait_for_events` that was an [empty wake](#waiting) |
| `ceremony` | Every call is the MCP `inbox` or `item_move`, or a Bash call whose every command is one that a story-loop command replaces: `git add`, `commit`, `status`, `log`, `diff --stat`, `show --stat`, or `rebase --continue`, or `flai stream sync`, `stream log`, `stream open`, `move`, `touches`, or `check`. The story-loop commands themselves (`task done`, `story start`, `stream state`, `criteria tick`, `test`, `verify`) are work |
| `work` | Every other turn |

The rules match commands by their text. A script that runs `go test` inside, and a tool run under another name, are work.

| Value | Definition |
|-------|------------|
| `usage.turns` | On a story, its agent's turns per UTC day, in order of day: `day` and the count of each class, a count of 0 left out and a day with no turns left out. Each measurement replaces it. On an epic, its stories' summed day by day; a task carries none. Stories measured before S-0293's release carry none until they are measured again |
| `turns.classes` | The classes in the order they are written: `ceremony`, `test_runs`, `empty_wakes`, `hand_edits`, `work` |
| `turns.days[]` | Every UTC day from the one that holds the window's start to the one that holds now, oldest first, a day with no turns included: `day` (`YYYY-MM-DD`), `turns`, the day's turns in all, and the count of each class, every class present, each summed over the stories |
| `turns.stories[]` | Each story with a turn on a day of the window, in order of canonical ID: `id`, `title`, `status`, `turns`, and the count of each class, summed over those days |
| `turns.total` | `turns` and the count of each class, each the sum over `turns.days` |

`turns` counts every story, archived ones included, whatever its status and whatever the report's `--type`. An epic's summed turns and a task's are never counted, so each turn counts once. `turns` is always present: with no turns in the window, its totals are 0, `days` still lists every day, and `stories` is `[]`. `items[].usage` does not carry turns.

`flai stats` prints a section of its own after the waiting section and before claims, only when `turns.total.turns` is above 0:

```text
story agents' turns, over 2 stories in the window:
  total 20 · ceremony 4 (20%) · test runs 2 (10%) · empty wakes 1 (5%) · hand edits 1 (5%) · work 12 (60%)
  by day:
    2026-10-04  10 · ceremony 3 · test runs 2 · empty wakes 0 · hand edits 1 · work 4
    2026-10-06  10 · ceremony 1 · test runs 0 · empty wakes 1 · hand edits 0 · work 8
  by story:
    S-0270  10 · ceremony 3 · test runs 2 · empty wakes 0 · hand edits 1 · work 4  First
    S-0293  10 · ceremony 1 · test runs 0 · empty wakes 1 · hand edits 0 · work 8  Second
```

The heading counts `turns.stories`. The `total` line gives each class's count and its share of the total, rounded to a whole percent. `by day` lists only the days with turns. A class is named with a space for its underscore.

## Sub-agent runs (S-0958)

Which sub-agents a story's agents started, how often, and at what cost, so that the Explorer and Verifier pages list the stories that used them ([ADR-0370](../adrs/0370-a-story-s-usage-records-its-sub-agent-runs-per-subagent-type-with-their-calls.md), [flaiover-dashboard.md](flaiover-dashboard.md#the-story-agents-pages-s-0950)). Each time flai serve measures a story's usage from the logs of the agents it started for it, it writes the runs per type as `usage.subagents` ([work-hierarchy.md](work-hierarchy.md)). Only `claude-code` logs carry them.

| Term | Definition |
|------|------------|
| A run | One `Agent` tool call, or one `Task` tool call as older Claude Code names it, in the story's agents' logs |
| A run's type | The call's `subagent_type` input, or `general-purpose` when the call names none, Claude Code's default |
| A run's calls | The model calls in events whose `parent_tool_use_id` is the run's tool_use ID, each assistant message counted once by its message ID |

| Value | Definition |
|-------|------------|
| `usage.subagents` | On a story, one entry per type, ordered by `type`, omitted when empty. Each measurement replaces it. A task carries none. Stories measured before S-0958's release carry none until they are measured again |
| `type` | The runs' type |
| `runs` | The number of runs of the type |
| `calls` | The calls of those runs, summed |
| `cost` | Those calls' share of their session's cost, in US dollars, apportioned by weight, input plus cache tokens, as a session is apportioned to tasks ([ADR-0071](../adrs/0071-a-task-s-usage-is-the-calls-of-the-sub-agents-started-for-it-and-an-even-share.md)). It is an estimate |
| `last` | The UTC time, `YYYY-MM-DDTHH:MM:SSZ`, of the newest run's tool_use event |
| An epic's | Its stories' entries summed per type: `runs`, `calls`, and `cost` added, `last` the newest |

The host API's read `usage.subagents` takes `{type}` and answers `{type, stories: [{id, title, status, runs, calls, cost, last}]}`: every story whose usage names the type, archived ones included, newest first by `last`, ties by ID descending. It is a read under no host action. `flai stats` and the usage line of `flai show` do not report sub-agent runs.

## Coordination

Whether E-0018 runs more stories at once with less conflict work at the end (S-0337, [ADR-0138](../adrs/0138-flai-stats-reports-per-week-the-conversations-between-agents-and-how-they-ended.md)): per week, the conversations between stories and how they ended, the conflicts a trial merge found while both stories were open against those a rebase met at sync or at acceptance, and the stories started on a share with the hold each would have waited, beside the time held in `claims.weeks[]` ([Claims and touches](#claims-and-touches)). Each value comes from one of three sources.

| Source | What is read |
|--------|--------------|
| Conversations | The files under `wip/messages` ([agent-coordination.md](agent-coordination.md#messages-between-stories)), whatever their status. Each event is placed by the time in its entry's heading, `### <time> <author>`, or by a share's `at`: a conversation has no kind, can mix notices with talk, and its `updated` moves with every entry, so neither `created` nor `updated` says when it agreed or ended |
| Conflict log | `.flai-cache/conflicts.jsonl` in the main checkout, one JSON line per event, below. Append-only and never trimmed; a last line a write was cut off in is skipped when read and dropped by the next append. A write that fails is logged as a warning and the command goes on |
| Board | The transitions of every story, archived ones included, and the conversations' `shares[]` ([ADR-0134](../adrs/0134-flai-serve-asks-the-agent-of-a-story-in-progress-about-each-ready-story-it.md)) |

A line of the conflict log:

| Field | Definition |
|-------|------------|
| `at` | When the conflict was found or met, `YYYY-MM-DDTHH:MM:SSZ` |
| `story` | The story whose sync or acceptance found or met it |
| `other` | On a `trial` line only, the other story of the pair |
| `where` | `trial`: the trial merge at `flai stream sync` sent a conflict message to the pair's conversation, or changed the paths of the one there ([ADR-0121](../adrs/0121-flai-tells-two-stories-of-a-trial-merge-conflict-or-a-grown-overlap-with-a.md)). The conversation skips a message naming the same paths as its newest, so a pair counts once per distinct conflict, not once per sync. `sync`: the story branch's rebase stopped on conflicts in `storygit.Rebase`, at `flai stream sync` or `flai task done`. `accept`: the rebase in `flai accept` stopped on conflicts, before the acceptance was refused. `resolve`: the rebase of `flai serve`'s rebase and resolve job stopped on conflicts and the job sent the story back; the job's own `flai stream sync` wrote a `sync` line for the same stop, so `flai stats` does not count `resolve` lines ([ADR-0360](../adrs/0360-a-rebase-settles-a-work-item-file-one-side-changes-only-by-flai-s-move-notes-a.md)) |
| `main` | On an `accept` or `resolve` line only, the main branch's head commit when the line was written. A send-back reads it to tell whether it repeats the story's last over the same paths with only flai's commits on main since (ADR-0360). Lines written before it have none |
| `paths` | The conflicting paths, sorted. Generated files the sync settles itself ([ADR-0098](../adrs/0098-flai-stream-sync-and-flai-accept-regenerate-design-issues-summary-md-when-a.md)) are left out, and a stop settled by them alone writes no line |

Each value is counted in the ISO week that holds its event, from the window's start to now, as `claims.weeks[].stories` is. `flai stats --json` carries them under `coordination`.

| Value | Definition | Precision |
|-------|------------|-----------|
| `coordination.logged` | Whether the conflict log could be read. True when it is missing, which means no conflicts; false when it could not be read, which `flai stats` warns of on stderr | `true` or `false` |
| `coordination.weeks[]` | One point per ISO week: `week` and `start`, as `claims.weeks[]` has them, then `conversations`, `conflicts`, and `shares` | `start` is `YYYY-MM-DD`, a Monday |
| `coordination.weeks[].conversations.opened` | The conversations whose first entry is in the week | Whole count |
| `coordination.weeks[].conversations.agreed` | The conversations whose first agreement is in the week: the earlier of their first share in `shares[]`, at its `at`, and an entry closing them because the two branches merge cleanly at a sync, `Closed: <branch> and <branch> merge cleanly at the sync of S-nnnn`. Each conversation counts once | Whole count |
| `coordination.weeks[].conversations.escalated` | The conversations whose first escalation is in the week: the entry `flai message escalate` adds, starting `Asked the operator on`. Each conversation counts once | Whole count |
| `coordination.weeks[].conversations.closed_with_story` | The conversations whose entry closing them because a story was accepted, archived, or no longer open is in the week: `Closed: S-nnnn was accepted`, `Closed: S-nnnn was archived`, their plural forms when both stories leave at once (`Closed: S-nnnn and S-nnnn were accepted`), or `Closed: S-nnnn is <state>, no longer open, at the sync of S-nnnn`. A conversation that reads as closed with no such entry counts at the first done or cancelled transition of either of its stories, and not at all when neither has one. A closing entry for any other reason counts under neither this nor `agreed` | Whole count |
| `coordination.weeks[].conflicts` | The conflict log's lines in the week. Absent when `logged` is false | |
| `coordination.weeks[].conflicts.found` | The `trial` lines: conflicts found while both stories were open | Whole count |
| `coordination.weeks[].conflicts.found_paths` | The paths of those lines, each counted once per line | Whole count |
| `coordination.weeks[].conflicts.met_sync` | The `sync` lines: conflicts a rebase met at sync, after another story was accepted | Whole count |
| `coordination.weeks[].conflicts.met_sync_paths` | The paths of those lines, each counted once per line | Whole count |
| `coordination.weeks[].conflicts.met_accept` | The `accept` lines: conflicts a rebase met at acceptance | Whole count |
| `coordination.weeks[].conflicts.met_accept_paths` | The paths of those lines, each counted once per line | Whole count |
| `coordination.weeks[].shares.started` | The stories started on a share whose first move to `in-progress` is in the week. A story is started on a share when that move falls while a share names it as `held`: the share's `at` is at or before the move, and the share's `holder` has not yet left `in-progress` | Whole count |
| `coordination.weeks[].shares.held_seconds` | Summed over those stories, the hold each would have waited without the share: from its first move to `in-progress` to the holder's first move to `review`, `done`, or `cancelled` after it, or to now while the holder is still in progress. A story's hold counts whole in the week it started, not split over the weeks it spans, so it grows while its holder is in progress. The counterpart of `claims.weeks[].held_seconds`, the hold that ran | Whole seconds |

Not counted: a narrowed claim and agreement in free text. Nothing records either against the conversation, so `agreed` is a floor: a pair that agreed in a reply, or by narrowing a claim, shows as opened and later closed with its story. The conflict log starts with the release that writes it, so weeks before it show no conflicts found or met.

## Merge queue (S-0404)

How long stories wait in the merge queue, how large its batches are, and how often a red batch is bisected ([ADR-0177](../adrs/0177-flai-stats-reports-per-week-the-stories-the-merge-queue-landed-or-sent-back.md)): per week, the stories the queue landed and sent back with their queue wait, the batches it built with their size, its bisections, its verification runs per story landed (S-0552), and the batches it dropped ([ADR-0282](../adrs/0282-a-verified-merge-queue-batch-lands-over-main-s-commits-that-change-only-wip.md)) ([ADR-0173](../adrs/0173-a-merge-queue-in-flai-serve-with-no-model-runs-behind-the-merge-queue-host.md), [ADR-0176](../adrs/0176-the-merge-queue-lands-each-story-of-a-passing-batch-through-flai-accept-batch.md)). Every value comes from one source.

| Source | What is read |
|--------|--------------|
| Event log | `.flai-cache/merge-queue/events.jsonl` in the main checkout, beside the queue's `state.json`, one JSON line per event, below. Append-only and never trimmed. A write that fails is logged as a warning and the write to the queue goes on: the log measures, it does not gate. The callers do not write it: `mergequeue.Update`, the state's only writer, compares the state before and after each write and appends a line per event the write made, so flai serve, `flai queue add` and `remove`, the host API, and `flai accept`'s dequeue are all covered |

A line of the event log:

| Field | Definition |
|-------|------------|
| `at` | When, `YYYY-MM-DDTHH:MM:SSZ`. An `enqueued` line takes the enqueueing's time, a `landed` or `sent_back` line its outcome's time, a `verified` or `step_verified` line the result's finish time, a `dropped` line the drop's time; the rest the time of the write |
| `event` | `enqueued`: a story entered the queue. `batch_built`: a batch left the building and rebasing steps, so its stories are the ones it verifies; a batch whose every story was left out writes none. `verified`: the batch's verification finished. `bisected`: a failed batch's bisection began. `step_verified`: a bisection step's verification finished, once a step, a step stopped and verified again in place counting once (S-0552); a kind of its own, so that `verified` stays one a batch. `landed`: the queue landed a story, outcome `landed`. `sent_back`: the story a red batch was bisected to was sent back, outcome `failing`. `dequeued`: a story left the queue other than by landing or being sent back. Since S-0549 ([ADR-0237](../adrs/0237-the-merge-queue-s-event-log-gains-preflight-held-preflight-cleared-and-landing.md)), `preflight_held`: the landing's preflight began to hold the queue on what it found on the main checkout, or the findings of its hold changed ([ADR-0234](../adrs/0234-before-it-builds-a-batch-the-merge-queue-runs-the-landing-s-preflight-on-the.md)); `preflight_cleared`: a look found main clean and cleared the hold; `landing_resumed`: a batch whose landing waited on main went on from the commits it verified, with no new verification. No metric counts these three. Since S-0675 ([ADR-0282](../adrs/0282-a-verified-merge-queue-batch-lands-over-main-s-commits-that-change-only-wip.md)), `dropped`: a batch was dropped, whatever dropped it: main moving other than by its landing and by commits it may land over, a landing that failed, a bisection that could not run, or a story taken out of the queue; once a batch |
| `batch` | The batch's ID, on `batch_built`, `verified`, `bisected`, `step_verified`, `landing_resumed`, `dropped`, `landed`, and `sent_back` |
| `stories` | On `enqueued`, `dequeued`, `landed`, and `sent_back`, the one story; on `batch_built`, `verified`, `bisected`, and `dropped`, the batch's stories in the order rebased; on `step_verified`, the stories the step verified, the batch's first ones; on `landing_resumed`, the story the landing went on at; on `preflight_held` and `preflight_cleared`, none |
| `by` | On `enqueued`, who enqueued it; on `dropped`, who dropped the batch |
| `passed` | On `verified`, whether the batch passed; on `step_verified`, whether the step passed |
| `step` | On `step_verified` only, the step's number in the bisection, from 1 |
| `left_out` | On `batch_built`, the stories selected for the batch whose rebase onto it stopped, when there are any |
| `reason` | On `dequeued`, `removed` when no outcome came with it (`flai queue remove`, the host API), else the outcome recorded with it, such as `accepted_by_hand` or `left_out`; on `dropped`, the drop's reason, a sentence |
| `files` | On `preflight_held`, the files the hold's findings name, sorted |
| `rules` | On `preflight_held`, the rules the hold's findings name, sorted |
| `held_seconds` | On `preflight_cleared`, how long the preflight held the queue, in seconds |
| `waited_seconds` | On `landing_resumed`, how long the landing waited on main, in seconds |

A queue wait: for each `landed` or `sent_back` line, the seconds from that story's latest `enqueued` line before it to it. A line with no `enqueued` line before it has no wait: the log starts with the release that writes it.

Each value is counted in the ISO week that holds its event, from the window's start to now, as `coordination.weeks[]` is.

| Value | Definition | Precision |
|-------|------------|-----------|
| `queue` | Absent when there is no log. An unreadable log is warned of on stderr, and the section is absent too | |
| `queue.weeks[]` | One point per ISO week: `week` and `start`, as `claims.weeks[]` has them, then `landed`, `sent_back`, `wait_mean_seconds`, `wait_max_seconds`, `batches`, `batch_size_mean`, `batch_size_max`, `bisections`, `verifications`, `verifications_per_landed`, and `dropped` | `start` is `YYYY-MM-DD`, a Monday |
| `queue.weeks[].landed` | The `landed` lines | Whole count |
| `queue.weeks[].sent_back` | The `sent_back` lines | Whole count |
| `queue.weeks[].wait_mean_seconds` | The mean of the week's queue waits, those of its `landed` and `sent_back` lines; 0 with none | Not rounded |
| `queue.weeks[].wait_max_seconds` | The longest of them; 0 with none | Whole seconds |
| `queue.weeks[].batches` | The `batch_built` lines | Whole count |
| `queue.weeks[].batch_size_mean` | The mean number of `stories` on those lines; 0 with none | Not rounded |
| `queue.weeks[].batch_size_max` | The most `stories` on one of them; 0 with none | Whole count |
| `queue.weeks[].bisections` | The `bisected` lines | Whole count |
| `queue.weeks[].verifications` | The queue's verification runs: the `verified` lines, one a batch, and the `step_verified` lines, one a bisection step (S-0552). A story that lands from a failed batch's clean half has no run of its own | Whole count |
| `queue.weeks[].verifications_per_landed` | `verifications` over `landed`; 0 when nothing landed | Not rounded |
| `queue.weeks[].dropped` | The `dropped` lines, one a batch dropped ([ADR-0282](../adrs/0282-a-verified-merge-queue-batch-lands-over-main-s-commits-that-change-only-wip.md)). A dropped batch counts in `batches` too, since it was built | Whole count |
| `items[].queue_wait_seconds` | The sum of the item's queue waits that end in the window. Absent when it has none | Whole seconds |

Not counted: hold and resume of the queue. A dropped batch counts in `dropped`, and in `batches` as it was built; its stories stay enqueued, so their wait goes on, and the next batch counts again. Before the release that writes the log, weeks show nothing, which is no evidence either way; before the release that writes `step_verified` lines, a week's `verifications` count its batches' verifications only; before the release that writes `dropped` lines, a week's `dropped` is 0.

## Digest (S-0434)

Whether the digest cuts the questions that wait on the operator (I-0151, [ADR-0200](../adrs/0200-flai-stats-reports-per-week-the-threads-opened-to-the-operator-the-stories.md)): per week, the threads opened to the operator against the stories completed, and how many of those threads asked what a digest entry already answered ([ADR-0191](../adrs/0191-the-digest-is-one-markdown-file-per-entry-under-the-design-folder-s-digest.md), [ADR-0199](../adrs/0199-the-curator-runs-after-acceptances-coalesced-and-on-digest-schedule-marks.md)). The threads are counted from the threads alone, so the weeks before the digest are measured too. A repeat can be counted only in a week the curator has reached, so the section reports the curator's runs beside the repeats ([ADR-0204](../adrs/0204-flai-stats-reports-the-curator-s-runs-in-the-digest-section-and-leaves-asked.md), I-0207).

| Source | What is read |
|--------|--------------|
| Threads | Every thread under `wip/threads`, open or resolved: its first entry's author and time |
| Stories | The stories' transitions, as `waiting.weeks[]` reads them |
| Digest | Every entry under `design/digest`: its `status`, `date`, and `asked_again` |
| Curator | The curator's activity document, `wip/agents/curator.md`: each entry's end time and the `last_run` in its front matter |

| Value | Definition |
|-------|------------|
| A thread opened to the operator | A thread whose first entry's author is neither the operator, the manifest's `owner`, nor flai itself, `flai` or `flai serve`, the authors of flai's notices such as the upgrade thread. Every other author counts: the planner, the orchestrator, a story's agent, anyone. A thread with no entry is not counted |
| Its week | The ISO week that holds its first entry's time |
| A repeat | A thread opened to the operator that some entry lists in `asked_again` and whose `date` is a day before the UTC day of the thread's first entry. An entry of the same day never makes a repeat. An entry of any status counts. A thread several entries list is one repeat |
| A curator run | An entry in the curator's activity document, at the time it ended. A project with no such document has no run |
| A week a run has reached | A week whose Monday is at or before the newest curator run's end: the later of `last_run` and the newest entry's time. With no run, no week is reached |

Each value is counted in the ISO week that holds it, from the window's start to now, as `coordination.weeks[]` is.

| Value | Definition | Precision |
|-------|------------|-----------|
| `digest` | Present in every report. With no digest folder, every week a run has reached has `asked_again` 0 and every entry count is 0. A digest flai cannot read is warned of on stderr, and the section is absent | |
| `digest.weeks[]` | One point per ISO week: `week` and `start`, as `claims.weeks[]` has them, then `threads_to_operator`, `stories_completed`, `per_story`, `asked_again`, and `curator_runs` | `start` is `YYYY-MM-DD`, a Monday |
| `digest.weeks[].threads_to_operator` | The threads opened to the operator in the week | Whole count |
| `digest.weeks[].stories_completed` | The stories completed in the week, cancelled ones left out, as `waiting.weeks[].items` counts them in a report of stories. Stories whatever the report's type | Whole count |
| `digest.weeks[].per_story` | `threads_to_operator` over `stories_completed`. Absent when `stories_completed` is 0: such a week has no rate | Not rounded |
| `digest.weeks[].asked_again` | Those of the week's threads opened to the operator that are repeats. At most `threads_to_operator`. Absent in a week no curator run has reached: no repeat could have been counted there, so the gap is not 0 | Whole count |
| `digest.weeks[].curator_runs` | The curator runs that ended in the week | Whole count |
| `digest.entries` | `active`, `compacted`, and `absorbed`: the digest's entries now with each `status`, over the whole digest, not the window | Whole counts |
| `digest.curator` | `runs`, the curator's runs over its whole log, not the window, and `last_run`, when the newest ended, absent before the first | `last_run` is `YYYY-MM-DDTHH:MM:SSZ` |

`flai stats` prints the section under a `digest` heading, one line per week of the window, `2026-W43  2026-10-19  threads 7 · stories 4 · 1.75 per story · asked again 2 · curator runs 1`, `per story` given to two decimals and `–` in a week with no completed story, `asked again` `–` in a week no curator run has reached, then one line for the entries, `entries  active 120 · compacted 3 · absorbed 5`, and one for the curator, `curator  runs 3 · last 2026-10-26T05:00:00Z`, or `curator  runs 0 · never run`. It prints nothing when `digest` is absent.

A repeat is counted only once the curator has listed the thread in an entry's `asked_again`, so this week's repeats read low until its next run, and a week no run has reached reads none at all. The rate counts every question to the operator, not only those an entry could have answered.

## Overrule rate (S-1143)

How often the operator overrules the delegate, in each class of decision, so that they can judge which classes to leave on ([ADR-0433](../adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md) § 12, [ADR-0438](../adrs/0438-flai-stats-reports-for-each-class-of-decision-the-decisions-the-delegate-made.md)). It is worked out from the threads alone: every one under `wip/threads`, whatever its status and its item, and whatever the report's type.

| Term | What it is |
|------|------------|
| A decision | An entry flai reads as a decision of the delegate's. One in which the delegate leaves the thread is none, and neither is one by an author named `delegate` that flai did not write as a decision. Two decisions on one thread are two |
| A decision in the window | One whose own time is from the window's start to the report's now, both included |
| An overruled decision | One that the operator's `overrule` entry reverses, written at or before the report's now. Overruled more than once, it is one. A plain reply that disagrees does not overrule it |

A decision overruled after the window it was made in counts as overruled in each later report whose window still holds the decision. So the rate of the same days can rise later. An overrule whose decision is outside the window counts nowhere.

| Value | Definition | Precision |
|-------|------------|-----------|
| `overrules` | Present in every report. With no delegate, every count is 0 and there is no rate | |
| `overrules.classes[]` | One entry for each of the nine classes, in ADR-0433's order, with `class`, `decisions`, `overruled`, and `rate` | |
| `overrules.classes[].decisions` | The decisions in the window of the class. One of several classes counts in each of them | Whole count |
| `overrules.classes[].overruled` | Those of them that are overruled | Whole count |
| `overrules.classes[].rate` | `overruled` over `decisions`. Absent when `decisions` is 0: such a class has no rate | Not rounded |
| `overrules.total` | `decisions`, `overruled`, and `rate` over all decisions in the window, each counted once. So the classes can add up to more. A decision of no class flai knows counts here alone | As above |

`flai stats` prints the section under an `overrules` heading, one line per class and one for the total, `design  decisions 21 · overruled 3 · 14%`, the rate in whole percent and `–` for a class with no decisions. It prints nothing when the window holds no decision. A rate never stands without its count of decisions.

A decision nobody looked at counts as not overruled, so a low rate is no proof that the decisions were right.

## Close-outs (S-0546)

How the close-outs flai serve runs as jobs end, and how long they take ([ADR-0229](../adrs/0229-the-close-out-runs-as-a-flai-serve-job-the-story-s-agent-asks-for-with-the.md)): per week, the close-outs by verdict, those answered from the record apart, and the median and 85th percentile of the durations of those that ran. Every value comes from one source.

| Source | What is read |
|--------|--------------|
| Serve journal | `journal.jsonl` in the serve folder beside the configuration this flai reads, `~/.flai/serve/journal.jsonl` by default. Only a host that runs flai serve has one. Its entries with action `close-out`, method `verify.job`, and `root` the project's main checkout |

| Value | Definition |
|-------|------------|
| A close-out | An end entry: outcome `done` or `failed`. A start entry, outcome `started`, is not counted |
| Its verdict | The entry's `verdict`: `passed`, `stopped`, `failed`, or `interrupted`, a job serve was running when it stopped. `interrupted` counts as `failed`, as its outcome is |
| Answered from the record | An end entry whose `detail` begins `from the record`: the close-out ran nothing ([ADR-0229](../adrs/0229-the-close-out-runs-as-a-flai-serve-job-the-story-s-agent-asks-for-with-the.md) §5) |
| A close-out that ran | A close-out not answered from the record and not `interrupted`, with `duration_ms`. An interrupted job's time measures serve's stop, not the close-out |
| Its week | The ISO week that holds the end entry's `at` |

Each value is counted in the ISO week that holds it, from the window's start to now, as `coordination.weeks[]` is.

| Value | Definition | Precision |
|-------|------------|-----------|
| `closeouts` | Absent when the host has no serve journal, as a container has none. A journal that cannot be opened or read is warned of on stderr, and the section is absent too. A line of it is read with its NUL bytes removed; a line that is still not an entry is skipped, and the section is kept: one warning on stderr names how many lines were skipped and the first one's number ([ADR-0268](../adrs/0268-flai-stats-skips-and-warns-of-a-serve-journal-line-that-is-not-an-entry-once.md)) | |
| `closeouts.weeks[]` | One point per ISO week: `week` and `start`, as `claims.weeks[]` has them, then `passed`, `stopped`, `failed`, `recorded`, `p50_seconds`, and `p85_seconds` | `start` is `YYYY-MM-DD`, a Monday |
| `closeouts.weeks[].passed` | The close-outs with the verdict `passed`, not answered from the record | Whole count |
| `closeouts.weeks[].stopped` | Those with `stopped`, not answered from the record | Whole count |
| `closeouts.weeks[].failed` | Those with `failed` or `interrupted`, not answered from the record | Whole count |
| `closeouts.weeks[].recorded` | The close-outs answered from the record, whatever their verdict | Whole count |
| `closeouts.weeks[].p50_seconds` | The median of the `duration_ms` of the week's close-outs that ran, in seconds. Absent when none ran: such a week has no duration, a gap, not 0 | Nearest rank on the milliseconds, then over 1000, not rounded |
| `closeouts.weeks[].p85_seconds` | Their 85th percentile, likewise | Likewise |

`flai stats` prints the section under a `close-outs` heading, one line per week of the window, `2026-W44  2026-10-26  passed 12 · stopped 3 · failed 1 · recorded 4 · p50 6m12s · p85 9m40s`, the durations as Go durations to the second and `–` in a week none ran. It prints nothing when `closeouts` is absent.

Not counted: a close-out a session ran itself, with `scripts/close-out.sh` or `flai verify` in its own process, and an answer from the record that `flai verify` gave without serve. Neither reaches the journal. Before the release that journals the job, weeks show nothing, which is no evidence either way.

## Rework (E-0041)

How often a story waiting for its acceptance is brought up to date again or sent back, why, and what it costs ([ADR-0396](../adrs/0396-flai-stats-reports-per-week-under-rework-the-revalidations-of-each-story.md), from [ADR-0394](../adrs/0394-a-validating-lane-a-state-of-the-waiting-kind-after-review-with-a-wip-limit-of.md)'s choice 11): per week, the stories landed, the revalidations by who asked and how they ended, the send-backs by cause, the agent's rework time, and the machine's job time. Every state is read by its role in the workflow, never by its name, so the same definitions read today's board and one with a validating lane, and the weeks before a change to the board are its baseline.

| Source | What is read |
|--------|--------------|
| Serve journal | `journal.jsonl` in the serve folder, as [Close-outs](#close-outs-s-0546) reads it: entries with action `close-out`, methods `verify.job`, `resolve.job`, and `state.job`, and `root` the project's main checkout. The story is the first word of `detail`, the job's ID the word after `job`; `by`, `verdict`, and `duration_ms` as written |
| Transitions | The stories' `transitions`, and the move note a move with a reason appends to their Notes, `- <at>: moved to <state>: <reason>` |
| Conflict log | `.flai-cache/conflicts.jsonl`, as [Coordination](#coordination) reads it: its lines with `where` `accept` or `resolve` |
| Queue event log | `.flai-cache/merge-queue/events.jsonl`, as [Merge queue](#merge-queue-s-0404) reads it, when there is one: its `enqueued`, `batch_built`, `bisected`, `verified`, `step_verified`, and `sent_back` lines |

| Value | Definition |
|-------|------------|
| Waiting for the acceptance | A story is in a state the acceptance leaves from, a state a transition with the `accept` effect leaves, or in a state of kind `waiting` before it in the workflow's order. On the baseline that is `review`. A story's state at a time is that of its last transition at or before it |
| A validation | A journal end entry, outcome `done` or `failed`, of the three methods, or a queue `verified` or `step_verified` line, once for each story it holds. An answer from the record, `detail` beginning `from the record`, ran nothing and is none |
| Its start | The `at` of the job's `started` entry, matched by the job's ID; else its end less `duration_ms`; else its end. A queue run starts at its batch's `batch_built` line, a step at the batch's line before it, `bisected` or `step_verified` |
| A revalidation | A validation that starts while its story waits for the acceptance, save the state job flai serve starts as the story enters the state the acceptance leaves from, the first of that stretch whose `detail` says `on entering` that state: that one is the validation the story enters with. On the baseline a story's own close-out runs while it is in progress, so every validation in review is a revalidation |
| Who asked | The entry's `by`: `flai` is `flai`, `orchestrator` the orchestrator, the manifest's `owner` the operator, any other name `agent`. A queue run's is the `by` of the story's latest `enqueued` line before it |
| How it ended | The entry's `verdict`: `passed`, `stopped`, `failed`, or `interrupted`. A queue run `passed` or `failed` by its `passed` |
| A send-back | A transition out of a state where the story waits for the acceptance whose transition in the workflow has the `send-back` effect. Its reason is the move note of the same time |
| Its cause | The first that holds. `conflict`: the reason holds `stopped on conflicts`, `could not rebase`, or a `rebase of` that `stopped`, or the conflict log has an `accept` or `resolve` line of the story in the 60 seconds up to it. `queue`: the reason begins `merge queue batch`, or the queue log has a `sent_back` line of the story in those 60 seconds. `kluster`: it begins `flai serve's kluster` or `flai serve's checks of`. `review`: it names a pull request's `required check` or says `requested changes`. `suite`: it begins `rebase and resolve job` or `state job`. `hand`: anything else |
| Rework time | For a send-back, the time from it to the story's next transition into a state where it waits for the acceptance. A send-back that has not returned adds nothing |
| Job time | A revalidation's `duration_ms`. A queue run's is from its start to its line, counted once in its week and shared evenly among its stories in `items[]`. An interrupted job without `duration_ms` adds nothing |
| Landed | A story's move into a state of kind `accepted` |
| Its week | The ISO week that holds a revalidation's end, a send-back's transition, or a landing |

Each value is counted in the ISO week that holds it, from the window's start to now, as `coordination.weeks[]` is.

| Value | Definition | Precision |
|-------|------------|-----------|
| `rework` | Present in every report: the transitions are always read. A source that does not exist has no events. One that exists and cannot be read is warned of on stderr, and the values it feeds are absent, never 0, as below | |
| `rework.weeks[]` | One point per ISO week: `week` and `start`, as `claims.weeks[]` has them, then `landed`, `revalidations`, `revalidations_per_landed`, `sent_back`, `rework_seconds`, `job_seconds`, and `repeated` | `start` is `YYYY-MM-DD`, a Monday |
| `rework.weeks[].landed` | The stories landed | Whole count |
| `rework.weeks[].revalidations` | `total`, the revalidations; `by`, them by who asked, `flai`, `orchestrator`, `operator`, and `agent`; `outcome`, them by how they ended, `passed`, `stopped`, `failed`, and `interrupted`. Absent when the journal or the queue log cannot be read, or the host has no journal | Whole counts |
| `rework.weeks[].revalidations_per_landed` | `revalidations.total` over `landed`. Absent when nothing landed, and when `revalidations` is | Not rounded |
| `rework.weeks[].sent_back` | `total`, the send-backs, and one key per cause: `conflict`, `suite`, `kluster`, `queue`, `review`, and `hand`. Absent when the conflict log or the queue log cannot be read | Whole counts |
| `rework.weeks[].rework_seconds` | The sum of the rework time of the week's send-backs | Whole seconds |
| `rework.weeks[].job_seconds` | The sum of the job time of the week's revalidations. Absent when `revalidations` is | Whole seconds |
| `rework.weeks[].repeated` | The stories landed in the week with three or more revalidations over all their history, each `{id, revalidations}`, most first, then by ID; empty with none. Absent when `revalidations` is | Whole counts |
| `items[].rework` | A story's `revalidations`, a count, `sent_back` with the week's keys, `rework_seconds`, and `job_seconds`, over the events of the window, each absent where the week's is. Absent from a story with neither a revalidation nor a send-back in the window | As the week's |

`flai stats` prints the section under a `rework` heading, one line per week of the window, `2026-W50  2026-12-07  landed 41 · revalidations 63 (flai 30, orchestrator 20, operator 9, agent 4) · 1.54 per landed · sent back 5 (conflict 2, suite 2, hand 1) · rework 2h32m · jobs 11h37m`, the causes and requesters with none left out, `–` for a value that is absent, the times as Go durations to the minute; then a line `repeated  S-0940 6 · S-0905 4` for each week that has any. It prints nothing when `rework` is absent.

Not counted: a close-out a session ran itself, which never reaches the journal; a close-out a story's agent runs while its story is in progress, its own work, not rework the waiting causes; and an answer from the record. So `revalidations` is below the journal's count of jobs. A cause is read from flai's words for its send-backs, so a send-back worded otherwise counts as `hand` until ADR-0396's table names it.

## Charts

Every chart spans the window chosen ([ADR-0054](../adrs/0054-every-chart-spans-the-window-chosen-its-time-axis-runs-from-the-window-s-start.md), S-0166), save CoD by Order, which projects from now ([What the pull order costs](#what-the-pull-order-costs-s-0213)). A time axis runs from the window's start to the report's now, whatever the data: a series by the day from the day that holds the start, a series in buckets from the bucket that holds the start to the one that holds now, with half a bucket either side. A chart per item plots only the items completed in the window, and time in state groups them by the day they were completed; `items` in `flai stats --json` holds every item of the type, and the dashboard picks them.

This table says what the dashboard draws, with a row for every chart, its first cell the chart's title in `flaiover/src/lib/viz/catalog.ts` ([ADR-0219](../adrs/0219-metrics-md-charts-says-what-the-dashboard-draws-with-a-row-under-its-catalogue.md)). A chart titled by its bucket is named by its day title. `flaiover/src/lib/viz/explain.test.ts` fails when a chart has no row, so a story that adds a chart adds its row.

| Chart | Data | Notes |
|-------|------|-------|
| Kanban board | Current status of active items grouped by column, with age in column and blocked flag | Age in column is now minus last transition |
| Cycle Time | One point per item of the report's type completed in the window, x completed date, y cycle time, coloured by its nature, with 50th and 85th percentile lines | Per epic or whole repo. No nature filter ([ADR-0219](../adrs/0219-metrics-md-charts-says-what-the-dashboard-draws-with-a-row-under-its-catalogue.md)) |
| A workflow's own timer | One chart per timer the workflow defines beyond the baseline's four, `timers[]`, titled by its `title`: one point per item of the report's type completed in the window with a value in `items[].timers`, x completed date, y the value, coloured by its nature, with lines at the p50 and p85 of `summary.timers` ([Workflow timers](#workflow-timers-s-0752)) | Drawn as Cycle Time is, by the same builder, which draws Cycle Time from the `cycle` timer's fields. Per epic or whole repo. Says so when the report defines no timer of that name, or when the timer does not time the type chosen. A chart per workflow, so it is not a kind in `catalog.ts`'s `KINDS` |
| Burn-up | Per epic or whole repo, cumulative items created versus done, per day of the window | Scope line and done line, cancelled items left out. No forecast line ([ADR-0219](../adrs/0219-metrics-md-charts-says-what-the-dashboard-draws-with-a-row-under-its-catalogue.md)) |
| Cumulative Flow | Stacked count of items per state per day of the window, one band per state of the workflow, in its order, and every state but those of kind `cancelled` | Widening bands show where work piles up. Each state is coloured by its kind, as the board colours it |
| Time in State | Stacked bar per day of the window with stories completed: the mean hours per state of those stories ([ADR-0056](../adrs/0056-time-in-state-is-one-stacked-bar-per-day-of-the-window-the-mean-hours-per-state.md)), and the aggregate share; the states as on Cumulative Flow | The process optimisation chart. The table lists each story |
| Throughput | Bar per week of the window | With nature breakdown |
| Agent Waiting | Stacked bar per week of the window, `waiting.weeks[]` in hours: `threads` and `review`, with review split into `checks` and `reviewers` under pull-request acceptance; the mean wait per item done that week as a dashed line | Of the report's type; no epic chosen. The table under it lists `waiting.longest[]` ([Waiting](#waiting), [ADR-0114](../adrs/0114-flai-stats-lists-the-longest-waits-of-the-window-each-with-its-story-its-thread.md)) |
| Tokens / Min | Per model, one point per bucket with agent time: the model's tokens per agent minute over the items done in the bucket | Of the report's type. With two models or more, a dashed line for all of them ([ADR-0219](../adrs/0219-metrics-md-charts-says-what-the-dashboard-draws-with-a-row-under-its-catalogue.md)). Replaces the point per item in tokens per agent hour (S-0163) |
| Tokens / Day | Bar per bucket, the tokens of the items done in it, stacked by model, with the running mean per bucket as a line | Of the report's type. Titled by the bucket: Tokens / Hour, Tokens / Day, Tokens / Week |
| Tokens per item | One point per bucket with items: tokens per item, one series per type | Every type at once ([ADR-0057](../adrs/0057-the-dashboard-charts-agent-time-and-cost-per-item-per-model-over-time-instead.md)) |
| Tokens / $ | Per model, one point per bucket with cost: tokens over cost | Of the report's type. With two models or more, a dashed line for all of them ([ADR-0219](../adrs/0219-metrics-md-charts-says-what-the-dashboard-draws-with-a-row-under-its-catalogue.md)) |
| $ / Day | Bar per bucket, the cost of the items done in it, stacked by model, with the running mean per bucket as a line. What strategic agents spent on those items, `buckets[].strategic.cost`, is stacked on top as a series of its own, `strategic`, when any bucket has it ([ADR-0083](../adrs/0083-a-planner-activity-s-usage-is-charged-to-the-item-it-planned-and-the-items.md)) | Of the report's type. Titled by the bucket: $ / Hour, $ / Day, $ / Week. Estimated costs marked; strategic cost is estimated. The running mean is the agents' |
| $ / Work Type | One point per bucket with items: cost per item, one series per type | Every type at once ([ADR-0057](../adrs/0057-the-dashboard-charts-agent-time-and-cost-per-item-per-model-over-time-instead.md)) |
| $ / Item | Bar per item completed in the window with usage, stacked by model. What strategic agents spent on it, its `usage.strategic` costs summed, is stacked on top as a series of its own, `strategic`, when any item has it; an item with only strategic usage has that alone ([ADR-0083](../adrs/0083-a-planner-activity-s-usage-is-charged-to-the-item-it-planned-and-the-items.md)) | Estimated costs marked; strategic cost is estimated. An item's total is the agents' |
| Avg. Time / Model | Per model, one point per bucket in which it worked on items that took agent time: their minutes per item | Of the report's type. With two models or more, a dashed line for all of them ([ADR-0057](../adrs/0057-the-dashboard-charts-agent-time-and-cost-per-item-per-model-over-time-instead.md)) |
| Avg. Cost / Model | Per model, one point per bucket in which it worked on items: its cost per item | Of the report's type. With two models or more, a dashed line for all of them ([ADR-0057](../adrs/0057-the-dashboard-charts-agent-time-and-cost-per-item-per-model-over-time-instead.md)) |
| Forecast Accuracy | One point per story done in the window with `forecast_error_seconds`, x completed, y that error; `estimate_error_seconds` as a second series. Lines at plus and minus the p50 and p85 of `forecasts.forecast` | Filter by nature and model. Under one filter the lines are its `by_nature` or `by_model` entry; under both, the nearest-rank percentiles of the points shown ([Forecasts and estimates](#forecasts-and-estimates)) |
| Delivery Accuracy | One point per story done in the window with `delivery_error_seconds`, in days, x completed. Lines at plus and minus the p50 and p85 of `forecasts.delivery`. On a second axis, the share of those stories with an error of 0 or less, per ISO week of the window | Filter by nature and model. A week with no such story has no share, a gap, not 0 |
| Forecast Error / Model | Per model, the item's `model`, one point per bucket: the p50 of the absolute `forecast_error_seconds` of its stories done in the bucket | Filter by nature. A bucket with no such story is a gap ([ADR-0111](../adrs/0111-flai-stats-gives-each-item-the-model-its-forecasts-are-grouped-under.md)) |
| Parallelism | Per day of the window, `claims.days[].in_progress`, with `held` as a second series, and a line at `claims.limit` | No limit line when `claims.limit` is absent ([Claims and touches](#claims-and-touches)) |
| Concurrency | Bar per n, from 0, `concurrency.share[]` as a percent of the window, with `concurrency.mean_busy` stated beside it and the ready wait, `ready_wait.p50_seconds` and `p85_seconds` in hours | In the flow group. Bars above `concurrency.limit` are those past the limit. No ready wait stated when `ready_wait.count` is 0 ([Concurrency and the ready wait](#concurrency-and-the-ready-wait-s-0551), [ADR-0231](../adrs/0231-flai-stats-reports-the-share-of-the-window-with-n-stories-in-progress-at-once.md)) |
| Hold Time | Stacked bar per week of the window, `claims.weeks[].held_seconds` in hours, one series per reason: `overlap`, `after`, and `no-touches`, the empty claim | A hold with more than one reason counts under the one it is named by, so a bar's height is the time held ([ADR-0113](../adrs/0113-flai-stats-reports-held-stories-per-day-held-time-by-reason-per-week-and-the.md)) |
| Coordination | Per week of the window, bars of the conflicts found early, `coordination.weeks[].conflicts.found`, against those met late, `met_sync` plus `met_accept`; and the conversations `opened`, `agreed`, `escalated`, and `closed_with_story`, one series each, as lines or bars | Beside it, the stories started on a share in the window and the hold time they saved, the sums of `shares.started` and `shares.held_seconds` over the weeks. Without the conflict log, `logged` false, the chart says it could not be read ([Coordination](#coordination), [ADR-0138](../adrs/0138-flai-stats-reports-per-week-the-conversations-between-agents-and-how-they-ended.md)) |
| Merge Queue | Per week of the window, `queue.weeks[].wait_mean_seconds` and `wait_max_seconds` in hours, `batch_size_mean`, and `bisections`, one series each | Beside the agent-waiting chart. Without `queue`, the chart says the flai on the host sends none ([Merge queue](#merge-queue-s-0404), [ADR-0177](../adrs/0177-flai-stats-reports-per-week-the-stories-the-merge-queue-landed-or-sent-back.md)) |
| Rework | Per week of the window, bars of `rework.weeks[].sent_back` stacked by cause, `conflict`, `suite`, `kluster`, `queue`, `review`, and `hand`; `revalidations_per_landed` as a line; and on a second axis `job_seconds` and `rework_seconds` in hours as two lines | Beside the merge queue chart. A week without `revalidations_per_landed` is a gap, not 0. Under it, a table of the window's stories with the most revalidations, from `items[].rework`, each linked to its item. Without `rework`, the chart says the flai on the host sends none ([Rework](#rework-e-0041), [ADR-0396](../adrs/0396-flai-stats-reports-per-week-under-rework-the-revalidations-of-each-story.md)) |
| Digest | Stacked bar per week of the window, the threads opened to the operator per completed story: the repeats, `digest.weeks[].asked_again` over `stories_completed`, stacked on the rest, `threads_to_operator` less `asked_again` over `stories_completed`, so a bar's height is `per_story` | Beside the agent-waiting chart. A week without `per_story` is a gap, not 0. Beside it, the entries by status, `digest.entries`. Without `digest`, the chart says the flai on the host sends none ([Digest](#digest-s-0434), [ADR-0200](../adrs/0200-flai-stats-reports-per-week-the-threads-opened-to-the-operator-the-stories.md)) |
| Strategic Cost | Stacked bar per day of the window, `strategic_days[].agents[].cost`, one series per role it carries, the planner, the orchestrator, the analyzer, and the curator first and each other role by name in the next palette slot; `cost_per_item` as a line; and as a dashed line the sum of `cost` over the window over the sum of `completed`, labelled with its share of `usage.cost` over `usage.items` | Of the report's type; no epic chosen. A star marks a day's cost estimated in part. No dashed line with nothing completed or nothing spent by the agents ([Strategic use per day](#strategic-use-per-day)) |
| Strategic Use | Stacked bar per day of the window, `strategic_days[].agents[].seconds` in hours, one series per role it carries, in the Strategic Cost chart's order and colours; the mean cycle time, `cycle_time_seconds`, and the mean waiting of the items completed that day as lines, in hours | Of the report's type; no epic chosen. The mean waiting is the dashboard's, as [Strategic use per day](#strategic-use-per-day) defines it. A day with nothing completed has no point on the lines |
| Overrule Rate | One bar per class of decision, `overrules.classes[]` in its order, side by side: the `rate` in percent, with `overruled` of `decisions` under its name. A dashed line at `overrules.total.rate`, labelled with the total's counts | Of every thread, whatever the type; no epic chosen. A class with no decisions has no bar and says so. The page says that a decision nobody looked at counts as not overruled. With no decision in the window it says so in place of the chart. Without `overrules`, the chart says the flai on the host sends none ([Overrule rate](#overrule-rate-s-1143), [ADR-0438](../adrs/0438-flai-stats-reports-for-each-class-of-decision-the-decisions-the-delegate-made.md)) |
| Touches Drift | Stacked bar per story of `claims.drift[]` completed in the window, x its `completed` in `items[]`: `outside_count` and `unchanged_count`. On a second axis, `claims.weeks[].exact_share` per week | Cancelled stories left out. A week with no such story has no share, a gap, not 0. Without `claims.drift`, the chart says git could not be read |
| CoD Outstanding | Stacked area per day of the window, `cost_of_delay.days[].outstanding`, one series per open state of the workflow, of kind neither `accepted` nor `cancelled`, in its order | Of the report's type. Beside it, the items without a value now, today's `days[].without_value` per column ([ADR-0112](../adrs/0112-flai-stats-counts-the-open-items-without-a-cost-of-delay-value-per-column-and.md)) |
| CoD Incurred | Bar per week of the window, `cost_of_delay.weeks[].incurred`, with the running mean per week as a line: the sum from the window's first week to this one over the number of those weeks | Of the report's type. Beside it, the items without a value now, as on CoD Outstanding |
| CoD by Order | One line per order, `current`, `cod`, and `wsjf`, of `cost_of_delay.order.series[].points`: cumulative projected cost against the projected pull | Its time axis runs from `order.at` to `order.horizon`, not over the window: it is a projection. States `saving` and `cheaper`, and names the ready stories left out, `order.left_out` ([ADR-0112](../adrs/0112-flai-stats-counts-the-open-items-without-a-cost-of-delay-value-per-column-and.md)) |

## Precision rules

So that `flai stats` and the dashboard agree to the second:

- Percentiles use nearest rank on the sorted values: the p-th percentile is the value at position `ceil(p/100 × n)`.
- The backlog interval starts at `created`. An open item's current interval ends at now. Closed items accrue nothing after `completed`.
- Queue time exists only when both `committed` and `started` exist and `started` is not before `committed`. It counts only the time in `ready`: a story sent back to `backlog`, or cancelled, and made ready again does not count the time in between ([ADR-0190](../adrs/0190-an-item-s-queue-time-is-the-seconds-it-spent-in-ready-before-it-started-so-a.md)).
- Cycle time exists only when the item was started. An item cancelled from backlog has a lead time but no cycle time and is excluded from cycle aggregates.
- Burn-up counts an item in scope from its `created` day and excludes cancelled items. Cumulative flow uses the item's state at the end of each day (23:59:59 UTC). Both run from the day that holds the window's start, or the first item's `created` day if that is later, to today (S-0166).
- Throughput per week is completed items in the window divided by window days over seven. Weekly buckets are ISO weeks starting Monday, from the one that holds the window's start to the one that holds now.
- Flow efficiency averages `(cycle - blocked) / cycle` over completed items with a positive cycle time.
- Time-in-state share divides total seconds per state by total lead time, over completed items in the window.
- The planning, waiting, and claims values (S-0205) are seconds between timestamps, whole since timestamps are, and their means are not rounded. Empty wakes, held stories, and stories with exact touches are whole counts, and the mean of the empty wakes and the share of exact touches are not rounded either. The `started` and `ended` of a wait in `waiting.longest[]` are timestamps as the thread or the transition records them, `YYYY-MM-DDTHH:MM:SSZ`, and its `seconds` are whole. A day is a UTC day, from 00:00:00 up to, not including, the next; a day's or a week's share of an interval is the part of it inside the day or week, and today's ends at now. Cost of delay amounts are rounded to two decimals once summed, and strategic costs to four.
- Strategic usage costs, per item, in totals, per kind, and in spend, are rounded to four decimals once summed, as activity costs are written; their tokens and seconds are whole. The cost per agent hour is rounded to four decimals, and an expected cost is the duration in hours times that rounded rate, rounded to four decimals, so that it can be recomputed from the JSON. Durations are Go durations, as `forecast_seconds` and `estimate_seconds` read them.
- Concurrency's seconds are whole, and its shares and `mean_busy` are not rounded. An interval runs from its transition up to, not including, the next, so an item that leaves `in-progress` at the second another enters is not counted with it.
- Turns are whole counts, each on the UTC day of its first event. The text report's shares of the total are rounded to a whole percent; `--json` has no shares.
- A bucket holds the moments from its start up to, not including, the next one's. A week's bucket starts on the Monday of the ISO week, at 00:00:00 UTC. The running mean divides by the number of buckets from the first of the series, empty ones counted.

## Data access

The dashboard reads no project file. Its server asks flai on the host for the items and for the stats, and keeps each answer until flai says a file changed ([ADR-0016](../adrs/0016-dashboard-delegates-to-flai.md), [ADR-0029](../adrs/0029-the-dashboard-reaches-a-project-only-through-flai-on-the-host.md)). `flai stats` prints the same aggregates as a table or JSON so scripts and CI can use them. The host's `stats.get` answers the report `flai stats --json` prints, `timers` included, and both read the workflow the repository runs: its `design/workflows/board.md`, else the baseline ([Workflow timers](#workflow-timers-s-0752)). Both share the definitions above. The Go implementation is the reference, and the dashboard computes none of them. `flaiover`'s fixture test, `stats.test.ts`, asks the built flai for the stats of `flai/internal/metrics/testdata/good` and checks the charts it draws from them.
