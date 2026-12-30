---
id: D-0801
title: A close-out that stops at the flaiover tier with 500s from the write tests may be a torn requests.json, not the story's change
kind: cause
sources: [I-0539, I-0543, TH-1643, TH-1708, TH-1710, S-1038, S-1042, S-1045, S-1079, TH-1716, TH-1717, TH-1718, S-1080, S-1071, I-0544]
topics: [flaiover, flai, testing, code]
paths: [flai/internal/serve/serve.go, flai/internal/serve/requests.go, flaiover/src/lib/server/testing.ts, flaiover/src/lib/server/writes.test.ts, flaiover/src/routes/api/docs/file/save.test.ts]
date: 2026-12-28
status: active
absorbed_by: ""
asked_again: [TH-1708, TH-1710, TH-1716, TH-1717, TH-1718]
cited: [S-1071, TH-1708, TH-1710]
---

# D-0801 A close-out that stops at the flaiover tier with 500s from the write tests may be a torn requests.json, not the story's change

S-1079, accepted on 2026-12-29, fixed the cause (I-0539). A close-out can still stop this way in two cases: the story's branch lacks S-1079's fix, or a flai older than S-1079 on the host writes the same file. A file damaged before the fix stays refused until it is removed.

**What went wrong.** flaiover's write tests run the built flai, which recorded its writes in a serve folder that was not the test's own. Many test processes wrote `requests.json` through one fixed temporary name, so the file could end with bytes after its JSON. flai then refuses every write with "the run could not be recorded before acting", or says the file "is not the records flai serve wrote", and the tests get 500. It stopped close-outs of S-1038, S-1042, S-1045, S-1070, S-1071, and S-1075.

**What S-1079 changed.** Loading `flaiover/src/lib/server/testing.ts` gives each test file that runs the built flai a configuration and serve folder of its own. flai's processes take turns at the file by `requests.json.lock`, each write through a temporary file of its own (D-0814).

Which file is torn decides who repairs it:

- **`.flai-cache/serve/requests.json` in the main checkout.** S-1038 and S-1042 backed it up to their worktree's `bin/`, cut it to its valid JSON prefix, and closed out again. The file may read as valid once the run is over.
- **`~/.flai/serve/requests.json`, the operator's.** An agent may not change it. It asks on a thread, for the operator alone. While it is torn, the dashboard's buttons are expected to fail too.

So an agent whose close-out stops there first syncs its branch, so that it has S-1079's fix. It reads both files before it looks for a fault in its own diff. If both parse, the file is not the cause.

**The operator's answer.** S-1045 asked first, on TH-1643, and the operator repaired the file. S-1071 and S-1075 met it torn again on 2026-12-29 and asked on TH-1708 and TH-1710. The orchestrator found all 34 of its records keyed to `/tmp/flaiover-…` test folders, so it recommended removing the file, as flai's own refusal says to. The operator, alex, confirmed that on TH-1708 at 2026-12-29T17:25:55Z:

```bash
rm ~/.flai/serve/requests.json
```

flai makes the file again at its next write. One repair serves every story that waits on it, and no branch needs a change.

It was torn again at 17:34Z the same day, while the close-outs of S-1071 and S-1075 ran the dashboard's tests at once. S-1071, S-1070, and S-1075 asked again on TH-1716, TH-1717, and TH-1718, and the orchestrator gave the same answer. The file parsed again by 18:44Z, and the threads were resolved with no new answer from the operator.

I-0543 and I-0544, the same fault as seen by `writes.test.ts` and `save.test.ts`, were closed on 2026-12-29 by S-1080. It added a test of the symptom to `writes.test.ts`: 64 refused moves, 8 at once, each get the rule's 400 and keep their run record. D-0816 says how it was shown to catch the fault.

Sources: I-0539, I-0543, TH-1643, TH-1708, TH-1710, TH-1716, TH-1717, TH-1718, S-1038, S-1042, S-1045, S-1071, S-1079 (`wip/archive/agents/S-1079.md`), S-1080 (`wip/archive/agents/S-1080.md`), I-0544.
