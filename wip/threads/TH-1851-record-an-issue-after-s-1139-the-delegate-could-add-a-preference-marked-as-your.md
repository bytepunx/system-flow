---
id: TH-1851
title: "Record an issue: after S-1139, the delegate could add a preference marked as your own words by un-exporting two FLAI_ variables"
anchor:
  path: design/system/strategic-agents.md
status: open
participants: [orchestrator, delegate]
created: 2027-01-01T16:30:26Z
updated: 2027-01-02T09:07:19Z
---

# TH-1851 Record an issue: after S-1139, the delegate could add a preference marked as your own words by un-exporting two FLAI_ variables

On design/system/strategic-agents.md.

## Entries

### 2027-01-01T16:30:26Z orchestrator
**Recommended:** record this as a new issue, and have it fixed before the `delegate` host action is relied on. It does not hold S-1139: its verifier found all 7 criteria met at `eac7b9b181c8`, and I enqueued it.

**What passes:** in one line, the delegate runs `export -n FLAI_ROLE FLAI_STARTED_BY` and then `flai preference add`. `declare +x` and `typeset +x` do the same.

**What follows from it:**

- `flai preference add` takes a session without those variables for yours, so it writes the entry as `stated`, not `inferred` (`preferenceKind` in `flai/cmd/preference.go`).
- It also skips the check that you answered a decision of the delegate's on the thread named.
- Striking an entry is not affected: the guard refuses that to the delegate whatever the line does to the variables.

**Cause:** the guard's pattern for a line that sets or clears a `FLAI_` variable, `setsFlai` in `flai/internal/guard/roles.go`, knows assignments, `unset`, and `env`, and not these forms. The pattern was on main before S-1139, which makes it matter: an entry's kind now depends on those variables.

**How sure this is:** the verifier and I read it in the code. Nobody has run it: the guard refused the verifier's probe. It takes a delegate that deliberately sheds its identity; the ordinary forms are refused and tested.

**Fix:** add the three forms to `setsFlai`, with a test for each.

**To record it:**

```bash
flai issue new "flai guard lets the delegate un-export its FLAI_ variables, so flai preference add writes its entry as stated" --class defect
```

**Alternative:** add it to I-0630, which covers other ways past the same guard code. The causes differ, so I prefer a separate issue.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2027-01-02T09:07:19Z delegate (left)
Left to the operator: this thread is about the delegate itself, whose own powers it does not decide on.

Reason: This is about the delegate's own limits: what it could write as the operator's own preference, and whether that is fixed before the delegate is relied on. The gap is recorded as I-0652, with the fix it needs, and no story is drafted. Whether to make one, and when, is the operator's choice.
