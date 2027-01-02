---
id: I-0596
title: Some tiers' paths leave out files their result depends on, so a commit that changes only those reuses the tier
class: defect
status: open
count: 1
first_reported: 2026-12-30T08:45:45Z
last_reported: 2026-12-30T08:45:45Z
updated: 2027-01-02T09:00:40Z
---

# I-0596 Some tiers' paths leave out files their result depends on, so a commit that changes only those reuses the tier

## Description
Some tiers' paths leave out files their result depends on, so a commit that changes only those reuses the tier

## Instances

### 2026-12-30T08:45:45Z
Story: S-1089.
S-1089: found by the verifier's review of ADR-0415, under which a close-out after a new commit runs again only the tiers whose paths match what the commit changed. In system-flow.yaml, golangci-lint does not name flai/.golangci.yaml, vet and golangci-lint do not name flai/go.mod and flai/go.sum, and go-test does not name scripts/no-git-identity.sh, which runs it, or scripts/close-out.sh, which flai/internal/closeout/script_test.go runs. A commit after a passed close-out that changes only one of these reuses the tier. The lane's integration suite catches the go-test cases; a lint case shows in CI or at the next close-out that runs the linter. Nothing has failed because of it yet. Fix: add the files to those tiers' paths, and check what {packages} and {importers} give for flai/go.mod.

## Remediation

Story S-1220 remediates this issue, created from it at 2027-01-02T09:00:40Z.
