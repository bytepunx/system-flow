---
id: T-4946
type: task
nature: feature
title: flai's metrics count, for each class, the decisions the delegate made in the window and those the operator overruled
status: done
parent: S-1143
owner: alex
created: 2027-01-01T02:53:18Z
updated: 2027-01-02T06:46:41Z
transitions:
  - to: ready
    at: 2027-01-02T06:36:05Z
    by: agent-S-1143
  - to: in-progress
    at: 2027-01-02T06:36:06Z
    by: agent-S-1143
  - to: done
    at: 2027-01-02T06:46:41Z
    by: agent-S-1143
stream: S-1143
tags: [cli]
touches: [flai/internal/metrics/overrules.go, flai/internal/metrics/overrules_test.go, flai/internal/metrics/metrics.go, flai/internal/metrics/testdata/good.stats.golden.json, flai/internal/metrics/testdata/windows.golden.json, flai/internal/statsread/testdata/good-report.json]
after: [T-4945]
usage:
  source: log
  seconds: 635
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 138
      output: 6964
      cache_read: 756188
      cache_write: 60223
      cost: 0.7046
---
# T-4946 flai's metrics count, for each class, the decisions the delegate made in the window and those the operator overruled

## Work

Compute the section `overrules` of the report, in `flai/internal/metrics/overrules.go`, as the metrics document now defines it. It waits for T-4945, which writes that definition.

- **Where the figures come from.** `Compute` has every thread already (`Options.Threads`), so nothing new is read. Ask the threads package for a thread's decisions, each with the overrule that reversed it. S-1140 exports that reading for the ledger and for this story. Parse no heading and no paragraph here.
- **The classes.** Take the nine, and their order, from the list S-1135 exports in `flai/internal/manifest`. Keep no second list.
- **The window.** A decision counts when its own time is from the window's start to the report's now. An overrule written after the report's now has not happened yet.
- **The result.** All nine classes are always there, each with its counts, and a rate only where it has a decision. The total counts each decision once.
- **The report.** Add the section to `Report` as `overrules`, always present, and run it beside the other sections that need only the inputs, as `digestSection` runs. It is the same whatever `--type` and `--by` say.

The section is in every report, so the three golden files change. Write them again with the tests' own update flags, and check that nothing else in them moved.

## Done when

- Tests count decisions in several classes, some overruled, and find each class's figures, the total, and the nine in the ADR's order.
- Tests cover a decision overruled in a later window: not overruled in a report made before the overrule, overruled in a later report whose window still holds the decision, and counted nowhere, the overrule included, once the window has passed it.
- Tests cover one overruled twice: two overrules of one decision, written by hand, count once; and two decisions on one thread, each overruled, count as two.
- Tests cover a project with no delegate and one with no threads: nine classes with 0 and no rate in the JSON, and the same total.
- Tests cover a decision in two classes, in both and once in the total; a class with decisions and none overruled, whose rate is 0 and present; and the edges of the window on both sides.
- Failure cases are covered: an entry in which the delegate leaves a thread; an entry by `delegate` without the mark; a plain reply by the operator that disagrees; a decision whose class or time cannot be read; and a thread on an archived item, which counts.
- The golden files differ by the new section alone.
- `flai test` passes on the paths.

## Notes
