---
id: I-0442
title: flai guard's reading of a shell line passes a refused command inside a double-quoted substitution, behind a backslash or a variable, piped into a shell, or beside a -h given as a flag's value
class: impression
status: closed
count: 1
first_reported: 2026-12-02T20:10:36Z
last_reported: 2026-12-02T20:10:36Z
updated: 2026-12-10T00:46:32Z
usage:
  strategic:
    - kind: analyzer
      seconds: 106
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 8
          output: 7072
          cache_read: 799263
          cache_write: 38597
          cost: 1.0604
        - model: claude-haiku-5-5
          input: 34
          output: 14894
          cache_read: 2105039
          cache_write: 49846
          cost: 0.1326
---

# I-0442 flai guard's reading of a shell line passes a refused command inside a double-quoted substitution, behind a backslash or a variable, piped into a shell, or beside a -h given as a flag's value

## Description
flai guard's reading of a shell line passes a refused command inside a double-quoted substitution, behind a backslash or a variable, piped into a shell, or beside a -h given as a flag's value

## Instances

### 2026-12-02T20:10:36Z
Report: design/analysis/2026-12-02-all.md.
Found by the analysis of 2026-12-02 (Finding R2). A risk with no observed instance. flai guard is what holds a sub-agent and every strategic role to its rules (ADR-0060, ADR-0099, ADR-0143, ADR-0220), and a line an agent writes after reading a thread, a document, or a web page is the way such a form gets run.

## Impact
Read from the code at dc277233b, not run. flai/internal/guard/guard_shell.go 121-126: inside a quote every rune joins the word, before the cases that split on $, ( and the backtick, so "$(git commit -m x)" stays one word that refuse does not read as git. guard_shell.go 165-166 and guard_refusals.go 311: $ only ends a word and path.Base of \git is \git, so e=git; $e commit and \git commit name no program refuse knows. guard_refusals.go 312-324: a shell's script is read for -c and eval only, so a script piped or redirected into sh, or written to the temporary folder and run, is not read. guard_refusals.go 327: a flai command whose arguments hold --help or -h is passed over before the role's rules and ADR-0143's own-name rule, and pflag takes -h as the value of a flag that takes one, as in --reason -h. guard_test.go covers the unquoted substitution (line 152) and a bare --help (lines 410, 693, 1087) and none of these four forms.

## Remediation

Found by the analysis in [2026-12-02-all.md](../analysis/2026-12-02-all.md).

Story S-0919 remediates this issue, created from it at 2026-12-09T00:06:30Z.
Closed 2026-12-10T00:46:32Z: S-0919 fixed it under ADR-0361: flai guard splits a command substitution inside double quotes into commands, removes a backslash as the shell does, substitutes a variable the line gives a literal value and, under a role's rules, refuses a program word it cannot read, reads a script piped from echo, printf, or cat, redirected, or named to a shell, source, or . and refuses one it cannot read under a role's rules, and passes a flai command over for help only where -h or --help stands as a flag. guard_shell_test.go, guard_help_test.go, guard_expansion_test.go, and guard_scripts_test.go reproduce each form.
