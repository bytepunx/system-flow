---
id: T-4826
type: task
nature: improvement
title: A replay over four weeks of landed stories gives the limit, and an ADR refining ADR-0411 settles it with the operator
status: backlog
parent: S-1123
owner: agent
created: 2026-12-31T13:02:58Z
updated: 2026-12-31T13:03:22Z
transitions: []
stream: S-1123
tags: [cli]
touches: [design/adrs/README.md, design/system/code-domains.md]
after: [T-4825]
---
# T-4826 A replay over four weeks of landed stories gives the limit, and an ADR refining ADR-0411 settles it with the operator

## Work

Criteria 5 and 6. Its place in the plan: after the script, whose dry run the replay uses.

Replay the stories landed in the last four weeks through the dry run at limits of 3, 4, and 6 minutes, and write the table into a section of its own in `code-domains.md`. For each suite failure the lane sent back in that time, say whether the test that failed would have been selected.

Write the ADR, proposed, refining ADR-0411. It puts back the dependents' tests where they fit, and leaves the rest to the lane. Open one thread on this story with the limit, 4 minutes recommended unless the replay speaks for another, and what each choice costs and catches. Write the answer into the ADR and accept it.

## Done when

- The table gives the median and the longest time per limit, and the failures caught of the failures there were.
- A story the replay cannot judge, because its packages no longer exist, is counted and left out.
- The operator has answered on the thread, the ADR cites it, and the ADR is accepted.

## Notes
