package hostapi

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/execx"
)

// registerFor registers table for the length of t, which must not be
// parallel: every table the package registers stays registered beside it.
func registerFor(t *testing.T, table writeTable) {
	t.Helper()
	before := slices.Clone(registeredWrites)
	t.Cleanup(func() { registeredWrites = before })
	registerWrites(table)
}

// methodsInTwo are the methods more than one of tables holds, by name.
func methodsInTwo(tables []map[string]spec) []string {
	seen := map[string]int{}
	for _, table := range tables {
		for method := range table {
			seen[method]++
		}
	}
	var twice []string
	for method, n := range seen {
		if n > 1 {
			twice = append(twice, method)
		}
	}
	slices.Sort(twice)
	return twice
}

// A table a file registers is among the writes with no list changed: its
// methods are found by name, and it is made with the time and the git
// writeTables was given.
func TestARegisteredTableIsAmongTheWrites(t *testing.T) {
	at := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	var gotNow time.Time
	var gotGit execx.Runner
	registerFor(t, func(now func() time.Time, git gitFor) map[string]spec {
		gotNow, gotGit = now(), git(context.Background())
		return map[string]spec{
			"made.write": {action: ActionMergeQueue},
			"made.read":  {reads: true},
		}
	})

	want := execx.System{}
	tables := writeTables(func() time.Time { return at }, func(context.Context) execx.Runner { return want })
	if len(tables) != len(registeredWrites) {
		t.Errorf("writeTables makes %d tables of the %d registered", len(tables), len(registeredWrites))
	}
	if !gotNow.Equal(at) {
		t.Errorf("the table was made at %v, not the time writeTables was given, %v", gotNow, at)
	}
	if gotGit != want {
		t.Errorf("the table was made with git %#v, not the one writeTables was given", gotGit)
	}

	if sp, ok := writeSpec("made.write"); !ok || sp.action != ActionMergeQueue {
		t.Errorf("writeSpec(made.write) = %+v, %v: the registered table's write was not found", sp, ok)
	}
	if action, ok := writeAction("made.write"); !ok || action != ActionMergeQueue {
		t.Errorf("writeAction(made.write) = %q, %v, not %q", action, ok, ActionMergeQueue)
	}
	if _, ok := writeSpec("made.read"); ok {
		t.Error("writeSpec takes made.read, a read, for a write")
	}
}

// The order the files register their tables in is no contract, so a method in
// two tables would be taken from either.
func TestNoMethodIsInTwoTables(t *testing.T) {
	for _, method := range methodsInTwo(writeTables(time.Now, systemGit)) {
		t.Errorf("%s is in two of the registered write tables: give it to one", method)
	}
}

func TestAMethodInTwoTablesIsNamed(t *testing.T) {
	registerFor(t, fixedTable(func() map[string]spec {
		return map[string]spec{"queue.add": {}, "made.write": {}}
	}))
	if got := methodsInTwo(writeTables(time.Now, systemGit)); !slices.Equal(got, []string{"queue.add"}) {
		t.Errorf("the methods in two tables are %q, not queue.add alone", got)
	}
}

func TestAMethodNoTableHoldsIsNoWrite(t *testing.T) {
	if sp, ok := writeSpec("made.write"); ok {
		t.Errorf("writeSpec(made.write) = %+v, though no table holds it", sp)
	}
	if action, ok := writeAction("made.write"); ok || action != "" {
		t.Errorf("writeAction(made.write) = %q, %v, though no table holds it", action, ok)
	}
}
