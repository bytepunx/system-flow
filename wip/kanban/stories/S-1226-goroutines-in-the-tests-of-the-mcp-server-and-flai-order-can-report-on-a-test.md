---
id: S-1226
type: story
nature: improvement
title: Goroutines in the tests of the MCP server and flai order can report on a test that failed first, which panics the test binary
status: backlog
owner: alex
created: 2027-01-02T09:00:48Z
updated: 2027-01-02T09:00:48Z
transitions: []
tags: []
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
draft: true
---
# S-1226 Goroutines in the tests of the MCP server and flai order can report on a test that failed first, which panics the test binary

## Goal

This story remediates [I-0619](../../../design/issues/I-0619-goroutines-in-the-tests-of-the-mcp-server-and-flai-order-can-report-on-a-test.md), "Goroutines in the tests of the MCP server and flai order can report on a test that failed first, which panics the test binary". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0619 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0619 is closed with `flai issue close I-0619 --reason` saying what fixed it

## Tasks

## Notes
