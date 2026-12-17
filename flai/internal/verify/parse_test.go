package verify

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// The fixtures under testdata are the tools' own output for a small failing
// module, recorded with its temporary folder renamed /home/dev/proj/fx:
// go test -json ./..., golangci-lint run --output.json.path stdout, and
// gofmt -l ., each run in fx. vitest.txt follows vitest 4's JSON reporter
// for a project at /home/dev/proj/flaiover.
const fixtureRoot = "/home/dev/proj"

func fixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func fixtureFS() fstest.MapFS {
	return fstest.MapFS{
		"fx/go.mod":            {Data: []byte("module example.com/fx\n\ngo 1.26\n")},
		"fx/calc/calc_test.go": {},
		"fx/boom/boom_test.go": {},
	}
}

func TestEachFormatTurnsAFailingOutputIntoFindings(t *testing.T) {
	cases := []struct {
		format, dir, fixture string
		want                 []Finding
	}{
		{FormatGoTestJSON, "fx", "go-test.json", []Finding{
			{Name: "build", Path: "fx/broken/broken.go", Line: 4, Message: "undefined: undefinedThing"},
			{Name: "TestAdd", Path: "fx/calc/calc_test.go", Line: 7, Message: "Add(2, 3) = -1, want 5\nthe sum is wrong\nfor small numbers"},
			{Name: "TestTable/case", Path: "fx/calc/calc_test.go", Line: 15, Message: "Add(1, 1) = 0, want 2"},
			{Name: "TestPanics", Path: "fx/boom/boom_test.go", Line: 7, Message: "panic: assignment to entry in nil map [recovered, repanicked]"},
		}},
		{FormatGolangciJSON, "fx", "golangci.json", []Finding{
			{Name: "errcheck", Path: "fx/lint/lint.go", Line: 7, Message: "Error return value of `os.Remove` is not checked"},
			{Name: "errcheck", Path: "fx/lint/more.go", Line: 7, Message: "Error return value of `os.WriteFile` is not checked"},
			{Name: "ineffassign", Path: "fx/lint/lint.go", Line: 12, Message: "ineffectual assignment to x"},
			{Name: "ineffassign", Path: "fx/lint/more.go", Line: 9, Message: "ineffectual assignment to s"},
		}},
		{FormatGofmtList, "fx", "gofmt.txt", []Finding{
			{Name: "gofmt", Path: "fx/lint/lint.go", Message: "not gofmt-formatted"},
			{Name: "gofmt", Path: "fx/pass/ugly.go", Message: "not gofmt-formatted"},
		}},
		{FormatVitestJSON, "flaiover", "vitest.txt", []Finding{
			{Name: "sum adds small numbers", Path: "flaiover/src/lib/sum.test.ts", Line: 5, Message: "AssertionError: expected 5 to be 4 // Object.is equality"},
			{Name: "sum negative subtracts", Path: "flaiover/src/lib/sum.test.ts", Line: 13, Message: "AssertionError: expected -1 to deeply equal 1"},
			{Name: "suite", Path: "flaiover/src/lib/broken.test.ts", Message: `Failed to resolve import "./missing" from "src/lib/broken.test.ts". Does the file exist?`},
		}},
	}
	for _, c := range cases {
		t.Run(c.format, func(t *testing.T) {
			out := fixture(t, c.fixture)
			tier := Tier{Name: c.format, Dir: c.dir, Format: c.format}
			got := parse(tier, output{stdout: out, combined: out, exit: 1}, env{root: fixtureRoot, dir: c.dir, fsys: fixtureFS()})
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("findings\n%s\nwant\n%s", show(got), show(c.want))
			}

			// through a run, capped at two with the rest counted
			proc := &fakeProc{steps: map[string]step{"tool": {stdout: out, exit: 1}}}
			res, err := Run(context.Background(), fixtureRoot, []Selected{{Tier: tier, Argv: []string{"tool"}}},
				RunOptions{Max: 2, FS: fixtureFS(), Proc: proc})
			if err != nil || res.Passed || len(res.Tiers) != 1 {
				t.Fatalf("run %+v, %v", res, err)
			}
			tr := res.Tiers[0]
			if !reflect.DeepEqual(tr.Findings, c.want[:2]) || tr.Omitted != len(c.want)-2 {
				t.Errorf("capped findings %s, omitted %d; want the first two and %d", show(tr.Findings), tr.Omitted, len(c.want)-2)
			}
		})
	}
}

