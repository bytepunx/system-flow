package hostapi

import (
	"context"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/execx"
)

// writeTables are the spec tables writeMethods turns into the host API's
// writes, in its order, so that an action's method can be looked up in what
// the dashboard may call (ADR-0402 § 1). A test holds the two lists together.
func writeTables(now func() time.Time, git func(ctx context.Context) execx.Runner) []map[string]spec {
	return []map[string]spec{
		specs(), componentSpecs(), klusterSpecs(), imageSpecs(), logSpecs(), formulaSpecs(), budgetSpecs(),
		assistantSpecs(now), queueSpecs(now, git), upgradeSpecs(git),
		checksStateSpecs(), usageSpecs(), forgePushSpecs(), designSpecs(),
	}
}

// writeSpec is the spec of method when it is a write the dashboard may call,
// one that changes something and so takes a request_id; a read, or a method
// no table holds, is not.
func writeSpec(method string) (spec, bool) {
	for _, table := range writeTables(time.Now, systemGit) {
		if sp, ok := table[method]; ok {
			return sp, !sp.reads
		}
	}
	return spec{}, false
}

// writeAction is the host action a write method needs, as its spec names it,
// "" for one no host action gates, and false when method is not such a write.
// A spec whose host action depends on the call (actionOf, needs) or on every
// project (hostwide) gives its static action here: the host API serves that
// with an action, and the method's own call judges the rest when it runs.
func writeAction(method string) (string, bool) {
	sp, ok := writeSpec(method)
	if !ok {
		return "", false
	}
	return sp.action, true
}
