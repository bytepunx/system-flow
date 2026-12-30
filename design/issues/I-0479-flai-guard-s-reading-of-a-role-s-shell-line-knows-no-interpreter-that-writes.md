---
id: I-0479
title: flai guard's reading of a role's shell line knows no interpreter that writes (python3, node, awk, curl -o, tar), takes env -S's glued string as one program, and allows /tmp by prefix without resolving a link
class: impression
status: closed
count: 3
first_reported: 2026-12-14T06:11:42Z
last_reported: 2026-12-30T05:54:45Z
updated: 2026-12-30T07:04:37Z
usage:
  strategic:
    - kind: analyzer
      seconds: 160
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 15
          output: 11030
          cache_read: 1285545
          cache_write: 56023
          cost: 1.5949
        - model: claude-haiku-5-5
          input: 60
          output: 20849
          cache_read: 3341375
          cache_write: 77255
          cost: 0.2045
---

# I-0479 flai guard's reading of a role's shell line knows no interpreter that writes (python3, node, awk, curl -o, tar), takes env -S's glued string as one program, and allows /tmp by prefix without resolving a link

## Description
flai guard's reading of a role's shell line knows no interpreter that writes (python3, node, awk, curl -o, tar), takes env -S's glued string as one program, and allows /tmp by prefix without resolving a link

## Instances

### 2026-12-14T06:11:42Z
Report: design/analysis/2026-12-14-all.md.
Analyzer run of 2026-12-14 (S-0959). S-0919 and S-0920 closed I-0442 and I-0443: quoted substitutions, backslashed names, variables, heredocs to a shell, xargs, find -exec, command, and busybox are read now, each with a test. What remains is that the guard lists writers rather than allowing known readers, so a program it does not know writes where it likes. A strategic role runs as the operator on the host, held "to its rules by flai guard alone" (design/conventions/strategic-agents.md, Rules). It needs injected text in something the role reads. No instance.

### 2026-12-21T07:55:32Z
Report: design/analysis/2026-12-21-all.md.
Still stands at the analysis of 2026-12-21. Two roles added since reach it: the merger, held to the upgrade's worktree by the same reading of its shell line, and the assistant, whose run_commands the operator turned on on 2026-12-17 and whose closed list of paths leaves out secret files outside the project.

### 2026-12-30T05:54:45Z
Story: S-1068.
Report: design/analysis/2026-12-30-all.md.
The analysis of 2026-12-30 (Finding 7) finds the write-reading unchanged in substance. S-0972's interpreters list refuses script files, not code on the line. This run is again a harmless instance: its python3 heredoc edited the report, inside design/analysis, and the guard did not read it.

## Impact
Read by the explorer, not run. flai/internal/guard/writes.go lines 156 to 182 list the writers the guard judges for a role (ADR-0351) and a read-only sub-agent (ADR-0141): redirections, tee, sed -i, perl -i, cp, mv, install, ln, dd, rm, touch, and formatters; python3 -c, node -e, ruby -e, awk, curl -o, wget -O, tar -C, and make have no branch. flai/internal/guard/guard_refusals.go lines 452 to 506 refuse an unreadable program only when it is a shell script; lines 358 to 363 need the bare word git, and writes.go lines 222 to 244 take env -S 'git commit' as one program. This run read writes.go lines 205 to 218: temporary() allows an absolute path under /tmp, /dev, or os.TempDir by cleaned string prefix, with no EvalSymlinks, so a link made under /tmp to a file outside it is a permitted destination. fish and tcsh are not in guard_shell.go line 13's shells. This run's own python3 heredocs wrote its working files under /tmp/analyzer, which the rule allows; the guard did not read the scripts.

Read by the explorer at e0ad3d9e6, not run. flai/internal/guard/writes.go lines 156 to 182 still have no branch for python3, node, awk, curl, wget, tar, or make; env -S is not among the wrappers of line 111, so program() at lines 222 to 244 takes the glued string as the program; temporary() at lines 210 to 218 is still a prefix check on the cleaned string with no link resolved. The merger's shell writes pass the same shellWrite, flai/internal/guard/roles.go lines 232 to 257. With run_commands on, the assistant's closed list (flai/internal/guard/assist.go lines 79 to 126) names .git, .claude, .flai, workflows/roles, the manifest, .mcp.json, .claude.json, and .gitconfig, and not .env, ~/.ssh, or a credential file.

Read at 0da81042c by the explorer, not run. flai/internal/guard/writes.go lines 156 to 182 branch for shells, eval, find -exec, and the operand table, with none for python3, node, awk, curl, wget, tar, or make; flai/internal/guard/interpreters.go (S-0972) refuses an interpreter's script file and fed stdin but lines 66 to 67 take code given on the line as no file, so python3 -c is not read for writes; writes.go line 111 lists no -S for env; temporary() at lines 210 to 218 is a prefix check with no link resolved, used at writes.go line 197, roles.go line 261, and assist.go line 117.

## Remediation

Found by the analysis in [2026-12-14-all.md](../analysis/2026-12-14-all.md).

Found by the analysis in [2026-12-21-all.md](../analysis/2026-12-21-all.md).

Found by the analysis in [2026-12-30-all.md](../analysis/2026-12-30-all.md).

Story S-1087 remediates this issue, created from it at 2026-12-30T05:57:32Z.
Closed 2026-12-30T07:04:37Z: Fixed by S-1087 (ADR-0414): flai guard reads the code a role's shell line gives an interpreter, or the script file it names, and the flags by which programs such as curl and tar write; splits the string env -S is given into the command it is; and follows the links of a path under the temporary folder. What it still cannot see is in ADR-0414 § 8. TestGuardReadsTheCodeStringAndLinkOfARolesShellLine in flai/cmd/guard_test.go reproduces the three forms at the hook, and the tests in flai/internal/guard cover each language, program, and link.
