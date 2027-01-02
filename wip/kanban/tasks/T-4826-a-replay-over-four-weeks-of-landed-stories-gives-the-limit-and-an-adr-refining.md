---
id: T-4826
type: task
nature: improvement
title: A replay over four weeks of landed stories gives the limit, and an ADR refining ADR-0411 settles it with the operator
status: backlog
parent: S-1123
owner: agent
created: 2026-12-31T13:02:58Z
updated: 2027-01-02T10:03:17Z
transitions: []
stream: S-1123
tags: [cli]
touches: [design/adrs/README.md, design/system/code-domains.md]
after: [T-4825]
---
# T-4826 A replay over four weeks of landed stories gives the limit, and an ADR refining ADR-0411 settles it with the operator

## Work

Criteria 5 and 6. Its place in the plan: after the script, whose dry run the replay uses.

Replay the stories landed in the last four weeks through the dry run at limits of 3, 4, and 6 minutes, each in both orders the script knows, and write the table into a section of its own in `code-domains.md`. For each suite failure the lane sent back in that time, say whether the test that failed would have been selected.

Write the ADR, proposed, refining ADR-0411. It puts back the tests of the importers and the real-git tests where they fit, gives the limit and the order in which tests are left out, and leaves the rest to the lane. Open one thread on this story that asks for both: the limit, 4 minutes recommended unless the replay speaks for another, and the order, the one the replay speaks for. Say what each choice costs and catches. Write the answer into the ADR and accept it.

## Done when

- The table gives the median and the longest time per limit and order, and the failures caught of the failures there were.
- A story the replay cannot judge, because its packages no longer exist, is counted and left out.
- The operator has answered on the thread on the limit and the order, the ADR cites it, and the ADR is accepted.

## Notes

Added by planner-S-1123 on 2026-12-31, from the threads and `.flai-cache/verify` of that day.

- **Count the close-outs first.** Until 2026-12-30 the close-out ran the integration tests, so a broken importer or real-git test showed there and never reached the lane. ADR-0411 counts 7 failures of that tier in 130 runs from 15 to 29 December. Say how many of those the new rule would have caught, beside criterion 6's count. It is the better figure until the lane has run these tests alone for some weeks.
- **Where the lane's failures are.** `flai stats --json` counts them per week under `rework`. Which test failed is on the thread the lane opened, titled "Acceptance sent back: S-nnnn's job on entering validate: suite …". The job records under `.flai-cache/verify/jobs` keep only each story's last job.
- **The lane's failures so far.** It has sent stories back eight times for a failed suite, never for the kind of test this story is for. Only the last three came after ADR-0411:

  | Thread | Story | What failed |
  |--------|-------|-------------|
  | TH-1638, TH-1656 | S-1037, S-1057 | The branch was behind main |
  | TH-1696, TH-1697, TH-1701 | S-1057, S-1065, S-1076 | `flai check`, on a field the host's flai did not know |
  | TH-1782 | S-1095 | The markdown lint |
  | TH-1767, TH-1797 | S-1089, S-1101 | The 2,000-line limit, which the `source-size` tier runs before review since S-1106 |

- **How much room a limit of 4 minutes leaves.** In the last close-out of each of the 23 stories verified since ADR-0411, `go-test` took 198 s at the median. In 10 of them it took more than 240 s for the changed packages alone, so there the rule adds nothing.
- **Who counts as depending.** The packages that import a changed one, directly or through others, as TH-1826 decided. What this leaves out cannot break through an import.
- **The limit is on the kept times, not on the clock.** `go-test` took 509 s and 699 s on two stories whose packages took about 300 s in others. Say in the ADR that a loaded host takes longer.
- **Offer "leave the rule as it is" as a choice** when the replay catches few failures. If the operator takes it, ask on the same thread whether to cancel the story, since criteria 1 to 3 then have nothing to meet.
- **The ADR also says** in which order packages are left out, and that the four tests of the whole repository stay with the lane.

Added by planner-E-0048 on 2027-01-02:

- **The figures before the splits, to compare with:** the changed packages and their importers took the median story 490 s, and 6 of 170 stories would have run them within four minutes. Of the 164 others, the changed packages alone were over it for 71. Both were measured while `cmd` took 142 s and `serve` 121 s.
- **The delegate may answer the thread for the operator.** TH-1803 says the limit is asked here and not decided there.

Added by planner-S-1123 on 2027-01-02. The counts below come from today's imports and the times in `code-domains.md`, with no test run. The packages that table does not name share their 53 s equally.

- **A ninth failure of the lane.** S-1139 was sent back on TH-1848: a test of `serve` reads the files of `cmd` and failed on one S-1139 added. `serve` does not import `cmd`, so this rule would not have caught it. The `operator-text` tier runs that test before review since S-1144.
- **The splits will bring few whole selections under the limit.** Only 17 of the 170 stories changed nothing below `serve`, `cmd`, and `mcpserver`. For most of the others the parts of a divided package still import what was changed, so the time of the whole stays. What shortens it is S-1240:

  | Limit | Importers counted | Whole `-short` selection fits today | Once S-1240's targets are met |
  |-------|-------------------|-------------------------------------|-------------------------------|
  | 4 minutes | as `{importers}` does | 6 of 170 | 6 |
  | 4 minutes | as T-4825 does | 6 | 6 |
  | 6 minutes | as `{importers}` does | 17 | 17 |
  | 6 minutes | as T-4825 does | 46 | 75 |

- **Judge the rule by what it leaves out,** not by how many selections fit whole. At 4 minutes, with the times of S-1240 and the count of T-4825, the median story would leave out 3 of 39 packages. Those left out most are `mcpserver`, `check`, `serve`, and `guard`. Give this per limit beside the table Done when asks for.
- **Why there are two orders.** With the real-git tests left out first they would hardly ever run, since the whole selection is nearly always over 4 minutes. The other order keeps those of the changed packages and leaves out importers first (TH-1871). The whole module took about half as long again without `-short`, so at 4 minutes there is room for one of the two and seldom for both.
- **The packages of each story** come from `scripts/test-cost.sh --stories`, which T-4848 makes count a moved file where it is now. Give them to the dry run.
- **The limit counts no compiling.** A kept time is the test binary's own. Compiling and linking come on top: `operator-text` takes 2 s, or 28 s when `serve` has to be compiled first. Run the tier on the clock for a small, a median, and a large selection, and put both times in the ADR.
- **What no import shows.** A test that reads another package's files, or builds and runs flai, can break with no import between them. Say in the ADR that the lane keeps those, but for the tiers that run such tests by name.
