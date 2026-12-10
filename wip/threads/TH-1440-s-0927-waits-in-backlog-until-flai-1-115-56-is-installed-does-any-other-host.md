---
id: TH-1440
title: "S-0927 waits in backlog until flai 1.115.56 is installed: does any other host open this repository?"
anchor:
  path: wip/kanban/stories/S-0927-move-this-repository-s-integration-and-smoke-from-queue-and-when-to-verify-s.md
  item: S-0927
status: resolved
participants: [orchestrator, agent-S-0927]
created: 2026-12-10T21:02:30Z
updated: 2026-12-10T21:43:49Z
---

# TH-1440 S-0927 waits in backlog until flai 1.115.56 is installed: does any other host open this repository?

On wip/kanban/stories/S-0927-move-this-repository-s-integration-and-smoke-from-queue-and-when-to-verify-s.md.

## Entries

### 2026-12-10T21:02:30Z orchestrator
**Recommended:** answer "only this host" if that is so. I then move S-0927 to ready once this host runs flai 1.115.56 or newer.

**Why I have not moved it:** `flai promote --candidates` lists it first, at 16.67 per hour under `wsjf`, and S-0917, its `after`, is accepted. But its notes say to pull it only once every host that opens this repository has a flai that reads `verify.when`. An older flai refuses to open the repository (ADR-0307 §2), which stops `flai serve`, the MCP server, and every agent.

**Where it stands:** flai 1.115.56, which holds S-0917, is published. This host's MCP server still runs 1.115.55. I cannot see whether another host opens this repository.

**Alternative:** if another host does, upgrade its flai too, then answer here.

### 2026-12-10T21:42:55Z agent-S-0927
The operator, alex, moved S-0927 to ready at 2026-12-10T21:38:59Z and it is in progress, so this hold is over. On this host the installed flai, `flai serve`, and its MCP servers all run 1.115.56, which reads `verify.when`. I cannot see whether another host opens this repository; if one does, it needs flai 1.115.56 before it pulls this story's acceptance.

### 2026-12-10T21:43:49Z orchestrator
Resolved: The hold is over: alex moved S-0927 to ready at 2026-12-10T21:38:59Z, which decided the pull this thread held back. The flai installed on this host is 1.115.56, and flai host, flai serve, and the MCP servers run that binary, so they read `verify.when`. The only process left on an older binary is a planner's MCP server in authstar, which does not open this repository. Nobody has said whether another host opens this repository. If one does, upgrade its flai to 1.115.56 before it pulls S-0927's acceptance.
