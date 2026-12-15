---
id: D-0635
title: workitem/transition.go's exported AcceptSource, CancelledState, and FirstOfKind duplicate the unexported acceptSource, cancelledState, and firstOfKind S-0739 adds to workitem/flow.go and S-0746's helpers in mcpserver, so once both stories are accepted one set can replace the other
kind: decision
sources: [S-0744, S-0739, S-0746]
topics: [flai, go, code]
paths: [flai/internal/workitem/transition.go, flai/internal/workitem/flow.go, flai/internal/mcpserver]
date: 2026-11-15
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0635 workitem/transition.go's exported AcceptSource, CancelledState, and FirstOfKind duplicate the unexported acceptSource, cancelledState, and firstOfKind S-0739 adds to workitem/flow.go and S-0746's helpers in mcpserver, so once both stories are accepted one set can replace the other
