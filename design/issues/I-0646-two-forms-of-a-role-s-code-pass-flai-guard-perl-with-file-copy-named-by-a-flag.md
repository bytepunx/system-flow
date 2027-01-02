---
id: I-0646
title: "Two forms of a role's code pass flai guard: perl with File::Copy named by a flag, and code that holds a variable among other text"
class: defect
status: open
count: 1
first_reported: 2027-01-02T09:05:09Z
last_reported: 2027-01-02T09:05:09Z
updated: 2027-01-02T09:05:09Z
---

# I-0646 Two forms of a role's code pass flai guard: perl with File::Copy named by a flag, and code that holds a variable among other text

## Description
Two forms of a role's code pass flai guard: perl with File::Copy named by a flag, and code that holds a variable among other text

## Instances

### 2027-01-02T09:05:09Z
Shown by TH-1762, from reading the code and not run. For a strategic role or a read-only sub-agent, `perlCalls` in `flai/internal/guard/code_languages.go` counts `copy` and `move` as writes only when the code's own text names `File::Copy`, so `perl -MFile::Copy -e` passes. `wholeVariable`, used in `flai/internal/guard/scripts.go`, refuses code that is wholly a variable, and not code that holds one among other text, where ADR-0414 says that code from a variable is refused. The fix: count the module named by the flag, and refuse code that expands any variable, with a test for each. I-0593 records a third form with another cause.

## Remediation
