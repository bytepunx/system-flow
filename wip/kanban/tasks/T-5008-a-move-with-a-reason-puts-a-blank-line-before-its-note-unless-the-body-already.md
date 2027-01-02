---
id: T-5008
type: task
nature: remediation
title: A move with a reason puts a blank line before its note unless the body already ends in a move note
status: backlog
parent: S-1156
owner: alex
created: 2027-01-02T11:10:43Z
updated: 2027-01-02T11:10:43Z
transitions: []
stream: S-1156
tags: [flai]
touches: [flai/internal/workitem/rules.go, flai/internal/workitem/rules_test.go, design/system/work-hierarchy.md]
---
# T-5008 A move with a reason puts a blank line before its note unless the body already ends in a move note

## Work

`Repo.Move` in `flai/internal/workitem/rules.go` writes a move's reason with `appendNote`, which trims the body's trailing newlines and adds the line straight after the last line. Under a table the note is read as part of the table (MD058), and under a paragraph as a list with no blank line before it (MD032). That is I-0527's cause. A send-back, a cancellation and what it cancels below, a move back, and an epic that follows its story all go through it.

- Give `appendNote` one rule: a blank line goes before the note, unless the body's last line is a move note. Then the note goes straight under that one, so a run of notes stays one list. The rule holds under the `## Notes` heading too, whether the heading was there or `appendNote` adds it.
- Say what a move note is once, in `workitem`, as an exported matcher of one line: `- <UTC time>: moved to <state>: <reason>`. `flai/internal/storygit/itemmerge.go` has the same pattern of its own today. The task on the rebase merge takes this one in its place, so export it under a name that reads well there.
- Write the reproducing tests in `flai/internal/workitem/rules_test.go` first, through `Repo.Move`, and see them fail.
- In `design/system/work-hierarchy.md`, under "Body structure", say where a move's reason goes and the blank line before it.

Neither rule is one of flai's own lint, in `flai/internal/mdlint`, and this repository turns MD032 off. So the tests check the body's text, not a lint.

This task waits for none.

## Done when

- Tests through `Repo.Move` cover Notes that end in a table, in a paragraph, in a list item that is no move note, in a fenced block, and in an earlier move note, Notes with nothing under the heading, and a body with no `## Notes`. Each checks the whole end of the body.
- Two moves with a reason, one after the other, leave one blank line before the first note and none between the two.
- A move without a reason leaves the body as it was, and so does a refused move that gives one.
- A body that ends in several newlines, or in none, gets one blank line before the note, never two.
- The matcher's test refuses a move line with no reason, a line with a time of another shape, and an ordinary list item.
- `flai test` passes on the changed paths.

## Notes
