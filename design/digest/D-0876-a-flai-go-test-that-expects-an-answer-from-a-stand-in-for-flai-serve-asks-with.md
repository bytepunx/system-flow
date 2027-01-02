---
id: D-0876
title: A flai Go test that expects an answer from a stand-in for flai serve asks with a wait of 30 seconds, and only a test where nobody takes the request uses the 50 ms one, since a loaded host runs the stand-in late
kind: cause
sources: [S-1152, I-0632, T-4993]
topics: [testing, flai, go, code]
paths: [flai/internal/kluster/request_test.go, flai/internal/closeout/closeout_test.go]
date: 2027-01-02
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0876 A flai Go test that expects an answer from a stand-in for flai serve asks with a wait of 30 seconds, and only a test where nobody takes the request uses the 50 ms one, since a loaded host runs the stand-in late

`TestAskAsksForAChecksRun` in `flai/internal/kluster` failed in a race run beside the integration suite, with the load average above 15 (I-0632). The package was not at fault. The test shared one wait, `quick`, with the tests where nobody takes the request. That wait gives flai serve 50 ms to take a request, and on the loaded host the goroutine that stands in for flai serve ran later than that, so the request was withdrawn. In use, flai serve has 10 seconds.

S-1152 split the wait in two, in both `flai/internal/kluster/request_test.go` and `flai/internal/closeout/closeout_test.go`. From its Decisions (`wip/archive/agents/S-1152.md`):

```text
The tests that expect an answer ask with a wait of their own, `patient`, of 30
seconds, and `quick` stays at 50ms for the tests where nobody takes the
request, because those wait it out and two of them compare an error that names
50ms.
```

The long wait costs nothing on a fast host, since the answer comes within a few polls. A new test in either package picks its wait by the outcome it expects: `patient` for an answer, `quick` for none.

The fix is held without loading the host. `TestAskIsAnsweredByAFlaiServeThatLooksLate`, in each package, has a stand-in that first looks after 200 ms, which failed every time with the old wait.

D-0844 says how such a stand-in ends with its test, and D-0869 and D-0835 hold the like rule for flaiover's tests.

Sources: S-1152 (`wip/archive/agents/S-1152.md`, Decisions); I-0632 (Remediation); T-4993.
