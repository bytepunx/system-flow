---
id: T-4998
type: task
nature: remediation
title: An ADR keeps flai's names for a settled block and says approving a file settles its open blocks, and the design says the same
status: backlog
parent: S-1154
owner: alex
created: 2027-01-02T11:02:58Z
updated: 2027-01-02T11:02:58Z
transitions: []
stream: S-1154
tags: [adr, design]
touches: [design/adrs/README.md, design/system/template.md, design/system/strategic-agents.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md]
---
# T-4998 An ADR keeps flai's names for a settled block and says approving a file settles its open blocks, and the design says the same

## Work

ADR-0398 §5 and §6 call the act of keeping a block as it is on disk `--erase`, and its decision `erased`. The code calls them `--approve` and `approved`. ADR-0400 §2, which is later, already lists `approved` among a block's decisions. ADR-0398 is accepted and cannot be edited, so a new ADR settles the names.

- Write the ADR with `flai adr new`, refining ADR-0398, with topics `template`, `cli`, and `dashboard`. It decides:
  - The flag stays `--approve` and the decision `approved`. The reason: the action also approves a merge, and the dashboard, the host API, and ADR-0400 use these names. It lists the rename to `erased` under the alternatives, with its cost: a dashboard and a flai of different ages would disagree on the word.
  - Approving a file, by path or with `--all`, records each of its open blocks `approved`, by the same person at the same time. The note says it was approved with its file. A block already `merged`, `restored`, or `approved` keeps its decision.
  - The approval names those blocks, in its text and in its JSON.
  - A file that goes back to pending after an edit keeps its blocks' decisions, as it does today for a block approved alone.
  - The merge commit's "Settled by hand" lists every file with a settled block, beside the files whose content changed on the branch.
- Accept it with `flai adr accept`, which also writes the index, `design/adrs/README.md`.
- Bring the design in step. `template.md` § The upgrade session describes `Approve`, `Finish`, and the flag's name. `strategic-agents.md` § What the merger leaves to the operator says an approval does not hold back a file with an open block. `flai-cli.md` and `flaiover-dashboard.md` give the answer of `upgrade.approve`.

The ADR's own file is not in the touches, since its number is given when it is made. It waits for no task.

## Done when

- The ADR is accepted, refines ADR-0398, and is in the index.
- Each of the four design documents says what approving a file does to its open blocks, or what the approval answers, and none contradicts the ADR.
- `template.md` cites the new ADR where it explains why the flag is not `--erase`.
- `flai check --strict` and the markdown lint pass.

## Notes
