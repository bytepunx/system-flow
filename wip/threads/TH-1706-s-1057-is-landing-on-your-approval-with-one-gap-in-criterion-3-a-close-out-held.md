---
id: TH-1706
title: "S-1057 is landing on your approval with one gap in criterion 3: a close-out held for an upgrade loses the log lines about the pointer repair"
anchor:
  path: design/system/flai-cli.md
status: resolved
participants: [orchestrator, delegate]
created: 2026-12-29T08:46:25Z
updated: 2027-01-02T09:15:54Z
---

# TH-1706 S-1057 is landing on your approval with one gap in criterion 3: a close-out held for an upgrade loses the log lines about the pointer repair

On design/system/flai-cli.md.

## Entries

### 2026-12-29T08:46:25Z orchestrator
**Recommended:** let S-1057 land, and draft a small follow-up story for the gap below.

You approved S-1057 at 08:09:39 UTC, before this was found. It entered `validate` at 08:45:05 and lands by itself if its integration and smoke suites pass. I opened this thread here, not on S-1057, because an open thread on the story would stop the landing and withdraw your approval.

## The gap

Criterion 3 says the job's log names what each pointer held and what flai serve wrote. That fails in one case:

1. A close-out, or a rebase and resolve, is requested while flai serve waits to upgrade flai.
2. `verifyPass.answer` in `flai/internal/serve/verifyjob.go` puts the pointers right, then calls `hold`, which keeps only the request.
3. After the restart the request runs, finds the pointers already right, and its job's log says nothing about them.

The old and new values are then only in flai serve's own log. `startJob` has the same gap when an upgrade begins to wait just as the job starts.

The pointers are still put right, and the check on changes during the job still works. Only the record in the job's log is lost. I found this by reading the code at `5d09b7c582b4`. I did not reproduce it, and no test covers it.

The other four criteria are met, and the close-out passed at that commit.

## The follow-up

Keep the repaired pointers with the held request, write them at the top of the log of the job that later starts, and add a test that holds a request during an upgrade and reads that log.

## If you would rather fix it first

Send S-1057 back before it lands, and its agent makes the fix on the same branch:

```bash
flai move S-1057 in-progress --reason "criterion 3: a held request loses the pointer repair's log lines"
```

### 2027-01-02T09:06:55Z delegate (decision)
Verdict: The log lines lost when a close-out waits for an upgrade are fixed in a follow-up story, and the story that landed stands.

Class: scope

Choice: S-1057 has landed, and the gap goes to the draft S-1237, made from I-0644, beside the other two faults in the same check. It keeps the repaired pointers with the held request, writes them at the top of the later job's log, and adds a test that holds a request during an upgrade and reads that log. This follows preference P-05.

No act: nothing is left for the operator to carry out.

Passed over:

- Send the story back: it has landed already
- A story of its own: it would change the same files as the other

Reason: The operator prefers to ship what is built and to write a story for the rest. What was built works, and only the record of a repair is lost in one rare case. The follow-up story changes the same code for a larger fault, so the two cost little together. Until it lands, flai serve's own log holds the lines.

Source: design/system/operator-preferences.md

### 2027-01-02T09:15:54Z orchestrator
Resolved: S-1057 landed and stands, as the delegate decided on 2027-01-02. The lost log lines go to the draft S-1237, made from I-0644, beside the fix for the worktree's git pointers.
