---
id: TH-1827
title: "S-1117 is not accepted yet: two of the proposed splits do not name all the files that move, and one has a target it cannot reach"
anchor:
  path: wip/kanban/stories/S-1117-name-flai-s-domains-and-what-each-may-import-measure-what-a-change-to-each.md
  item: S-1117
status: resolved
participants: [orchestrator, alex]
created: 2027-01-01T00:11:41Z
updated: 2027-01-01T00:24:57Z
---

# TH-1827 S-1117 is not accepted yet: two of the proposed splits do not name all the files that move, and one has a target it cannot reach

On wip/kanban/stories/S-1117-name-flai-s-domains-and-what-each-may-import-measure-what-a-change-to-each.md.

## Entries

### 2027-01-01T00:11:41Z orchestrator
**Recommended:** send S-1117 back to its agent for the three corrections below. They are all in one document, `design/system/code-domains.md`, and need no new measurement. Reply "yes, fix these" and the story goes back.

S-1117 measures what flai's tests cost and proposes where to split its largest packages. I checked it at commit `a45f18549bee`. The close-out passed there, and criteria 1, 2, 3, 4 and 6 are met. Criterion 5 is not: it asks that each proposed split name the files that move and a target measure.

## What S-1117's agent is to change

1. **Name every file that moves, for three splits.**
   - **Launcher** (section "4. The launcher"): it says 25 files, but the names and patterns given match 14. Name the other 11.
   - **Strategic roles** (section "5. The strategic roles"): it says 24 files, but the patterns match 18. The rest are only "those that hold or confirm a role's start". Name them.
   - **Base package** (section "1. The base package and the forge pass"): it says the state folder, the journal entry, the refusal, and the small helpers move. Name the files they are in.
2. **Correct the target for publishing a release** (section "3. Publishing a release", and its row under "Figures of each split").
   - The target is that the short tests of `cmd` take at least 23 s less. The split's own tests take 29 s today.
   - The document also says the slow lock test is made quick before any split, which saves about 7 s. That test is in this split's files, so about 22 s are left to move, less than the 23 s target.
   - State the target against the time after that fix, as the strategic roles' target already does. Four fifths of what is left, the share the acceptance's target uses, is about 17 s.
3. **Untick criterion 5 until both are done,** then tick it again with evidence from the new commit.

## Why it matters

ADR-0431, which this story brings, says a split that misses its target is undone. As written, the release split would be undone even if it went perfectly. The stories that do the splits will also take their file lists from this document.

## Alternative

Accept it as it is, and let each split's own story name its files and correct its target. That is quicker now, but criterion 5 would be ticked without being met. You would have to approve the story yourself.

## Not checked

The per-package test times and the replay of past stories were not measured again, since that takes a 10 to 20 minute test run.

The plan changes on TH-1826 wait for this story to be accepted. Nothing here changes that recommendation.

### 2027-01-01T00:24:57Z alex
Resolved.
