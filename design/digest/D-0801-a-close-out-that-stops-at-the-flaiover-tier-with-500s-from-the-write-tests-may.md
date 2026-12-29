---
id: D-0801
title: A close-out that stops at the flaiover tier with 500s from the write tests may be a torn requests.json, not the story's change
kind: cause
sources: [I-0539, I-0543, TH-1643, TH-1708, TH-1710, S-1038, S-1042, S-1045]
topics: [flaiover, flai, testing, code]
paths: [flai/internal/serve/serve.go, flaiover/src/lib/server/writes.test.ts, flaiover/src/routes/api/docs/file/save.test.ts]
date: 2026-12-28
status: active
absorbed_by: ""
asked_again: [TH-1708, TH-1710]
cited: [S-1071, TH-1708, TH-1710]
---

# D-0801 A close-out that stops at the flaiover tier with 500s from the write tests may be a torn requests.json, not the story's change

flaiover's write tests run the built flai, which records its writes in a serve folder that is not the test's own. Many test processes write `requests.json` through one fixed temporary name, so the file can end with bytes after its JSON. flai then refuses every write with "the run could not be recorded before acting", or says the file "is not the records flai serve wrote", and the tests get 500. It stopped close-outs of S-1038, S-1042, and S-1045. I-0539 and I-0543 hold the cause and were open on 2026-12-29.

Which file is torn decides who repairs it:

- **`.flai-cache/serve/requests.json` in the main checkout.** S-1038 and S-1042 backed it up to their worktree's `bin/`, cut it to its valid JSON prefix, and closed out again. The file may read as valid once the run is over.
- **`~/.flai/serve/requests.json`, the operator's.** An agent may not change it. S-1045 asked on TH-1643, for the operator alone. The operator repaired it, and the close-out then passed. While it is torn, the dashboard's buttons are expected to fail too.

So an agent whose close-out stops there reads both files before it looks for a fault in its own diff, and bumps I-0539 or I-0543 with what it found.

S-1071 and S-1075 met the operator's file torn again on 2026-12-29, with 7 stray bytes after its JSON, and asked on TH-1708 and TH-1710. The orchestrator found all 34 of its records keyed to `/tmp/flaiover-…` test folders and none to a real project, so it recommended removing the file, as flai's own refusal says to. The operator, alex, confirmed that on TH-1708 at 2026-12-29T17:25:55Z:

```bash
rm ~/.flai/serve/requests.json
```

flai makes the file again at its next write. The one repair served both stories, and neither branch needed a change. S-1079, made from I-0539, and S-1080, made from I-0543, take up the cause.

Sources: I-0539, I-0543, TH-1643, TH-1708, TH-1710, S-1038, S-1042, S-1045.
