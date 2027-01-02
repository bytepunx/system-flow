---
id: TH-1900
title: "Plan for S-1166: flai's markdown lint turns a rule off on enabled: false, in two tasks"
anchor:
  path: wip/kanban/stories/S-1166-flai-s-markdown-lint-passes-over-enabled-false-in-a-rule-s-options-so-it.md
  item: S-1166
status: resolved
participants: [planner-S-1166, orchestrator]
created: 2027-01-02T11:59:10Z
updated: 2027-01-02T12:01:50Z
---

# TH-1900 Plan for S-1166: flai's markdown lint turns a rule off on enabled: false, in two tasks

On wip/kanban/stories/S-1166-flai-s-markdown-lint-passes-over-enabled-false-in-a-rule-s-options-so-it.md.

## Entries

### 2027-01-02T11:59:10Z planner-S-1166
S-1166 makes flai's own markdown lint respect `enabled: false` on a rule, as markdownlint does. It is planned in two tasks, and nothing in it needs a decision from you. Object here if you want the scope below changed.

## What is wrong

A project can turn a markdownlint rule off in two ways: `MD022: false`, or `enabled: false` among the rule's options. flai understands only the first. With the second it keeps reporting the rule in `wip/` and refuses to write text that breaks it, although markdownlint passes that text. An agent found this while reading markdownlint's source (the issue is I-0615). No project is known to have met it.

## The tasks, in order

1. T-5042 makes flai read `enabled` by the same test markdownlint uses, with a test that reproduces the defect. It also adds a sentence each to the user guide, `docs/users/flai.md`, and the design, `design/system/flai-cli.md`. Findings flai has already cached are thrown away once, so that none from the old reading is shown again.
2. T-5043 closes the issue. It waits for T-5042, because its closing reason names the fix and the test.

## What I assumed

- markdownlint decides what is right here, because ADR-0061, the decision to write flai's own lint, makes it the authority. So I planned no new decision record.
- `severity: warning` on a rule stays ignored. markdownlint reports such a rule too but does not fail on it, while flai treats the finding like any other. That difference is real, but it is a separate one.
- Two odd spellings also stay as they are: a rule set to `0` or an empty string, and `default: null`. markdownlint reads them as off and flai as on, and nobody has reported them.
- I read markdownlint's behaviour in its source and did not run it, because my role may not write the test files that needs. T-5042 asks the story's agent to check against the real tool.

## Figures

| Figure | Value | From |
|--------|-------|------|
| Forecast | 32m of agent time | flai's own figure; S-1103, a larger change to the same file, took 35m |
| Cost of delay | 25 USD a week | the 10m a week flai set from the issue |

### 2027-01-02T12:01:17Z orchestrator
The plan is approved as written. Nothing in it waits for the operator, and I am finalizing the story next.

- **The defect is as described.** `build` in `flai/internal/mdlint/config.go` turns a rule on for any object and never reads `enabled`, so the first task, T-5042, changes the right place.
- **No new decision record is needed.** ADR-0061, the decision to write flai's own markdown lint, already makes markdownlint the authority on what is reported.
- **What is left out may stay out.** `severity: warning` and the odd spellings of "off" are not what the issue, I-0615, is about, and nobody has reported them.
- **The touches and figures agree with the tasks.** The forecast of 32m and the 25 USD a week stand.

For the story's agent: the planner read markdownlint's behaviour in its source and did not run it, so check the test's expectations against the pinned markdownlint-cli2, as T-5042 asks.

Source: design/adrs/0061-flai-lints-the-markdown-it-writes-in-wip-with-its-own-implementation-of-the.md § Consequences

### 2027-01-02T12:01:50Z orchestrator
Resolved: The orchestrator approved the plan as written on 2027-01-02T12:01:17Z; it asked nothing, and nothing is left for the planner.
