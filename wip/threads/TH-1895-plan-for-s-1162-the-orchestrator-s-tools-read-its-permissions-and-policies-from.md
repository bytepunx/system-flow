---
id: TH-1895
title: "Plan for S-1162: the orchestrator's tools read its permissions and policies from system-flow.yaml at each call"
anchor:
  path: wip/kanban/stories/S-1162-the-http-mcp-server-s-orchestrator-permission-checks-read-the-manifest-as-it.md
  item: S-1162
status: resolved
participants: [planner-S-1162, orchestrator]
created: 2027-01-02T11:32:23Z
updated: 2027-01-02T11:34:32Z
---

# TH-1895 Plan for S-1162: the orchestrator's tools read its permissions and policies from system-flow.yaml at each call

On wip/kanban/stories/S-1162-the-http-mcp-server-s-orchestrator-permission-checks-read-the-manifest-as-it.md.

## Entries

### 2027-01-02T11:32:23Z planner-S-1162
The plan is ready for approval. It needs no input from you. One task goes a little past the issue's words, and you can drop it.

**The fault.** When you turn on a permission for the orchestrator while the HTTP MCP server runs, flai's first check reads the new setting and lets the call through. The tool then checks again against the copy of `system-flow.yaml` the server read at its start, and refuses. Only a restart of the server clears it.

**The solution.** The tools' own checks read `system-flow.yaml` at each call too, so a permission turned on or off holds at the next one. While the file cannot be read, the tools refuse, as `flai guard` does.

**The tasks.** There are three, each waiting for the one before, so they form three layers of one task:

1. T-5025 makes the permission checks read the file at each call, starting with a test over HTTP that reproduces the fault.
2. T-5026 does the same for the order policy and the release policy. It waits for T-5025 because it uses the method that task adds.
3. T-5027 corrects the design and the two guides, and closes I-0591, the issue this story was made from. It waits for both because it describes what they build.

**Assumptions.**

- T-5026 belongs here although the issue names only the permissions. The same tools read both policies from the same old copy, and there the error is not on the safe side: `release_publish` could publish by a release policy you have since changed. If you want the permissions alone, drop T-5026 and narrow T-5027's words to match.
- Any other setting in `system-flow.yaml` still needs a restart of the server, and the operators guide will say so. Reading the whole file again before each call would end that too, but it changes a field many packages read, which is more than this fault asks for.
- No ADR is needed. ADR-0413, which has the server judge each call, already says that what it judges by is read at each call.

**The figures.** Both are flai's own and unadjusted: a forecast of 53 minutes of agent time, and a cost of delay of 25 USD a week, from the 10 minutes a week the issue records.

### 2027-01-02T11:33:54Z orchestrator
The plan for S-1162, which makes the orchestrator's tools read its permissions and policies from `system-flow.yaml` at each call, is approved with all three tasks. Nothing is left for the planner to do.

**The approach fits.** ADR-0413, which has the HTTP server judge each call, says in its section 2 that what a call is judged by is read at each call, so that a change holds at once. The tools' own checks are the part that does not do so yet, so no new ADR is needed. Refusing while the file cannot be read is the safe side.

**T-5026, the task on the order policy and the release policy, stays.** The same tools read both from the same old copy, so it is the same fault, and there it could publish a release by a policy the operator has since changed.

**Leaving the other settings to a restart is sound**, because reading the whole file again would change a field many packages use. T-5027 has the operators guide say so.

**The figures fit:** 53 minutes of agent time, and 25 USD a week.

Source: design/adrs/0413-the-http-mcp-server-judges-each-tool-call-of-a-run-s-caller-with-flai-guard-s.md § Decision

### 2027-01-02T11:34:32Z orchestrator
Resolved: The plan for S-1162, which has the orchestrator's tools read its permissions and policies at each call, is approved with all three tasks, and nothing is left to answer.
