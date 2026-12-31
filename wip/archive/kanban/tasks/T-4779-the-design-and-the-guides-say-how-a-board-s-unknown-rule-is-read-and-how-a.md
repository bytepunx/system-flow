---
id: T-4779
type: task
nature: improvement
title: The design and the guides say how a board's unknown rule is read and how a story adds a rule to this repository's board, and I-0518 is closed
status: done
parent: S-1109
owner: alex
created: 2026-12-30T15:32:10Z
updated: 2026-12-31T10:47:11Z
transitions:
  - to: ready
    at: 2026-12-31T10:45:33Z
    by: agent-S-1109
  - to: in-progress
    at: 2026-12-31T10:45:34Z
    by: agent-S-1109
  - to: done
    at: 2026-12-31T10:47:11Z
    by: agent-S-1109
stream: S-1109
tags: [docs, issues]
touches: [design/system/workflow.md, design/system/flai-cli.md, design/system/work-hierarchy.md, docs/users/flai.md, docs/operators/runbooks/change-the-board.md, design/issues/I-0518-an-older-flai-refuses-to-open-a-project-whose-board-names-a-rule-a-newer-flai.md, design/issues/summary.md, design/adrs/0427-flai-runs-a-workflow-file-that-names-a-rule-it-does-not-implement-without-that.md, design/system/project-manifest.md, docs/operators/settings.md]
after: [T-4777, T-4778]
usage:
  source: log
  seconds: 97
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 134
      output: 5135
      cache_read: 926962
      cache_write: 58845
      cost: 0.7594
---
# T-4779 The design and the guides say how a board's unknown rule is read and how a story adds a rule to this repository's board, and I-0518 is closed

## Work

Waits for T-4777 and T-4778, whose warning, log line, and fields file entry the documents describe.

1. `design/system/workflow.md`, the section on the workflow file: except `workflow.rule` from the errors that refuse the project, and say what a move does with an unknown rule.
2. `design/system/flai-cli.md`: the paragraph on `flai check`'s workflow codes and the `workflow.rule` row, which say the parser refuses the file.
3. `design/system/work-hierarchy.md`, "Fields an older flai does not know": the fields file lists the rule names, and an older flai skips a rule with a warning until a publish raises `flai.minimum`.
4. `docs/users/flai.md`: the `workflow.rule` row, and the paragraph saying an error there stops every other command.
5. `docs/operators/runbooks/change-the-board.md`: "Add a rule to a move" says what an older flai does with a rule it lacks and how to clear it, and "Before the story is accepted" excepts `workflow.rule` beside `workflow.suite`. Say that a story may add a rule to flai and name it on the board in one change, once the host's flai is the release that carries this story or newer: a flai older than that still refuses the file.
6. Close the issue with `flai issue close I-0518 --reason`, naming the ADR and the test that reproduces it.

Leave the accepted ADRs as they are, and this repository's board too: naming `rebased` on it is not part of this story.

## Done when

- [ ] No document under `design/system` or `docs` still says a rule flai lacks refuses to open the project, checked in each section `flai doc search` finds for `workflow.rule` and for "a rule flai does not implement"
- [ ] The runbook says from which flai a new rule may be named on the board in the story that adds it
- [ ] I-0518 is closed with a reason naming the ADR and the test, and `design/issues/summary.md` follows
- [ ] The markdown lint and `flai check --strict` on the story pass

## Notes
