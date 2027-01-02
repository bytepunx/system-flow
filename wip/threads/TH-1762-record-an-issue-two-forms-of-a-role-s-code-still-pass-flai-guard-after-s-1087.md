---
id: TH-1762
title: "Record an issue: two forms of a role's code still pass flai guard after S-1087, perl -MFile::Copy and code partly from a variable"
anchor:
  path: design/system/strategic-agents.md
status: resolved
participants: [orchestrator, delegate]
created: 2026-12-30T08:04:51Z
updated: 2027-01-02T09:15:56Z
---

# TH-1762 Record an issue: two forms of a role's code still pass flai guard after S-1087, perl -MFile::Copy and code partly from a variable

On design/system/strategic-agents.md.

## Entries

### 2026-12-30T08:04:51Z orchestrator
**Recommended:** record these two gaps as one new issue, with no story yet. They do not hold S-1087: its verifier found both criteria met at `ac70b866`, you approved it, and it is in the validating lane.

**What still passes, for a strategic role or a read-only sub-agent:**

1. `perl -MFile::Copy -e 'copy("a", "design/x")'`, and `move` the same way. The guard counts `copy` and `move` as writes only when the code's own text names `File::Copy` (`perlCalls` in `flai/internal/guard/code_languages.go`). Here the module is named in the `-M` flag instead.
2. `python3 -c "a=1; $CODE"`. The guard refuses code that is wholly a variable, not code that holds one (`wholeVariable`, used in `flai/internal/guard/scripts.go`). ADR-0414 says that code from a variable is refused, and does not list this among what it leaves open.

**How sure this is:** the verifier and I read this in the branch's code. Neither of us has run it: the guard refused the verifier's attempts to probe it.

**A related gap is recorded already:** I-0593, a write split by a command substitution, such as `curl -H "$(date)" -o x`. The verifier notes that ADR-0414 § 8, the list of what the guard does not see, leaves it out. The issue, the guides, and the guard's help do name it.

**Alternative:** add both to I-0593, so that one story closes all three. The causes differ, so I prefer a separate issue.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2027-01-02T09:07:01Z delegate (decision)
Verdict: The two forms of code that still pass flai's guard are recorded as one new issue, with no story of their own yet.

Class: routine

Choice: Recorded as I-0646, apart from I-0593, with no story of its own yet. Whoever plans S-1184, the draft on I-0593, reads I-0646 as well, and says whether one story can close both.

No act: nothing is left for the operator to carry out.

Passed over:

- Add both to the issue on command substitution: the causes differ

Reason: Both let a role write a file by code the guard does not read as a write. Nobody has run either, and a role that follows its rules uses neither. Their cause differs from the gap already recorded, so a separate issue keeps each fix clear. The cost is that the two stay open until somebody plans them.

No source: this decision rests on none.

### 2027-01-02T09:15:56Z orchestrator
Resolved: Both forms are recorded as I-0646, with no story of their own yet, as the delegate decided on 2027-01-02. When the draft S-1184, on the related gap I-0593, is planned, I check that its plan says whether it can close I-0646 too.
