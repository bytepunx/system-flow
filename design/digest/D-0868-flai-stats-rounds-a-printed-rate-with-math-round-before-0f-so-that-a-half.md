---
id: D-0868
title: "flai stats rounds a printed rate with math.Round before %.0f, so that a half percent rounds up as Math.round does on the dashboard, since Go's %.0f alone rounds an exact half to even and the two would show different figures"
kind: decision
sources: [S-1143]
topics: [metrics, flai, cli, go, flaiover, dashboard, code]
paths: [flai/cmd/stats.go, flaiover/src/lib/strategic.ts]
date: 2027-01-02
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0868 flai stats rounds a printed rate with math.Round before %.0f, so that a half percent rounds up as Math.round does on the dashboard, since Go's %.0f alone rounds an exact half to even and the two would show different figures

S-1143 prints the overrule rate of each class of decision in `flai stats` and draws it on the dashboard's Overrule Rate chart. From its Decisions (`wip/archive/agents/S-1143.md`):

> flai stats rounds a half percent up, as the dashboard does, so that both show the same rate.

`printOverrules` in `flai/cmd/stats.go` formats `math.Round(rate * 100)` with `%.0f`, and `overruleRows` in `flaiover/src/lib/strategic.ts` uses `Math.round`. One overruled of eight, 12.5%, is then 13% in both. `%.0f` alone would print 12%. `TestPrintOverrulesRoundsTheRate` holds it.

The other whole percents in `flai/cmd/stats.go`, such as the cancelled share, the flow efficiency, and the turn shares, still use `%.0f` alone. `design/system/metrics.md` says that the rate is printed in whole percent, and not how a half rounds.

Source: S-1143.
