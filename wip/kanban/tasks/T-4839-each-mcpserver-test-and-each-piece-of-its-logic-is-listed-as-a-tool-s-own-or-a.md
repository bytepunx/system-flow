---
id: T-4839
type: task
nature: improvement
title: Each mcpserver test and each piece of its logic is listed as a tool's own or a domain's
status: backlog
parent: S-1125
owner: agent
created: 2026-12-31T13:03:57Z
updated: 2026-12-31T13:03:57Z
transitions: []
stream: S-1125
tags: [cli]
touches: [design/system/code-domains.md]
---
# T-4839 Each mcpserver test and each piece of its logic is listed as a tool's own or a domain's

## Work

Criterion 1, and the list for criterion 2. It waits for nothing.

Read the source of `mcpserver` and list in its section of `code-domains.md` the logic that is more than reading a tool's input, calling a domain, and shaping its answer, each with where it should go or why it stays. Hand the wide reading to the explorer.

List each test file in the narrative with its time, what it checks, and what should become of it: stay, move, or be shortened, with the test of the domain that covers the case today where there is one. Take the longest first, and stop where what is left takes under a tenth of the package's time.

If the list shows that nothing worth a change is there, open a thread on this story that recommends keeping only criterion 4, and end as for any question.

## Done when

- The section and the list are written, and each entry names a file.
- `flai check --strict` and the markdown lint pass.

## Notes
