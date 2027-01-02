---
id: T-4843
type: task
nature: experiment
title: The results document recommends what to divide next, what to undo, or to stop
status: backlog
parent: S-1129
owner: agent
created: 2026-12-31T13:04:16Z
updated: 2027-01-02T09:32:00Z
transitions: []
stream: S-1129
tags: [cli]
touches: [design/experiments/S-1129-compare-tests-run-close-out-time-holds-and-send-backs-in-the-weeks-before-and-after-flai-s-code-was-divided-and-recommend-what-to-divide-next.md, design/experiments/README.md, design/system/code-domains.md]
after: [T-4842]
---
# T-4843 The results document recommends what to divide next, what to undo, or to stop

## Work

Criterion 5. Its place in the plan: after the comparison, which it rests on.

Judge each remaining part by what it would save on the stories that landed since the splits: in `cmd` the settings commands of `flai serve`, the item, issue, and thread commands, the roles and the guard, and `verify` and `kluster`; in `serve` the host's upkeep. Judge a separate Go module by the same figures. Recommend, and open one thread on this story with the recommendation, so that the operator can have the next stories drafted.

Bring `code-domains.md` in line with what the figures show.

## Done when

- Each remaining part is recommended or not, with its expected saving.
- The thread is answered and resolved, and the document records the answer.
- `flai check --strict` and the markdown lint pass.

## Notes

Added by planner-S-1129 on 2026-12-31:

- **The index.** Add the document's row to the table in `design/experiments/README.md` here, since its last column is the recommendation.
- **A planned split that was dropped** is a remaining part too. TH-1826 dropped three: the dashboard and host commands, the kluster pass, and the jobs with the merge queue pass. Judge them with the others. The contract of the host API, S-1120, was put off.
- **A figure too thin to judge** supports no recommendation. Say what more weeks would settle, and prefer stopping to dividing on a guess.
