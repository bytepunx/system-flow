---
id: T-4920
type: task
nature: feature
title: The design, the guides, and the convention say what the preferences record is, who writes it, and how the operator adds and strikes an entry
status: done
parent: S-1139
owner: alex
created: 2027-01-01T02:27:03Z
updated: 2027-01-01T14:29:27Z
transitions:
  - to: ready
    at: 2027-01-01T14:25:26Z
    by: agent-S-1139
  - to: in-progress
    at: 2027-01-01T14:25:27Z
    by: agent-S-1139
  - to: done
    at: 2027-01-01T14:29:26Z
    by: agent-S-1139
stream: S-1139
tags: [cli, template]
touches: [design/system/strategic-agents.md, design/system/flai-cli.md, design/system/agent-context.md, design/system/repository-layout.md, docs/users/flai.md, docs/users/conventions.md, docs/operators/index.md, template/CHANGELOG.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, flai/cmd/preference_guide_test.go]
after: [T-4919]
usage:
  source: log
  seconds: 239
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 1077
      output: 26372
      cache_read: 3778671
      cache_write: 144150
      cost: 2.4405
---
# T-4920 The design, the guides, and the convention say what the preferences record is, who writes it, and how the operator adds and strikes an entry

## Work

Describe what was built, in the present tense. It waits for the other tasks, since it says what they turned out to do.

- **The strategic agents' design.** Write the subsection "The standing preferences" in place of the decision that stands there: the record and its fields, who writes an entry and how, what a strike leaves behind, which entry wins, how a decision cites one, and what the delegate does when none covers a design choice. Under the curator's "Absorption and compaction", say that no entry is absorbed by the record.
- **The CLI's design.** `flai preference` among the commands, the two rules of `flai check`, the source of `flai thread decide`, the guard's rule, and the package in the tree of packages.
- **The design of an agent's context.** The delegate's pack holds every entry that applies, whatever the budget.
- **The layout of a repository, and the guide to the conventions.** The record's place, its form, and that flai makes it with the first entry: the template ships none.
- **The guide to flai.** The three commands with an example of each, and what a citation looks like on a thread.
- **The operator's guide**, in the delegate's section: read what the delegate goes by, add a preference from a thread, strike one the delegate inferred, and what each changes from its next run on. Say how `stated` and `inferred` differ and which wins.
- **The convention** `strategic-agents.md`, here and in the template, above the marker: one sentence under "As the curator", that the preferences record is not the digest's and no entry is absorbed by it.
- **The template's changelog**, under `Unreleased`: the changed role files and convention, and the flai release they need.

Link to ADR-0433 rather than repeat its reasons. Name no story still to come as the one that adds something.

## Done when

- Each document says what flai does, checked against the commands' own output.
- The operator's guide takes a reader from an answer they gave to a preference the delegate goes by, and from one they disagree with to its strike. Following it does both.
- The convention here and in the template has the same new sentence above the marker.
- `flai check --strict` and the markdown lint pass on the paths.

## Notes
