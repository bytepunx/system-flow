---
id: T-4892
type: task
nature: feature
title: The design, the guides, and the conventions say how the delegate decides a thread, and that a decision is the answer an agent works on
status: done
parent: S-1136
owner: alex
created: 2027-01-01T02:04:07Z
updated: 2027-01-01T12:11:26Z
transitions:
  - to: ready
    at: 2027-01-01T12:09:14Z
    by: agent-S-1136
  - to: in-progress
    at: 2027-01-01T12:09:14Z
    by: agent-S-1136
  - to: done
    at: 2027-01-01T12:11:26Z
    by: agent-S-1136
stream: S-1136
tags: [cli, template]
touches: [design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flai.md, docs/operators/index.md, template/CHANGELOG.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, design/system/flaiover-dashboard.md, design/workflows/roles/README.md, docs/users/flaiover.md, template/root/design/workflows/roles/README.md]
after: [T-4887, T-4888, T-4890, T-4891]
usage:
  source: log
  seconds: 132
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 5229
      output: 28310
      cache_read: 2979578
      cache_write: 253332
      cost: 2.7799
---
# T-4892 The design, the guides, and the conventions say how the delegate decides a thread, and that a decision is the answer an agent works on

## Work

Describe what was built, in the present tense. It waits for the other tasks, since it says what the command, `flai serve`, the page, and the guard turned out to do.

- **The strategic agents' design.** Write the subsection "What the delegate decides" in place of the decision that stands there, for confirming, overruling, and answering. Cover the entry and its paragraphs, the classes flai sets, what is refused, what a decision starts, and what the delegate leaves. Keep to that subsection. The waiver, the permission prompt, and the acceptance there are still decisions and not running code, so leave their words as they are.
- **The CLI's design.** The command and the tool with their arguments, the decision among the marks of an entry, the package for a secret's shape in the tree of packages, whom a decided thread awaits, and the guard's rules.
- **The guide to flai.** `flai thread decide` beside the other thread commands, with who may run it and what its entry looks like, and `thread_decide` in the table of tools.
- **The operator's guide.** In the delegate's section: what it now decides, where its decisions show, how to answer otherwise on the thread, and which threads it still leaves.
- **The conventions**, here and in the template, one sentence in each. `work-management.md`: a decision by the delegate on a thread is the operator's answer, and the agent that asked carries it out. `strategic-agents.md`: the same where it says what counts as the answer on a planner's thread.
- **The template's changelog**, under `Unreleased`: the role file's new calls, the two sentences, and the flai release they need.

Link to ADR-0433 rather than repeat its reasons. Name no story still to come as the one that adds something.

## Done when

- Each document says what flai does, checked against the commands' own output.
- The operator's guide takes a reader from a decision on a thread to answering otherwise, and the answer reaches the agent.
- The conventions here and in the template have the same new sentences above the baseline marker.
- `flai check --strict` and the markdown lint pass on the paths.

## Notes
