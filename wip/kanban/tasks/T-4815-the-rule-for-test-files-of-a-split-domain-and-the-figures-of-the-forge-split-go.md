---
id: T-4815
type: task
nature: improvement
title: The rule for test files of a split domain, and the figures of the forge split, go into the design
status: backlog
parent: S-1119
owner: agent
created: 2026-12-31T13:01:26Z
updated: 2027-01-02T09:29:26Z
transitions: []
stream: S-1119
tags: [cli]
touches: [design/system/code-domains.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md]
after: [T-4814]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 6
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 1
          output: 11
          cache_read: 61525
          cache_write: 1398
          cost: 0.0808
---
# T-4815 The rule for test files of a split domain, and the figures of the forge split, go into the design

## Work

Criterion 6. Its place in the plan: last, since it measures what the moves gave.

Run `scripts/test-cost.sh` as the baseline was run and write this split's row in the table of figures. Then write, as a short list in its own section, how the split was made: what goes to the base, what is passed in, where shared test helpers live, and what the boundary test covers. The later splits follow it. Update the package tree and the text on `serve` in `flai-cli.md`.

If the figure misses its target, open a thread on this story with the figure, the target, and a recommendation to keep or undo the split, and end as for any question.

## Done when

- The row has both figures, the target, and the command, and says whether the target was met.
- `flai-cli.md` names both packages, and no design or docs line names a file that moved.
- `flai check --strict` and the markdown lint pass.

## Notes

Added by planner-S-1119 on 2026-12-31:

- **Say which selection a figure is for.** `serve` and `cmd` import the forge package, so a change to it still selects both wherever importers are tested. The close-out tests the changed packages alone (ADR-0411), and there the forge package runs by itself. Write the figure for each, or the row reads as a miss or a gain by accident.
- **The section on how a split is made** also says two things every later split needs:
  - What it does with its own methods on `serve`'s `Dir`. They cannot move unchanged, since a Go method must be in its type's package. Each becomes a function over the base's `Dir`, or a method on a type of the new package. Methods in files no split takes, such as `dashboards.go` and `upgrade.go`, stay on `serve`'s `Dir`.
  - That it adds the new package to `opScanned` in `flai/internal/serve/operator_text_test.go`.
- **The dashboard's inventory names moved files.** In `design/system/flaiover-dashboard.md`, rows A21 to A25, A34, and B85 to B87 name `flai/internal/serve/forge.go` and `forgemerge.go`. Correct the path in each row.
- **In `flai-cli.md`,** the sections The forge pass, Reading the pull request back, and The merge through the remote name the files, and so does row A23 of its list of actions. They also name `serve.ForgeState` and `serve.MergeStory`.
- **ADRs, analysis reports, and issues keep the old names.** They are records of their time.

Added by planner-E-0048 on 2027-01-02:

- **The target:** a change to the forge pass runs under 5 s of tests in a close-out, against the 121 s of 2026-12-31. If S-1240 has made `serve`'s slow tests quick by then, compare with the time it wrote.
- **For the later splits, say where a test helper may live.** The domain check judges test files too. `servetest` is in the domain `serve`, so the tests of a package in `delivery` cannot use it.
