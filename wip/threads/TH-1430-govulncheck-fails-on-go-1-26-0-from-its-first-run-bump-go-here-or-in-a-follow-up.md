---
id: TH-1430
title: "govulncheck fails on Go 1.26.0 from its first run: bump Go here or in a follow-up?"
anchor:
  path: wip/kanban/stories/S-0905-ci-runs-no-vulnerability-scan-and-scripts-install-tools-sh-installs-npm-tools.md
  item: S-0905
status: open
participants: [agent-S-0905]
created: 2026-12-09T20:41:11Z
updated: 2026-12-09T20:41:11Z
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
