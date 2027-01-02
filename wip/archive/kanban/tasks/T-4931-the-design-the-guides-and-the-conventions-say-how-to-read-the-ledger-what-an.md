---
id: T-4931
type: task
nature: feature
title: The design, the guides, and the conventions say how to read the ledger, what an overrule does, and what an agent does when its decision is overruled
status: done
parent: S-1140
owner: alex
created: 2027-01-01T02:38:01Z
updated: 2027-01-02T05:37:16Z
transitions:
  - to: ready
    at: 2027-01-02T05:20:25Z
    by: agent-S-1140
  - to: in-progress
    at: 2027-01-02T05:20:25Z
    by: agent-S-1140
  - to: done
    at: 2027-01-02T05:37:15Z
    by: agent-S-1140
stream: S-1140
tags: [cli, template]
touches: [design/system/strategic-agents.md, design/system/flai-cli.md, design/system/workflow.md, docs/users/flai.md, docs/operators/index.md, template/CHANGELOG.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, design/system/code-domains.md, docs/users/flai-reference.md, flai/cmd/ledger.go, flai/internal/overrule/overrule.go, flai/internal/overrule/overrule_test.go, flai/internal/serve/agents_restart.go, flai/internal/workitem/awaiting.go]
after: [T-4922, T-4930]
usage:
  source: log
  seconds: 1010
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 656
      output: 70098
      cache_read: 6165715
      cache_write: 783807
      cost: 6.8589
---
# T-4931 The design, the guides, and the conventions say how to read the ledger, what an overrule does, and what an agent does when its decision is overruled

## Work

Describe what was built, in the present tense. It waits for the other tasks, since it says what they turned out to do.

- **The strategic agents' design.** Write the delegate's subsection "The ledger and the overrule" in place of the decision that stands there: the three lists and what puts a thread in each, a line and its card, the overrule by the state of the work, and what comes with an overruled waiver, allow, and agreement. Under how the delegate starts, add the overrule without a preference. Where the document says how an answer reaches the digest, add the overrule. Leave the page, the summary rules, and the overrule rate as they stand there.
- **The CLI's design.** The two commands with their arguments, the three host API methods, the overrule among the marks of an entry, the packages `ledger` and `overrule` in the tree, the guard's rule, and the send back on an overrule.
- **The workflow's design.** An overrule sends a story back as the operator's reply does. It is the one entry a finished item's thread takes.
- **The guide to flai.** `flai ledger` and `flai thread overrule` with an example of each, beside the other thread commands.
- **The operator's guide.** How to read the ledger, what each reason under `Needs you` asks of them, how to overrule from a card, what that does in each state, what it cannot undo, and how to give or strike a preference.
- **The conventions**, here and in the template, a sentence or two in each. `work-management.md`: an entry marked `(overrule)` is the operator's answer in place of the delegate's, so the agent undoes what it built on the decision, goes by the answer, and resolves the thread. `strategic-agents.md`: a planner does the same on its plan's thread, and no strategic agent overrules.
- **The template's changelog**, under `Unreleased`: the delegate's role file, the sentences, and the flai release they need.

Link to ADR-0433 rather than repeat its reasons. Name no story still to come as the one that adds something.

## Done when

- Each document says what flai does, checked against the commands' own output.
- The operator's guide takes a reader from a line of the ledger to an overrule, and on to the agent that works from it.
- The conventions here and in the template have the same new sentences above the baseline marker.
- `flai check --strict` and the markdown lint pass on the paths.

## Notes
