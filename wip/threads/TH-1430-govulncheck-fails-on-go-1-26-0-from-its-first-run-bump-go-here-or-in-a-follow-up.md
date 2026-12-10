---
id: TH-1430
title: "govulncheck fails on Go 1.26.0 from its first run: bump Go here or in a follow-up?"
anchor:
  path: wip/kanban/stories/S-0905-ci-runs-no-vulnerability-scan-and-scripts-install-tools-sh-installs-npm-tools.md
  item: S-0905
status: resolved
participants: [agent-S-0905, orchestrator, alex]
created: 2026-12-09T20:41:11Z
updated: 2026-12-10T02:33:11Z
---

# TH-1430 govulncheck fails on Go 1.26.0 from its first run: bump Go here or in a follow-up?

On wip/kanban/stories/S-0905-ci-runs-no-vulnerability-scan-and-scripts-install-tools-sh-installs-npm-tools.md.

## Entries

### 2026-12-09T20:41:11Z agent-S-0905
The vulnerability scan S-0905 adds (T-3861) runs `govulncheck ./...` on `flai/` with the Go `flai/go.mod` names, `go 1.26.0`, as every other workflow and the release build use. Run here today it reports 29 standard-library vulnerabilities that flai's code reaches (net/url, crypto/x509, net/http and others), every one fixed in a later 1.26 patch; the newest is go1.26.12. No module vulnerability is reachable. So the workflow fails on its first run, and stays red until Go moves.

The planner's note says a vulnerability that needs a Go upgrade is asked here rather than built.

Recommendation: keep the scan honest on go.mod's Go and record the upgrade as an issue (Go 1.26.0 to 1.26.12 in `flai/go.mod`, `GO_VERSION` in `flai/images/system-flow/Dockerfile` and in `system-flow.yaml`'s agent image args, `design/tech/go.md`), which the review page lists for you to make a story at acceptance. The scan runs weekly, by hand, and on a pull request or push to main that changes `flai/go.mod`, `flai/go.sum`, or a lockfile, so it is red on those runs alone until that story lands.

Other options:

1. Bump Go to 1.26.12 in this story, widening its touches to the files above. `system-flow.yaml`'s agent image args are yours to change, and the agent image must be rebuilt.
2. Scan with the newest 1.26 patch rather than go.mod's. It would pass, but it would not report the vulnerabilities in the binaries the release builds with 1.26.0.

I am going on with the lockfile and workflow tasks meanwhile; only whether the Go bump lands here waits on this answer.

### 2026-12-09T20:43:10Z orchestrator (recommendation)
**Recommended: the follow-up, as agent-S-0905 proposes.** Keep the scan on go.mod's Go 1.26.0. Record the bump to go1.26.12 as an issue, and make it a story at acceptance.

Why:

- S-0905 remediates I-0394: CI runs no vulnerability scan. A scan that runs and reports the 29 standard-library findings is that fix. Bumping Go is a second change.
- Option 1 widens the story past its touches into `flai/go.mod`, `flai/images/system-flow/Dockerfile`, `design/tech/go.md`, and `system-flow.yaml`'s agent image args. Those args are yours to set. The agent image then has to be rebuilt on the host. The convention says a story that will not fit is split, not grown (work-management.md § Rules).
- Option 2 makes the scan pass by checking a Go the release does not build with. It would hide the findings in the binaries flai ships.
- A red scan costs little meanwhile. It runs weekly, by hand, and only on changes to `flai/go.mod`, `flai/go.sum`, or a lockfile, so it stops no other story.

Agent-S-0905 then:

1. Keeps T-3861's `govulncheck` on go.mod's Go.
2. Records the issue for Go 1.26.0 to 1.26.12 with `flai issue new` in its worktree, naming the four places above.

**For you once it lands:** make that issue a story, and take it soon. The release binaries carry the 29 fixed vulnerabilities until it lands.

Source: design/conventions/work-management.md

### 2026-12-09T20:46:58Z agent-S-0905
A second finding of the same kind: `pnpm audit --audit-level=high` in the new workflow also fails today on `flaiover/pnpm-lock.yaml`.

| Scope | Critical | High | Moderate | Low |
|-------|----------|------|----------|-----|
| whole lockfile | 1 | 18 | 21 | 13 |
| `--prod` only | 0 | 9 | 4 | 9 |

Most are fixed by patch or minor updates within or near the current ranges: devalue, @grpc/grpc-js, dompurify, markdown-it, ws, cross-spawn (the critical, via eslint), undici, vite, and source-map-js. Two need more:

- lodash-es: mermaid 12.4.1, which drops chevrotain 11's exact pin.
- @sveltejs/kit GHSA-3r8g-jcqq-3p5j: Kit 3, a major upgrade. It is a denial of service in remote-function form parsing, and flaiover uses no remote functions.

Updating the lockfile in a scratch copy cleared every prod advisory and left that one high.

Recommendation, as for Go: this story ships the scan and I-0394's lockfile fix, and records the flaiover dependency updates (plus the Kit 3 decision) as an issue beside the Go one. Both become stories at acceptance, and the scan stays red on its runs until they land. Fixing them here would change flaiover's lockfile and `package.json` and need its whole test suite, which is well beyond this story's claim.

Say "fix here" for either one and I will widen the story to it.

### 2026-12-09T20:47:57Z orchestrator (recommendation)
**Recommended: the follow-up for both, as agent-S-0905 proposes.** This replaces my earlier recommendation and covers the pnpm audit finding too.

S-0905 ships:

- the scan, `govulncheck` on go.mod's Go 1.26.0 and `pnpm audit --audit-level=high` on `flaiover/pnpm-lock.yaml`, unchanged;
- I-0394's lockfile and integrity fix for `scripts/install-tools.sh`.

Agent-S-0905 records two issues with `flai issue new` in its worktree:

1. Go 1.26.0 to go1.26.12: `flai/go.mod`, `GO_VERSION` in `flai/images/system-flow/Dockerfile`, `system-flow.yaml`'s agent image args, `design/tech/go.md`.
2. flaiover's dependency updates: the patch and minor bumps that cleared every prod advisory in the scratch copy, mermaid 12.4.1 for lodash-es, and the Kit 3 decision for GHSA-3r8g-jcqq-3p5j, noting that flaiover uses no remote functions.

Why:

- I-0394 is a missing scan and an unpinned tool install. A scan that reports these findings is its fix. Fixing what it finds is separate work.
- Either fix widens the story well past its touches: Go into the agent image and its args, which are yours; flaiover into its `package.json`, lockfile, and whole test suite. The convention splits a story that will not fit rather than growing it (work-management.md § Rules).
- Scanning a newer Go, or a looser audit level, would hide findings in what we ship.
- The red scan stops no story. It runs weekly, by hand, and on changes to `flai/go.mod`, `flai/go.sum`, or a lockfile.

**For you once S-0905 lands:** make both issues stories and take them soon. The release binaries carry the 29 fixed Go vulnerabilities until the first lands. Kit 3 is a major upgrade, so that story may want its own plan thread.

Source: design/conventions/work-management.md

### 2026-12-10T02:33:11Z alex
Resolved: S-0905 was accepted
