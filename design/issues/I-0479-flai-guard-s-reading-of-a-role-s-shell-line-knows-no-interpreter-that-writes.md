---
id: I-0479
title: flai guard's reading of a role's shell line knows no interpreter that writes (python3, node, awk, curl -o, tar), takes env -S's glued string as one program, and allows /tmp by prefix without resolving a link
class: impression
status: open
count: 1
first_reported: 2026-12-14T06:11:42Z
last_reported: 2026-12-14T06:11:42Z
updated: 2026-12-14T06:11:42Z
usage:
  strategic:
    - kind: analyzer
      seconds: 97
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 6
          output: 5230
          cache_read: 623054
          cache_write: 28284
          cost: 0.7865
        - model: claude-haiku-5-5
          input: 33
          output: 12546
          cache_read: 2158055
          cache_write: 43061
          cost: 0.1387
---

# I-0479 flai guard's reading of a role's shell line knows no interpreter that writes (python3, node, awk, curl -o, tar), takes env -S's glued string as one program, and allows /tmp by prefix without resolving a link

## Description
flai guard's reading of a role's shell line knows no interpreter that writes (python3, node, awk, curl -o, tar), takes env -S's glued string as one program, and allows /tmp by prefix without resolving a link

## Instances

### 2026-12-14T06:11:42Z
Report: design/analysis/2026-12-14-all.md.
Analyzer run of 2026-12-14 (S-0959). S-0919 and S-0920 closed I-0442 and I-0443: quoted substitutions, backslashed names, variables, heredocs to a shell, xargs, find -exec, command, and busybox are read now, each with a test. What remains is that the guard lists writers rather than allowing known readers, so a program it does not know writes where it likes. A strategic role runs as the operator on the host, held "to its rules by flai guard alone" (design/conventions/strategic-agents.md, Rules). It needs injected text in something the role reads. No instance.

## Impact
Read by the explorer, not run. flai/internal/guard/writes.go lines 156 to 182 list the writers the guard judges for a role (ADR-0351) and a read-only sub-agent (ADR-0141): redirections, tee, sed -i, perl -i, cp, mv, install, ln, dd, rm, touch, and formatters; python3 -c, node -e, ruby -e, awk, curl -o, wget -O, tar -C, and make have no branch. flai/internal/guard/guard_refusals.go lines 452 to 506 refuse an unreadable program only when it is a shell script; lines 358 to 363 need the bare word git, and writes.go lines 222 to 244 take env -S 'git commit' as one program. This run read writes.go lines 205 to 218: temporary() allows an absolute path under /tmp, /dev, or os.TempDir by cleaned string prefix, with no EvalSymlinks, so a link made under /tmp to a file outside it is a permitted destination. fish and tcsh are not in guard_shell.go line 13's shells. This run's own python3 heredocs wrote its working files under /tmp/analyzer, which the rule allows; the guard did not read the scripts.

## Remediation

Found by the analysis in [2026-12-14-all.md](../analysis/2026-12-14-all.md).
