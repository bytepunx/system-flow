---
id: I-0544
title: flaiover's whole-suite close-out fails at random in save.test.ts with 500 where 422 is expected, and passes on the same commit when run again
class: defect
status: open
count: 1
cost: 12m
first_reported: 2026-12-25T02:15:30Z
last_reported: 2026-12-25T02:15:30Z
updated: 2026-12-25T02:15:30Z
---

# I-0544 flaiover's whole-suite close-out fails at random in save.test.ts with 500 where 422 is expected, and passes on the same commit when run again

## Description
flaiover's whole-suite close-out fails at random in save.test.ts with 500 where 422 is expected, and passes on the same commit when run again

## Instances

### 2026-12-25T02:15:30Z
Story: S-1045.
S-1045's close-out (job S-1045-20261225T020311Z, commit ca47031) stopped at the flaiover tier with 11 failures in 2 test files. The only finding it kept was src/routes/api/docs/file/save.test.ts:221, which got status 500 where 422 was expected. The close-out log keeps only the last failure, so the second failing file is not known. S-1046's jobs and four review lanes were running on the host at the same time. Run alone with the MCP test tool, save.test.ts and the design page test passed. `flai test flaiover` on the same commit passed the whole tier in 4m49s. Possibly the same load-dependent cause as I-0543.

## Remediation
