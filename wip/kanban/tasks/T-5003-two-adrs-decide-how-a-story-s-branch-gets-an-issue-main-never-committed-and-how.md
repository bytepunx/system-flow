---
id: T-5003
type: task
nature: improvement
title: Two ADRs decide how a story's branch gets an issue main never committed and how a rebase merges an issue both sides added, and the design and the guide say the same
status: backlog
parent: S-1155
owner: alex
created: 2027-01-02T11:07:18Z
updated: 2027-01-02T11:07:18Z
transitions: []
stream: S-1155
tags: [adr, design, docs]
touches: [design/adrs/README.md, design/system/continuous-improvement.md, design/system/flai-cli.md, docs/users/flai.md]
---
# T-5003 Two ADRs decide how a story's branch gets an issue main never committed and how a rebase merges an issue both sides added, and the design and the guide say the same

## Work

ADR-0352 commits the main checkout's uncommitted issue files before a story's branch is cut, but only when an issue's `## Remediation` names the story. Only `flai issue story` and `issue_story` write that line. S-1024 was written by hand, so its two issues stayed behind. Write two ADRs, since each holds one decision, and accept both with `flai adr accept`, which also writes the index.

The first refines ADR-0352: a story's branch gets each issue the story names that the main checkout holds uncommitted.

- **At the start.** The commit ADR-0352 makes runs when an uncommitted, open issue names the story as made from it, as today, or when the story or one of its tasks names that issue by its ID in its title, body, or touches. What is committed stays as ADR-0352 says. The subject becomes `chore: [S-nnnn] commit the issues it names before its branch is cut`.
- **At the close.** An issue written after the branch was cut, or whose commit at the start failed, is missing from the worktree. Closing it there takes main's uncommitted file into the worktree first and then closes it, so the close is on the branch. An issue that main has committed since is not copied: the refusal says to run `flai stream sync` first, as today.
- List as lost: making every writer of a story add the remediation line, which a story written by hand still misses; committing the issues folder at every start; and closing main's copy, which ADR-0352 already rejected.

The second refines ADR-0126: a rebase merges an issue file that both sides added.

- It merges only when the two versions have one ID and one title. What both hold is taken as the base: the equal fields, the instances both hold, and the lines of the body both hold. The rules of ADR-0126, ADR-0336, and ADR-0356 then apply over that base.
- An issue closed on one side and open on the other is closed.
- It stops as today when the title, the class, or the description differs, or when one side deleted the file.

Then bring the text in step, with a link to each ADR:

- `design/system/continuous-improvement.md`: the **Merge** item, the **Uncommitted** item, and the item on a story made from an uncommitted issue.
- `design/system/flai-cli.md`: the rows of `flai stream open`, `flai stream sync`, and `flai issue`.
- `docs/users/flai.md`: the **Issue files** item under sync, and the paragraph "You need not commit the issue before its story starts".

The ADRs' own files are not in the touches, since their numbers are given when they are made. This task waits for none.

## Done when

- Both ADRs are accepted and in the index, one refining ADR-0352 and one refining ADR-0126.
- The two design documents and the guide say when flai commits an issue at a start, what a close in a worktree does with an issue main holds uncommitted, and how a rebase merges an issue file both sides added. None still says that only the `## Remediation` line triggers the commit.
- `flai check --strict` and the markdown lint pass.

## Notes
