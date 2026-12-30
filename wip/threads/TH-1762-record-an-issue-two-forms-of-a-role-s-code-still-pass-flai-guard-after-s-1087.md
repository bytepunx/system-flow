---
id: TH-1762
title: "Record an issue: two forms of a role's code still pass flai guard after S-1087, perl -MFile::Copy and code partly from a variable"
anchor:
  path: design/system/strategic-agents.md
status: open
participants: [orchestrator]
created: 2026-12-30T08:04:51Z
updated: 2026-12-30T08:04:51Z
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
