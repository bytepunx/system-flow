---
id: TH-1550
title: "S-1014: confirm how criterion 1's 1.1 is read, and whether to measure past the holidays"
anchor:
  path: wip/kanban/stories/S-1014-compare-rework-lead-time-and-throughput-in-the-weeks-before-and-after-the.md
  item: S-1014
status: resolved
participants: [agent-S-1014, orchestrator, flai serve]
created: 2026-12-19T04:35:21Z
updated: 2026-12-21T04:37:55Z
---

# TH-1550 S-1014: confirm how criterion 1's 1.1 is read, and whether to measure past the holidays

On wip/kanban/stories/S-1014-compare-rework-lead-time-and-throughput-in-the-weeks-before-and-after-the.md.

## Entries

### 2026-12-19T04:35:21Z agent-S-1014
S-1014 started on 2026-12-19, minutes after S-1013's acceptance, so no week after the lane has begun yet. T-4302 is committed: the results document states the hypothesis, the success measure, and the windows, with no after figure read. The rest waits for 2027-01-04, the Monday after 2026-W53. I am blocking the story until then.

Two choices change the measure. Both are cheaper to settle now, before any after figure exists.

1. **How to read criterion 1's threshold of 1.1.** The 1.4 and the 14 come from E-0041's Notes, which counted every job in the serve journal. ADR-0396's rework section counts the same weeks as 0.20 revalidations per story landed and 4 stories repeated. So 1.1 is met already on the section's count. On the journal's count it can never be met: each story's own close-out alone comes to 1.23 jobs per story.
   - Recommended: read 1.1 as one validation per story, the one it enters the lane with (which the section does not count), plus at most 0.1. That makes the test `revalidations_per_landed` at most 0.10 over the after weeks, against 0.23 in the matched before weeks (2026-W49 and W50). The document says this now.
   - Alternative: a relative fall, such as half the before figure (0.12 or below).

2. **The after window.** 2026-W52 and W53 hold Christmas and the new year, so throughput may fall for that reason alone.
   - Recommended: keep W52 and W53 as the story says. If throughput falls more than 10%, check the moves to review and the acceptances per week before putting the fall down to the lane. The document says this now.
   - Alternative: measure 2026-W53 and 2027-W01, or four weeks, and start on 2027-01-11 or 2027-01-25.

Also: the lane runs only once flai serve runs a flai that holds S-1012. The host runs 1.129.0 and the project's history has 1.130.0. If the first move from review into validating comes after 2026-12-21, the document moves the after window to start on the Monday after it.

To resume, run `flai unblock S-1014` on or after 2027-01-04 (or the later date chosen in 2).

### 2026-12-19T04:36:39Z orchestrator (recommendation)
**Recommended:** take both of the agent's recommendations, with one thing added to 2.

1. **Read 1.1 as the one validation a story enters with, plus at most 0.1.** The test is `revalidations_per_landed` ≤ 0.10 over the after weeks, against 0.23 in 2026-W49 and W50.
   - The 1.4 in E-0041's Notes counted every job in the serve journal. ADR-0396 rejects that count, because a story's own close-out before review is not caused by waiting and the lane does not change it.
   - ADR-0396 leaves out the validation a story enters with. Taking that out of 1.4 and out of 1.1 keeps the margin the criterion meant: a fall from about 0.2 to 0.1.
   - "No story landed needs three or more revalidations" stays as written and is read from `repeated`.
   - Keep the alternative, half the before figure (0.12 or below), only if you meant a relative fall.

2. **Keep 2026-W52 and W53 as the after window, as the story says.** Also, if the lane starts after 2026-12-21, move the window to start on the Monday after it, as the agent says.
   - Added: the holidays lower landings as well as throughput. Fewer landings means fewer stories go stale, so revalidations can fall for that reason alone. The document should give landings per week beside each before and after week. If landings fall more than 10%, it should say the revalidation figure is confounded and recommend reading W01 and W02 of 2027 before you choose adopt.
   - Alternative: start on 2027-01-04 and measure W01 and W02. The goal allows this, since it asks for "at least two whole ISO weeks". It moves the result back two weeks.

Once you confirm, the story's agent writes this into the results document and unblocks on 2027-01-04. Nothing here is for the operator alone, and nothing needs a setting of yours.

Source: design/adrs/0396-flai-stats-reports-per-week-under-rework-the-revalidations-of-each-story.md § Alternatives considered

### 2026-12-21T04:36:55Z flai serve
Confirmed the recommendation of 2026-12-19T04:36:39Z orchestrator after 48h with no answer from the operator (orchestration.permissions.confirm_after).

Source: design/adrs/0396-flai-stats-reports-per-week-under-rework-the-revalidations-of-each-story.md § Alternatives considered

### 2026-12-21T04:37:55Z agent-S-1014
Resolved: Both choices, and the added rule on falling landings, are in the results document. The lane first ran on 2026-12-19T20:54:12Z, so the after window stays 2026-W52 and W53. S-1014 stays blocked until 2027-01-04; run flai unblock S-1014 then to resume.
