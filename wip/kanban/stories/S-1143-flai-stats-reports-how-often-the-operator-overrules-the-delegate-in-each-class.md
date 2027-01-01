---
id: S-1143
type: story
nature: feature
title: flai stats reports how often the operator overrules the delegate in each class, and the dashboard shows it
status: backlog
parent: E-0046
owner: alex
created: 2027-01-01T01:45:01Z
updated: 2027-01-01T01:45:57Z
transitions: []
tags: [cli, dashboard]
topics: [metrics, orchestration]
touches: [design/system/metrics.md, design/adrs/README.md, flai/internal/metrics/overrules.go, flai/internal/metrics/metrics.go, flai/cmd/stats.go, flaiover/src/lib/strategic.ts, design/system/strategic-agents.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [S-1140]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 5
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 1
          output: 9
          cache_read: 66679
          cache_write: 13201
          cost: 0.1022
draft: true
---
# S-1143 flai stats reports how often the operator overrules the delegate in each class, and the dashboard shows it

## Goal

Show the operator where the delegate decides as they would and where it does not, so that they can judge which classes to leave on.

Before the delegate, they departed from a recommendation in about 12% of decisions.

## Acceptance criteria

- [ ] An ADR defines the overrule rate as the ADR's section 12 does, and `design/system/metrics.md` holds the definition
- [ ] `flai stats` reports for each class the decisions, those overruled, and the rate, by the date of the decision, within the window of the report
- [ ] A class with no decisions has no rate, and the count of decisions always stands beside a rate
- [ ] The metrics page shows the classes side by side, and says that a decision nobody looked at counts as not overruled
- [ ] Tests cover a decision overruled in a later window, one overruled twice, and a project with no delegate

## Tasks

## Notes

ADR-0433, section 12, settles how this works. Write what was built into the delegate's own subsection of `design/system/strategic-agents.md`, in place of the decision that stands there.

### Planning

- It reads ADR-0433, which is on main before the stories below are.
- It waits for S-1140 because it builds on what that story writes: the ledger and the overrule.
- The touches are a first guess from the ADR and the code as it is. Revise them when planning.
