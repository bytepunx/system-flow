---
id: I-0443
title: flai guard checks no shell write of a strategic role's session, so the planner, the orchestrator, the analyzer, and the curator are held to their files by the file tools alone
class: impression
status: closed
count: 1
first_reported: 2026-12-02T20:10:41Z
last_reported: 2026-12-02T20:10:41Z
updated: 2026-12-09T15:24:53Z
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

# I-0443 flai guard checks no shell write of a strategic role's session, so the planner, the orchestrator, the analyzer, and the curator are held to their files by the file tools alone

## Description
flai guard checks no shell write of a strategic role's session, so the planner, the orchestrator, the analyzer, and the curator are held to their files by the file tools alone

## Instances

### 2026-12-02T20:10:41Z
Report: design/analysis/2026-12-02-all.md.
Found by the analysis of 2026-12-02 (Finding R3). A risk with no observed instance: the rule that the analyzer edits nothing but its report, the curator no file, and the planner and the orchestrator no file but through flai is enforced for Edit and Write and rests on the role's prompt for the shell. The read-only sub-agents got the shell check in ADR-0141; the roles that run as the operator did not.

## Impact
Read from the code at dc277233b, not run. flai/internal/guard/roles.go asRole, case Shell (lines 149-163), runs g.refuse over the line's words, which looks at flai, git, eval, and a shell's -c. flai/internal/guard/call.go 269-287 calls written(), the check ADR-0141 added for a redirect, tee, cp, or sed -i outside the temporary folder, only when ReadOnly says the caller is a read-only sub-agent. design/system/strategic-agents.md, The analyzer's guard: "Other shell commands pass, as a sub-agent's do (ADR-0060), so a file written through the shell is not seen", which ADR-0141 has since made untrue of a read-only sub-agent. design/conventions/strategic-agents.md: a role "runs as the operator: on the host, as the operator's user, with the operator's credentials and the provider's key, held to its rules by flai guard alone". No guard test of a role uses a redirect or tee on a file outside the temporary folder.

## Remediation

Found by the analysis in [2026-12-02-all.md](../analysis/2026-12-02-all.md).

Story S-0920 remediates this issue, created from it at 2026-12-09T00:06:31Z.
Closed 2026-12-09T15:24:53Z: S-0920 fixed it: flai guard now judges every file a strategic role's own shell command writes outside the temporary folder by held.edit, the rule that judges its Edit and Write, so the planner, the orchestrator, and the curator write no file of the checkout through the shell and the analyzer writes under {design}/analysis/ alone (ADR-0351; TestARolesShellWriteIsHeldToTheFoldersItsFileLetsItEdit, TestGuardHoldsARolesShellWriteToItsRoleFile).
