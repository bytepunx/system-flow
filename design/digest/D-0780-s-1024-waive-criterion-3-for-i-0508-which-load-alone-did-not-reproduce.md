---
id: D-0780
title: "S-1024: waive criterion 3 for I-0508, which load alone did not reproduce: Recommended: the second answer"
kind: answer
sources: [TH-1561, I-0508, S-1024, S-1070]
topics: [testing, go, flai]
paths: [flai/internal/kluster/request_test.go, flai/internal/atomicfile, design/issues/I-0508-testawaitwaitsforthejobtoend-fails-on-ci-when-the-test-ends-before-its.md, design/adrs/0379-the-move-to-review-refuses-an-unticked-criterion-the-operator-has-not-waived.md, design/adrs/0406-a-criterion-the-operator-waived-holds-neither-the-acceptance-nor-the-validating.md]
date: 2026-12-21
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0780 S-1024: waive criterion 3 for I-0508, which load alone did not reproduce: Recommended: the second answer

A criterion that asks for a race to be reproduced under a stress run is met, when no load reproduces it, by a `go test -overlay` run that puts a sleep in the race window: main's test must fail there with the issue's exact error, and the fixed test must pass there and under the stress run. The agent then ticks the criterion on the operator's word, rather than going to review on a waiver.

S-1024's agent asked on TH-1561 whether to waive criterion 3 for [I-0508](../issues/I-0508-testawaitwaitsforthejobtoend-fails-on-ci-when-the-test-ends-before-its.md), which failed 0 times under every load tried, up to count 2000 beside 40 busy loops on one CPU. The operator, alex, confirmed the orchestrator's recommendation at 2026-12-21T07:47:12Z:

```text
Accept the overlay run as I-0508's reproduction, and tell S-1024's agent to tick criterion 3 and move the story to review.
```

One reason the recommendation gave no longer holds. It said that a waiver only let a story into review, so a waived criterion still had to be ticked before the story landed ([ADR-0379](../adrs/0379-the-move-to-review-refuses-an-unticked-criterion-the-operator-has-not-waived.md) item 6). S-1070 replaced that item on 2026-12-29: a criterion the operator waived holds neither the acceptance, the validating lane, nor the merge queue, and its box stays unticked ([ADR-0406](../adrs/0406-a-criterion-the-operator-waived-holds-neither-the-acceptance-nor-the-validating.md)). So no agent ticks a waived criterion, or asks for a tick, to let a story land.

What stands is the answer on evidence: the overlay run verifies such a criterion, so it is ticked and needs no waiver. The operator had also recorded a waiver on S-1024, which the ticked criterion made unneeded.

How to run the stress load and the overlay is in D-0492.

Sources: TH-1561, S-1070.
