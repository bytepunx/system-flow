---
id: D-0806
title: "S-1076 cannot pass validate while its file carries evidence and flai serve runs 1.136.1: run TH-1700's untick and tick: Recommended: yes, the first option"
kind: answer
sources: [TH-1702]
topics: [testing, release, flai, cli, go, template, conventions, code, all]
paths: [flai/cmd/design_test.go, flai/cmd/design.go, flai/internal/serve/landsync_test.go, scripts/integration.sh, scripts/flai-test.sh, design/conventions/code-quality.md, template/root/design/conventions/code-quality.md, design/issues/I-0558-three-flai-tests-commit-or-rebase-with-no-git-identity-of-their-own-so-each.md, flai/internal/serve/landsync.go, flai/internal/itemedit/notice.go, flai/internal/itemedit/notice_test.go, design/system/flai-cli.md, docs/users/flai.md, scripts/no-git-identity.sh, scripts/no-git-identity-test.sh, scripts/test.sh, scripts/smoke.sh, scripts/README.md, system-flow.yaml, flai/internal/verify/select_test.go, design/system/workflow.md, template/CHANGELOG.md, docs/contributors/index.md, design/issues/summary.md, flai/cmd/branch.go, flai/internal/storygit/sync.go, flai/internal/storygit/sync_test.go, scripts/no-git-identity.gitconfig, design/issues/I-0572-the-mcp-verify-tool-says-flai-serve-is-not-running-while-it-runs-and-the.md, design/issues/I-0566-flai-check-finds-item-unknown-field-outside-the-story-at-close-out.md, design/issues/I-0561-a-story-that-adds-a-work-item-front-matter-field-cannot-use-it-on-its-own-item.md]
date: 2026-12-29
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0806 S-1076 cannot pass validate while its file carries evidence and flai serve runs 1.136.1: run TH-1700's untick and tick: Recommended: yes, the first option

The operator, alex, answered TH-1702 at 2026-12-29T06:58:20Z.

What was asked:

```text
flai sent S-1076 back from validate on TH-1701. The job's check failed on one error: `item.unknown-field` for the `evidence:` block in S-1076's own item file. That check runs inside flai serve, the host's flai 1.136.1, which predates the field. The code passed: integration was not reached, and the close-out at 7ac9d77 passed every tier.
```

The answer:

````text
**Recommended:** yes, the first option. In your own shell on the host, in the main checkout, run this first, then confirm here:

```bash
scripts/flai.sh criteria untick S-1076 1 2 3 4 5 6 && scripts/flai.sh criteria tick S-1076 1 2 3 4 5 6
```

- **Run it before you confirm.** Your confirmation starts S-1076's agent, which then checks that the `evidence:` block is gone.
- **Use the command, not the dashboard's boxes.** The dashboard ticks through the host's flai 1.136.1, which keeps fields it does not know, so I expect the block would stay.
- **It is allowed.** Unticking drops a criterion's evidence (ADR-0404 §1), and your own tick needs none (§2).

**The second option is not open yet.** No published flai knows `evidence`. The release run for 1.136.8, still going when I wrote TH-1700, has since failed (run 52463574090). It failed on the three tests S-1076 fixes, and no others. So S-1076 has to land before a newer flai can be published.

This is the same command TH-1700 asks for. Run it once; you need not reply on TH-1700 as well.

I have not run it: an agent's tick is refused without evidence.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/adrs/0404-an-agent-s-tick-of-a-criterion-carries-evidence-the-commit-the-files-and-the.md § 2. The tick
````

Source: TH-1702.
