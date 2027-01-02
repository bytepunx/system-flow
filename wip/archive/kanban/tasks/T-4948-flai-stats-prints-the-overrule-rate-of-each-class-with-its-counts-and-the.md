---
id: T-4948
type: task
nature: feature
title: flai stats prints the overrule rate of each class with its counts, and the design and the guides say how to read it before turning a class off
status: done
parent: S-1143
owner: alex
created: 2027-01-01T02:53:41Z
updated: 2027-01-02T06:52:34Z
transitions:
  - to: ready
    at: 2027-01-02T06:47:08Z
    by: agent-S-1143
  - to: in-progress
    at: 2027-01-02T06:47:08Z
    by: agent-S-1143
  - to: done
    at: 2027-01-02T06:52:34Z
    by: agent-S-1143
stream: S-1143
tags: [cli]
touches: [flai/cmd/stats.go, flai/cmd/stats_test.go, docs/users/flai-reference.md, docs/users/flai.md, design/system/flai-cli.md, design/system/strategic-agents.md, docs/operators/index.md]
after: [T-4946, T-4947]
usage:
  source: log
  seconds: 326
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 147
      output: 7410
      cache_read: 804603
      cache_write: 64079
      cost: 0.7498
---
# T-4948 flai stats prints the overrule rate of each class with its counts, and the design and the guides say how to read it before turning a class off

## Work

Print the section in a terminal, and describe what the story built. It waits for T-4946, which computes the figures, and for T-4947, whose chart the documents name.

**What `flai stats` prints**, under a heading `overrules`, after the digest: a line for each of the nine classes and one for the total, each with the decisions, those overruled, and the rate in whole percent.

- A class with no decisions prints an en dash for its rate, and its count of 0.
- With no decision in the window it prints nothing, as for other sections with nothing to say. A project with no delegate so sees no change.
- `--json` carries the section whatever it holds.

Say in the command's help what the section counts, and that a decision nobody looked at counts as not overruled. Then regenerate the reference.

**The documents**, each in the present tense:

| Document | What it says |
|----------|--------------|
| `docs/users/flai.md` | What the lines mean, with an example, beside the other sections of `flai stats` |
| `design/system/flai-cli.md` | The section in the row of `flai stats`, with a link to the definition |
| `design/system/strategic-agents.md` | In the delegate's subsection "The overrule rate", what was built, in place of the decision that stands there. Name the command and the chart, and give the 12% from before the delegate as what to compare with. Change no other subsection |
| `docs/operators/index.md` | Where it says how to turn a class off, to read the class's rate and its count first, and that a low rate alone proves nothing |

Link to the ADR and to the metrics document rather than repeat a definition.

## Done when

- A test runs the command on a project whose threads hold decisions and overrules, written by the threads package's own functions. It finds each class's line, the total, and the same figures under `--json`.
- Tests cover a class with no decisions beside one with some, a rate of 0, and the same overrule seen from a shorter and a longer `--since`.
- Tests cover a project with no delegate: the table has no heading for it, and `--json` has the nine classes with 0 and no rate.
- No rate is printed without its count of decisions.
- The reference is current with the help.
- The delegate's subsection no longer says that the rate is yet to be defined, and each document was checked against the command and the chart.
- `flai check --strict`, the markdown lint, and `flai test` pass on the paths.

## Notes
