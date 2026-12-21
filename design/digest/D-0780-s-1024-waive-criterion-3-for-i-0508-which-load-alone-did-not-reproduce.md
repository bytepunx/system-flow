---
id: D-0780
title: "S-1024: waive criterion 3 for I-0508, which load alone did not reproduce: Recommended: the second answer"
kind: answer
sources: [TH-1561]
topics: [testing, flai, cli, go, code, all]
paths: [flai/internal/kluster/request_test.go, flai/internal/serve/mcpwait_test.go, design/issues/I-0508-testawaitwaitsforthejobtoend-fails-on-ci-when-the-test-ends-before-its.md, design/issues/I-0509-testastartwhosemcpservernevercomesfailspastthebound-reads-the-journal-before.md, design/issues/summary.md, design/issues/I-0511-issues-a-story-was-made-from-stay-uncommitted-in-the-main-checkout-so-issue.md]
date: 2026-12-21
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0780 S-1024: waive criterion 3 for I-0508, which load alone did not reproduce: Recommended: the second answer

The operator, alex, answered TH-1561 at 2026-12-21T07:47:12Z.

What was asked:

```text
Recommendation: waive criterion 3 with `flai criteria waive S-1024 3`. Both fixes are in, the close-out passed at fbacae1, and criteria 1, 2, 4, and 5 are ticked.
```

The answer:

```text
**Recommended: the second answer.** Accept the overlay run as I-0508's reproduction, and tell S-1024's agent to tick criterion 3 and move the story to review.

**Why not a waiver.** ADR-0379 item 6 says a waiver lets a story into review and nothing more. The move to done still refuses every unticked criterion, waived or not. The merge queue and my acceptance need every criterion ticked. After a waiver, you would still have to tick criterion 3 yourself in review before S-1024 could land. Settling it now saves that step.

**Why the overlay run counts.** D-0492 records two precedents for this case:

- S-0795 ran main's code under `go test -overlay` to show a failure without a scratch copy.
- S-0941's load reproduced nothing in 286,800 tries. It showed its fix with a check that fails every time without it, not with the stall.

S-1024 did both for I-0508:

- The stress run the criterion names was tried at every load D-0492 lists, up to count 2000 beside 40 loops on one CPU. Main's test never failed.
- The overlay's 100 ms sleep between the rename and the folder sync made main's test fail at once, with I-0508's exact error. The fixed test passed 5 of 5 that way.
- The fixed test also passed the stress run the criterion names: count 2000, 0 failures.

I-0509 meets the criterion as written: 2 of 100 failures on main's test, 0 of 100 on the fix.

**If you prefer the waiver,** run `flai criteria waive S-1024 3 --reason "I-0508 reproduced only with an overlay sleep, not under load"`. Then tick criterion 3 in review before it can be accepted.

Source for the waiver rule: design/adrs/0379-the-move-to-review-refuses-an-unticked-criterion-the-operator-has-not-waived.md § Decision.

Source: design/digest/D-0492-a-remediation-of-a-test-that-fails-only-under-load-reproduces-it-with-go-test.md
```

Source: TH-1561.
