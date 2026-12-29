---
id: I-0544
title: flaiover's whole-suite close-out fails at random in save.test.ts with 500 where 422 is expected, and passes on the same commit when run again
class: defect
status: closed
count: 2
cost: 10m
first_reported: 2026-12-25T02:15:30Z
last_reported: 2026-12-25T02:21:31Z
updated: 2026-12-29T23:12:41Z
---

# I-0544 flaiover's whole-suite close-out fails at random in save.test.ts with 500 where 422 is expected, and passes on the same commit when run again

## Description
flaiover's whole-suite close-out fails at random in save.test.ts with 500 where 422 is expected, and passes on the same commit when run again

## Instances

### 2026-12-25T02:15:30Z
Story: S-1045.
S-1045's close-out (job S-1045-20261225T020311Z, commit ca47031) stopped at the flaiover tier with 11 failures in 2 test files. The only finding it kept was src/routes/api/docs/file/save.test.ts:221, which got status 500 where 422 was expected. The close-out log keeps only the last failure, so the second failing file is not known. S-1046's jobs and four review lanes were running on the host at the same time. Run alone with the MCP test tool, save.test.ts and the design page test passed. `flai test flaiover` on the same commit passed the whole tier in 4m49s. Possibly the same load-dependent cause as I-0543.

### 2026-12-25T02:21:31Z
Story: S-1045.
S-1045's second close-out (job S-1045-20261225T021532Z, commit c81c565) stopped at the flaiover tier again: 25 failures in 3 files. This time it was src/routes/api/items/[id]/move/designer.test.ts:50, which got 500 where 200 was expected. Load average was 20 on 24 cores, with S-1046's go test and the integration tier running in parallel. Each run fails different tests, always with a built-flai route answering 500. `flai test flaiover` alone passed the whole tier on the same tree.

## Remediation
Closed 2026-12-29T23:12:41Z: The same cause as I-0543, as its second instance found, fixed by S-1079: the tests' runs were recorded in a serve folder other processes shared, and flai's processes took no turns at its requests.json. S-1079's T-4626 ran writes.test.ts, save.test.ts, and designer.test.ts four times at once, twice, and all eight runs passed
