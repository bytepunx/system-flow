---
id: ADR-0343
title: "metrics.md defines WIP as the one count flai stats reports and names the stats report's top-level keys"
status: accepted
date: 2026-12-08
supersedes: []
superseded_by: []
topics: [cli, dashboard]
---

# ADR-0343 metrics.md defines WIP as the one count flai stats reports and names the stats report's top-level keys

## Context

`design/system/metrics.md` is the contract between `flai stats` and the dashboard. I-0390 found two places where it contradicts the code. § Aggregates defines WIP as a count "at each point in time, reconstructed from transitions", a series. `flai stats` reports one count, `summary.wip` in `flai/internal/metrics/metrics.go`: the items of the report's type in a state of kind `active` or `waiting` now. And the page names no JSON key for `summary`, `groups`, `throughput`, `burnup`, `cfd`, `aging`, or `window_days`, so a reader cannot tell where an aggregate is in `flai stats --json`.

The dashboard prints the count beside each chart's summary and draws no WIP series. The Cumulative Flow chart, from `cfd`, shows the items per state per day, the `in-progress` and `review` bands among them.

## Decision

WIP in `metrics.md` is the one count `flai stats` reports: the items of the report's type whose state is of kind `active` or `waiting` when the report is made, `in-progress` and `review` on the baseline, in `summary.wip` and in each group's `groups[].wip`. It is not windowed. WIP per day is the Cumulative Flow chart's, from `cfd`; no other field carries it.

`metrics.md` names every top-level key of the report `flai stats --json` prints, in backticks, beside the aggregate or the section that defines it. A key added to the report is named on the page in the same change.

## Consequences

The page and the code agree on WIP, and a reader finds each aggregate's key on the page. A test can hold the page to the report's keys. A WIP series, if one is wanted, is a new field and a change to this contract.

## Alternatives considered

- Make `flai stats` report WIP per day: `cfd` already carries the counts per state per day, so a second series would repeat it.
- List the keys in one table under § Data access: the key is easier to find beside the definition it carries, as the page already does for `summary.timers`.