func TestPlainIsTheLastLinesAndTheExitStatus(t *testing.T) {
	var lines []string
	for i := 1; i <= 30; i++ {
		lines = append(lines, fmt.Sprintf("line %d", i))
	}
	got := parse(Tier{Name: "smoke"}, output{combined: strings.Join(lines, "\n") + "\n\n", exit: 2}, env{})
	want := []Finding{{Name: "smoke", Message: strings.Join(lines[10:], "\n") + "\nexit status 2"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s", show(got))
	}

	got = parse(Tier{Name: "gofmt", Dir: "fx", Format: FormatGofmtList},
		output{stdout: "a.go\n", stderr: "b.go:3:1: expected declaration, found x\n", exit: 2}, env{dir: "fx"})
	want = []Finding{
		{Name: "gofmt", Path: "fx/b.go", Line: 3, Message: "expected declaration, found x"},
		{Name: "gofmt", Path: "fx/a.go", Message: "not gofmt-formatted"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("gofmt that cannot parse a file: %s", show(got))
	}

	got = parse(Tier{Name: "lint", Format: FormatGolangciJSON}, output{err: errors.New(`exec: "golangci-lint": executable file not found in $PATH`)}, env{})
	if len(got) != 1 || got[0].Message != `exec: "golangci-lint": executable file not found in $PATH` {
		t.Errorf("a tier that cannot start: %s", show(got))
	}
}

func TestPlainNamesTheFailuresAheadOfItsLastLines(t *testing.T) {
	fails := []string{
		"--- FAIL: TestX (0.00s)",
		"    x_test.go:7: Add(2, 3) = -1, want 5",
		"        the sum is wrong",
	}
	pkg := "FAIL\texample.com/pkg\t0.01s"
	lines := slices.Concat([]string{"ok  \texample.com/a\t0.01s"}, fails, []string{"FAIL", pkg})
	for i := range 25 {
		lines = append(lines, fmt.Sprintf("ok  \texample.com/p%d\t0.01s", i))
	}
	lines = append(lines, "FAIL")
	got := parse(Tier{Name: "test"}, output{combined: strings.Join(lines, "\n") + "\n", exit: 1}, env{})
	kept := slices.Concat(fails, []string{pkg}, lines[len(lines)-plainLines:])
	want := []Finding{{Name: "test", Message: strings.Join(kept, "\n") + "\nexit status 1"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("a failing package ahead of the last lines: %s", show(got))
	}

	short := strings.Join(fails, "\n") + "\n" + pkg
	got = parse(Tier{Name: "test"}, output{combined: short, exit: 1}, env{})
	if want := short + "\nexit status 1"; len(got) != 1 || got[0].Message != want {
		t.Errorf("failures within the last lines are not repeated: %s", show(got))
	}

	var many []string
	for i := range failLines + 5 {
		many = append(many, fmt.Sprintf("--- FAIL: Test%d (0.00s)", i))
	}
	got = parse(Tier{Name: "test"}, output{combined: strings.Join(many, "\n") + strings.Repeat("\nok", plainLines), exit: 1}, env{})
	want = []Finding{{Name: "test", Message: strings.Join(many[:failLines], "\n") + "\n… 5 more lines" + strings.Repeat("\nok", plainLines) + "\nexit status 1"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("more failures than are kept: %s", show(got))
	}
}

func TestAFormatThatFindsNothingFallsBackToPlain(t *testing.T) {
	for _, format := range []string{FormatGoTestJSON, FormatVitestJSON, FormatGolangciJSON, FormatGofmtList} {
		stdout := "{not json\n"
		if format == FormatGofmtList {
			stdout = ""
		}
		out := output{stdout: stdout, stderr: "go: cannot find main module\n", combined: "go: cannot find main module\n", exit: 1}
		got := parse(Tier{Name: "t", Format: format}, out, env{fsys: fstest.MapFS{}})
		want := []Finding{{Name: "t", Message: "go: cannot find main module\nexit status 1"}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %s", format, show(got))
		}
	}
}

func TestGoTestReportsAPackageThatFailsWithNoTestFailing(t *testing.T) {
	out := strings.Join([]string{
		`{"Action":"start","Package":"example.com/fx/calc"}`,
		`{"Action":"output","Package":"example.com/fx/calc","Output":"TestMain exited early\n"}`,
		`{"Action":"output","Package":"example.com/fx/calc","Output":"FAIL\texample.com/fx/calc\t0.01s\n"}`,
		`{"Action":"fail","Package":"example.com/fx/calc","Elapsed":0.01}`,
	}, "\n")
	got := parseGoTest(out, "", env{dir: "fx", fsys: fixtureFS()})
	want := []Finding{{Name: "example.com/fx/calc", Path: "fx/calc", Message: "TestMain exited early"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s", show(got))
	}
}

// A timed-out run, recorded from go1.26.0 with -timeout 2s, writes its panic
// as output of the running subtest and fails only the package (I-0227).
func TestGoTestNamesEachTestStillRunningWhenTheTimeoutPanics(t *testing.T) {
	got := parseGoTest(fixture(t, "go-test-timeout.json"), "", env{root: fixtureRoot, dir: "fx", fsys: fixtureFS()})
	want := []Finding{
		{Name: "TestSlowProduct/large", Path: "fx/calc/calc_test.go", Line: 18, Message: "test timed out after 2s; TestSlowProduct/large had run 2s"},
		{Name: "TestSlowSum", Path: "fx/calc/calc_test.go", Line: 12, Message: "test timed out after 2s; TestSlowSum had run 2s"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s", show(got))
	}
}

func TestGoTestPlacesATimedOutTestAtItsPackageWhenNoStackShowsIt(t *testing.T) {
	out := strings.Join([]string{
		`{"Action":"output","Package":"example.com/fx/calc","Test":"TestSlow","Output":"panic: test timed out after 10m0s\n"}`,
		`{"Action":"output","Package":"example.com/fx/calc","Test":"TestSlow","Output":"\trunning tests:\n"}`,
		`{"Action":"output","Package":"example.com/fx/calc","Test":"TestSlow","Output":"\t\tTestSlow (9m58s)\n"}`,
		`{"Action":"output","Package":"example.com/fx/calc","Test":"TestSlow","Output":"\n"}`,
		`{"Action":"output","Package":"example.com/fx/calc","Output":"FAIL\texample.com/fx/calc\t600.17s\n"}`,
		`{"Action":"fail","Package":"example.com/fx/calc","Elapsed":600.17}`,
	}, "\n")
	got := parseGoTest(out, "", env{root: fixtureRoot, dir: "fx", fsys: fixtureFS()})
	want := []Finding{{Name: "TestSlow", Path: "fx/calc", Message: "test timed out after 10m0s; TestSlow had run 9m58s"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s", show(got))
	}
}

// A test binary that died mid-test, recorded from go1.26.0 with -p 1: a
// goroutine's panic in a subtest, a fatal error, and an os.Exit(3). go test
// -json writes each crash as output of the running test, sends it no fail,
// and prints no exit status (I-0365).
func TestGoTestNamesTheTestRunningWhenTheTestBinaryCrashes(t *testing.T) {
	got := parseGoTest(fixture(t, "go-test-crash.json"), "", env{root: fixtureRoot, dir: "fx", fsys: fixtureFS()})
	want := []Finding{
		{Name: "TestCrash/inner", Path: "fx/calc/calc_test.go", Line: 11, Message: "panic: boom"},
		{Name: "TestUnlock", Path: "fx/fatal/fatal_test.go", Line: 10, Message: "fatal error: sync: unlock of unlocked mutex"},
		{Name: "TestQuit", Path: "fx/quit", Message: "the test binary exited before the test ended"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s", show(got))
	}
}

// A test that failed more than once, recorded from go1.26.0: a table test
// with three wrong rows at one line, a test with two failures, the second
// quoting a file:line in its message, and a subtest with two. Each failure is
// a finding of its own, so that one run shows every wrong row (I-0497).
func TestGoTestGivesEachFailureOfATestAFindingOfItsOwn(t *testing.T) {
	got := parseGoTest(fixture(t, "go-test-errors.json"), "", env{root: fixtureRoot, dir: "fx", fsys: fixtureFS()})
	want := []Finding{
		{Name: "TestRows", Path: "fx/calc/calc_test.go", Line: 10, Message: "Add(1, 1) = 0, want 2"},
		{Name: "TestRows", Path: "fx/calc/calc_test.go", Line: 10, Message: "Add(2, 3) = -1, want 5"},
		{Name: "TestRows", Path: "fx/calc/calc_test.go", Line: 10, Message: "Add(3, 3) = 0, want 6"},
		{Name: "TestTwoChecks", Path: "fx/calc/calc_test.go", Line: 16, Message: "first check failed\nthe sum is wrong"},
		{Name: "TestTwoChecks", Path: "fx/calc/calc_test.go", Line: 17, Message: "second check failed\nhelper.go:3: quoted from a log"},
		{Name: "TestTable/case", Path: "fx/calc/calc_test.go", Line: 22, Message: "Add(1, 1) = 0, want 2"},
		{Name: "TestTable/case", Path: "fx/calc/calc_test.go", Line: 23, Message: "Add(2, 2) = 0, want 4"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("findings\n%s\nwant\n%s", show(got), show(want))
	}

	// through a run, capped at five with the other two counted
	tier := Tier{Name: "go-test", Dir: "fx", Format: FormatGoTestJSON}
	proc := &fakeProc{steps: map[string]step{"tool": {stdout: fixture(t, "go-test-errors.json"), exit: 1}}}
	res, err := Run(context.Background(), fixtureRoot, []Selected{{Tier: tier, Argv: []string{"tool"}}},
		RunOptions{Max: 5, FS: fixtureFS(), Proc: proc})
	if err != nil || res.Passed || len(res.Tiers) != 1 {
		t.Fatalf("run %+v, %v", res, err)
	}
	if tr := res.Tiers[0]; !reflect.DeepEqual(tr.Findings, want[:5]) || tr.Omitted != 2 {
		t.Errorf("run findings\n%s\nomitted %d, want the first five and 2", show(tr.Findings), tr.Omitted)
	}
}

func TestGoTestReadsAPackageWholeOutputWhenNoTestWasRunning(t *testing.T) {
	out := strings.Join([]string{
		`{"Action":"run","Package":"example.com/fx/calc","Test":"TestAdd"}`,
		`{"Action":"output","Package":"example.com/fx/calc","Test":"TestAdd","Output":"=== RUN   TestAdd\n"}`,
		`{"Action":"output","Package":"example.com/fx/calc","Test":"TestAdd","Output":"--- PASS: TestAdd (0.00s)\n"}`,
		`{"Action":"pass","Package":"example.com/fx/calc","Test":"TestAdd"}`,
		`{"Action":"output","Package":"example.com/fx/calc","Test":"TestAdd","Output":"panic: late\n"}`,
		`{"Action":"output","Package":"example.com/fx/calc","Output":"FAIL\texample.com/fx/calc\t0.01s\n"}`,
		`{"Action":"fail","Package":"example.com/fx/calc"}`,
		`{"Action":"output","Package":"example.com/fx/boom","Output":"FAIL\texample.com/fx/boom\t0.01s\n"}`,
		`{"Action":"fail","Package":"example.com/fx/boom"}`,
	}, "\n")
	got := parseGoTest(out, "", env{root: fixtureRoot, dir: "fx", fsys: fixtureFS()})
	want := []Finding{
		{Name: "example.com/fx/calc", Path: "fx/calc", Message: "panic: late"},
		{Name: "example.com/fx/boom", Path: "fx/boom", Message: "the test binary failed with no output"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s", show(got))
	}
}

func TestGoTestReadsBuildErrorsFromStderrWhenAnOlderGoPrintsThemThere(t *testing.T) {
	stdout := `{"Action":"output","Package":"example.com/fx/broken","Output":"FAIL\texample.com/fx/broken [build failed]\n"}
{"Action":"fail","Package":"example.com/fx/broken"}`
	stderr := "# example.com/fx/broken\nbroken/broken.go:4:27: cannot use x (variable of type int) as string value\n\thave int\n"
	got := parseGoTest(stdout, stderr, env{dir: "fx", fsys: fixtureFS()})
	want := []Finding{{Name: "build", Path: "fx/broken/broken.go", Line: 4, Message: "cannot use x (variable of type int) as string value\nhave int"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s", show(got))
	}
}

func TestGoTestPlacesARaceByItsStackNotByTesting(t *testing.T) {
	out := strings.Join([]string{
		`{"Action":"output","Package":"example.com/fx/calc","Test":"TestAdd","Output":"==================\n"}`,
		`{"Action":"output","Package":"example.com/fx/calc","Test":"TestAdd","Output":"WARNING: DATA RACE\n"}`,
		`{"Action":"output","Package":"example.com/fx/calc","Test":"TestAdd","Output":"  example.com/fx/calc.TestAdd.func1()\n"}`,
		`{"Action":"output","Package":"example.com/fx/calc","Test":"TestAdd","Output":"      /home/dev/proj/fx/calc/calc_test.go:12 +0x44\n"}`,
		`{"Action":"output","Package":"example.com/fx/calc","Test":"TestAdd","Output":"    testing.go:1617: race detected during execution of test\n"}`,
		`{"Action":"fail","Package":"example.com/fx/calc","Test":"TestAdd"}`,
	}, "\n")
	got := parseGoTest(out, "", env{root: fixtureRoot, dir: "fx", fsys: fixtureFS()})
	want := []Finding{{Name: "TestAdd", Path: "fx/calc/calc_test.go", Line: 12, Message: "race detected during execution of test"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s", show(got))
	}
}

func show(fs []Finding) string {
	var b strings.Builder
	for _, f := range fs {
		fmt.Fprintf(&b, "  %#v\n", f)
	}
	return b.String()
}
