---
id: I-0539
title: flaiover's write tests tear the main checkout's .flai-cache/serve/requests.json through its shared temp file
class: defect
status: open
count: 1
cost: 15m
first_reported: 2026-12-24T18:26:20Z
last_reported: 2026-12-24T18:26:20Z
updated: 2026-12-24T18:26:20Z
---

# I-0539 flaiover's write tests tear the main checkout's .flai-cache/serve/requests.json through its shared temp file

## Description
flaiover's write tests tear the main checkout's .flai-cache/serve/requests.json through its shared temp file

## Instances

### 2026-12-24T18:26:20Z
Story: S-1038.
vitest in S-1038 failed in lib/server/writes.test.ts, routes/api/docs/file/save.test.ts, and routes/api/items/[id]/move/designer.test.ts: '.flai-cache/serve/requests.json is not the records flai serve wrote (invalid character '0' after top-level value)'. The file held 55 valid records and then 83 bytes of a torn tail, 'S-0004 cannot go from in-progress to done' twice, which is a temp project's story from writes.test.ts. So the write tests' flai records their detached writes in the main checkout's serve folder, not in the temp project's. Dir.write (flai/internal/serve/serve.go:154) writes every update to the one fixed path requests.json.tmp and renames it, under requestsMu, which locks only within one process; two flai processes, such as parallel vitest workers, interleave on the temp file. That also blocks every write by flai serve until the file is repaired. Fixes: a unique temp file per write (os.CreateTemp in the folder) plus a cross-process lock, and the tests pointing flai at a serve folder of their own. Worked around by backing the file up to bin/S-1038/ and cutting it to its valid JSON prefix.

## Remediation
