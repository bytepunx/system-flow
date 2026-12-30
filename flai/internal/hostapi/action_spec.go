package hostapi

import (
	"context"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/execx"
)

// gitFor is the git a table's writes run, timed on the request's ctx.
type gitFor = func(ctx context.Context) execx.Runner

// writeTable makes one table of host API methods, by name, whose writes are
// stamped at now and read git with git, for a table that needs either.
type writeTable func(now func() time.Time, git gitFor) map[string]spec

// registeredWrites are the tables registerWrites was given, in the order Go
// initialised their files in, which nothing may rest on.
var registeredWrites []writeTable

// registerWrites adds a table to the host API's writes. The file that defines
// a table registers it in an init of its own, beside the table, so that a new
// table changes no line another story's table is on. A new write has a table
// of its own, not an entry in one that is there (ADR-0422).
func registerWrites(table writeTable) {
	registeredWrites = append(registeredWrites, table)
}

// fixedTable is a table that needs neither the time nor git.
func fixedTable(table func() map[string]spec) writeTable {
	return func(func() time.Time, gitFor) map[string]spec { return table() }
}

// writeTables are the registered spec tables, which writeMethods turns into
// the host API's writes, so that an action's method can be looked up in what
// the dashboard may call (ADR-0402 § 1). No method is in two of them, which a
// test holds, so their order says nothing.
func writeTables(now func() time.Time, git gitFor) []map[string]spec {
	tables := make([]map[string]spec, len(registeredWrites))
	for i, table := range registeredWrites {
		tables[i] = table(now, git)
	}
	return tables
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
