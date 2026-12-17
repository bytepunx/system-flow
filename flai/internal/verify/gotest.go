package verify

import (
	"cmp"
	"encoding/json"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// goEvent is the part of a go test -json event read here.
type goEvent struct {
	ImportPath  string
	Action      string
	Package     string
	Test        string
	Output      string
	FailedBuild string
}

var (
	// compileLine is a compiler's or vet's file:line[:col]: message.
	compileLine = regexp.MustCompile(`^(\S+\.go):(\d+)(?::\d+)?: (.+)$`)
	// testLine is a test's failure, file.go:line: message, indented.
	testLine = regexp.MustCompile(`^(\s*)([^\s:]+\.go):(\d+): ?(.*)$`)
	// frameLine is a stack frame's /path/file.go:line +0x...
	frameLine = regexp.MustCompile(`^(\S+\.go):(\d+)(?: \+0x[0-9a-f]+)?$`)
)

// goTest gathers go test -json events into findings, in the order the
// failures happened.
type goTest struct {
	e       env
	module  string
	got     []Finding
	built   map[string]bool     // packages with a build finding
	output  map[string][]string // a test's or a package's output lines
	all     map[string][]string // a package's output lines, its tests' included, in order
	failed  map[string][]string // each package's failed tests
	running map[string][]string // each package's tests started and not yet ended or paused, in order
	current string              // the package whose build output is being read
	last    int                 // the build finding a continuation line adds to, or -1
}

// parseGoTest is a finding for each failure of each test go test -json
// reports failed, by the failure's file and line, for each package that failed to
// build, by its compiler errors, and for each package that failed with no
// test failing.
func parseGoTest(stdout, stderr string, e env) []Finding {
	g := &goTest{
		e: e, module: modulePath(e), built: map[string]bool{},
		output: map[string][]string{}, all: map[string][]string{}, failed: map[string][]string{},
		running: map[string][]string{}, last: -1,
	}
	if !strings.Contains(stdout, `"Action":"build-output"`) {
		// a go before build output came as events printed it on stderr
		for _, line := range strings.Split(stderr, "\n") {
			g.buildOutput("", line)
		}
	}
	for _, line := range strings.Split(stdout, "\n") {
		var ev goEvent
		if !strings.HasPrefix(line, "{") || json.Unmarshal([]byte(line), &ev) != nil {
			continue
		}
		g.event(ev)
	}
	return g.got
}

// event takes one event in.
func (g *goTest) event(ev goEvent) {
	key := ev.Package + "\x00" + ev.Test
	switch ev.Action {
	case "build-output":
		g.buildOutput(ev.ImportPath, ev.Output)
	case "output":
		line := strings.TrimRight(ev.Output, "\n")
		g.output[key] = append(g.output[key], line)
		g.all[ev.Package] = append(g.all[ev.Package], line)
	case "run", "cont":
		if ev.Test != "" && !slices.Contains(g.running[ev.Package], ev.Test) {
			g.running[ev.Package] = append(g.running[ev.Package], ev.Test)
		}
	case "pause", "pass", "skip":
		g.stopped(ev.Package, ev.Test)
	case "fail":
		switch {
		case ev.Test != "":
			g.stopped(ev.Package, ev.Test)
			g.testFailed(ev.Package, ev.Test, g.output[key])
		case ev.FailedBuild != "" || buildFailed(g.output[key]):
			if pkg := cmp.Or(ev.FailedBuild, ev.Package); !g.built[bare(pkg)] {
				dir, _ := g.packageDir(pkg)
				g.got = append(g.got, Finding{Name: "build", Path: dir, Message: packageMessage(g.output[key])})
			}
		case len(g.failed[ev.Package]) == 0:
			if running := g.timedOut(ev.Package); len(running) > 0 {
				g.got = append(g.got, running...)
				break
			}
			if running := g.crashed(ev.Package); len(running) > 0 {
				g.got = append(g.got, running...)
				break
			}
			dir, _ := g.packageDir(ev.Package)
			msg := cmp.Or(packageMessage(g.all[ev.Package]), "the test binary failed with no output")
			g.got = append(g.got, Finding{Name: ev.Package, Path: dir, Message: msg})
		}
	}
}

// stopped takes a test out of its package's running tests.
func (g *goTest) stopped(pkg, test string) {
	if i := slices.Index(g.running[pkg], test); i >= 0 {
		g.running[pkg] = slices.Delete(g.running[pkg], i, i+1)
	}
}

// crashed is a finding for each test still running when the package's test
// binary died, as when a goroutine panics, the runtime throws a fatal error,
// or a test calls os.Exit; none when no test was running. go test -json
// writes the crash as output of the running test and sends that test no
// fail, so only the package fails (I-0365). A test whose subtest is running
// is left to the subtest. Each is placed by its own function's frame in the
// crash's stacks, else by their first frame below the root, else at the
// package's directory.
func (g *goTest) crashed(pkg string) []Finding {
	tests := g.running[pkg]
	lines := g.all[pkg]
	start, msg := crashLine(lines)
	if start < 0 {
		start, msg = 0, "the test binary exited before the test ended"
	}
	dir, _ := g.packageDir(pkg)
	var out []Finding
	for _, t := range tests {
		if slices.ContainsFunc(tests, func(o string) bool { return strings.HasPrefix(o, t+"/") }) {
			continue
		}
		f := Finding{Name: t, Path: dir, Message: msg}
		if loc, line := g.testFrame(bare(pkg), t, lines[start:]); loc != "" {
			f.Path, f.Line = loc, line
		} else if loc, line := g.frame(lines[start:]); loc != "" {
			f.Path, f.Line = loc, line
		}
		out = append(out, f)
	}
	return out
}

// crashLine is the index and text of the first panic or fatal error in
// lines, -1 when they hold none.
func crashLine(lines []string) (int, string) {
	for i, l := range lines {
		if t := strings.TrimSpace(l); strings.HasPrefix(t, "panic: ") || strings.HasPrefix(t, "fatal error: ") {
			return i, t
		}
	}
	return -1, ""
}

// runningLine is a test the timeout panic's "running tests:" list names,
// and how long it had run.
var runningLine = regexp.MustCompile(`^(\S+) \(([^)]+)\)$`)

// timedOut is a finding for each test still running when the package's
// timeout panicked, none when its output holds no timeout panic. go test
// -json writes the panic as output of whichever test was running and sends
// that test no fail, so only the package fails (I-0227). A test whose
// subtest is running is left to the subtest, as testFailed leaves it. Each
// is placed by its own function's frame in the panic's stacks when they
// hold one, else at the package's directory.
func (g *goTest) timedOut(pkg string) []Finding {
	lines := g.all[pkg]
	start := -1
	var panicked string
	for i, l := range lines {
		if t, ok := strings.CutPrefix(strings.TrimSpace(l), "panic: "); ok && strings.HasPrefix(t, "test timed out after ") {
			start, panicked = i, t
			break
		}
	}
	if start < 0 || start+1 >= len(lines) || strings.TrimSpace(lines[start+1]) != "running tests:" {
		return nil
	}
	type test struct{ name, ran string }
	var tests []test
	for _, l := range lines[start+2:] {
		m := runningLine.FindStringSubmatch(strings.TrimSpace(l))
		if m == nil {
			break
		}
		tests = append(tests, test{m[1], m[2]})
	}
	dir, _ := g.packageDir(pkg)
	var out []Finding
	for i, t := range tests {
		if i+1 < len(tests) && strings.HasPrefix(tests[i+1].name, t.name+"/") {
			continue
		}
		f := Finding{Name: t.name, Path: dir, Message: panicked + "; " + t.name + " had run " + t.ran}
		if loc, line := g.testFrame(bare(pkg), t.name, lines[start:]); loc != "" {
			f.Path, f.Line = loc, line
		}
		out = append(out, f)
	}
	return out
}

// testFrame is where the stacks in lines show the test's own function, a
// subtest's being its top-level test's first closure, and its line; "" when
// they show none below the root.
func (g *goTest) testFrame(pkg, test string, lines []string) (string, int) {
	top, _, sub := strings.Cut(test, "/")
	fn := pkg + "." + top + "("
	if sub {
		fn = pkg + "." + top + ".func"
	}
	for i, l := range lines {
		if !strings.HasPrefix(strings.TrimSpace(l), fn) || i+1 >= len(lines) {
			continue
		}
		if m := frameLine.FindStringSubmatch(strings.TrimSpace(lines[i+1])); m != nil {
			if p := g.e.rel(m[1]); !path.IsAbs(p) {
				n, _ := strconv.Atoi(m[2])
				return p, n
			}
		}
	}
	return "", 0
}

// buildOutput takes a line the build printed in: a file:line: message is a
// finding, and an indented line after one adds to its message.
func (g *goTest) buildOutput(importPath, line string) {
	line = strings.TrimRight(line, "\n")
	if pkg, ok := strings.CutPrefix(line, "# "); ok {
		g.current = bare(pkg)
		return
	}
	if importPath == "" {
		importPath = g.current
	}
	if strings.HasPrefix(line, "\t") && g.last >= 0 {
		f := &g.got[g.last]
		if strings.Count(f.Message, "\n")+1 < messageLines {
			f.Message += "\n" + strings.TrimSpace(line)
		}
		return
	}
	m := compileLine.FindStringSubmatch(strings.TrimSpace(line))
	if m == nil {
		g.last = -1
		return
	}
	n, _ := strconv.Atoi(m[2])
	g.got = append(g.got, Finding{Name: "build", Path: g.e.rel(m[1]), Line: n, Message: m[3]})
	g.last = len(g.got) - 1
	if importPath != "" {
		g.built[bare(importPath)] = true
	}
}

// buildFailed reports whether a package's output says its build failed.
func buildFailed(lines []string) bool {
	for _, l := range lines {
		if strings.Contains(l, "[build failed]") {
			return true
		}
	}
	return false
}

// testFailed takes a failed test in, unless one of its subtests failed and
// so already speaks for it: a finding for each failure the test printed, so
// that a table test's wrong rows show at once (I-0497), else one for its
// panic or its output.
func (g *goTest) testFailed(pkg, test string, lines []string) {
	g.last = -1
	for _, t := range g.failed[pkg] {
		if strings.HasPrefix(t, test+"/") {
			g.failed[pkg] = append(g.failed[pkg], test)
			return
		}
	}
	g.failed[pkg] = append(g.failed[pkg], test)
	dir, known := g.packageDir(pkg)
	if failures := g.failures(test, dir, known, lines); len(failures) > 0 {
		g.got = append(g.got, failures...)
		return
	}
	f := Finding{Name: test, Path: dir}
	if p := panicLine(lines); p != "" {
		f.Message = p
		if loc, line := g.frame(lines); loc != "" {
			f.Path, f.Line = loc, line
		}
	} else {
		f.Message = packageMessage(lines)
	}
	g.got = append(g.got, f)
}

// failures is a finding for each file.go:line: failure in a test's output, by
// its file and line, with the lines indented under it as the rest of its
// message; a deeper file.go:line: among those lines stays part of it.
func (g *goTest) failures(test, dir string, known bool, lines []string) []Finding {
	var out []Finding
	for i := 0; i < len(lines); i++ {
		m := testLine.FindStringSubmatch(lines[i])
		if m == nil {
			continue
		}
		f := Finding{Name: test, Path: dir}
		f.Line, _ = strconv.Atoi(m[3])
		switch file := path.Join(dir, m[2]); {
		case !known:
			f.Path = m[2]
		case g.exists(file):
			f.Path = file
		default:
			// not the package's own file, as testing.go is when the race
			// detector fails a test: the stack, if any, says where
			f.Path, f.Line = g.frame(lines)
			if f.Path == "" {
				f.Path = dir
			}
		}
		more := continuation(lines[i+1:], len(m[1]))
		f.Message = clip(strings.Join(append([]string{m[4]}, more...), "\n"))
		out = append(out, f)
		i += len(more)
	}
	return out
}

// exists reports whether the checkout holds the root-relative file.
func (g *goTest) exists(file string) bool {
	_, err := fs.Stat(g.e.fsys, file)
	return err == nil
}

// frame is the first stack frame in lines that lies below the root, and its
// line.
func (g *goTest) frame(lines []string) (string, int) {
	for _, l := range lines {
		m := frameLine.FindStringSubmatch(strings.TrimSpace(l))
		if m == nil {
			continue
		}
		if p := g.e.rel(m[1]); !path.IsAbs(p) {
			n, _ := strconv.Atoi(m[2])
			return p, n
		}
	}
	return "", 0
}

// packageDir is the directory, relative to the root, of the package with
// the import path, and whether the module's go.mod says it.
func (g *goTest) packageDir(importPath string) (string, bool) {
	p := bare(importPath)
	switch {
	case g.module == "":
		return "", false
	case p == g.module:
		return g.e.dir, true
	}
	if rest, ok := strings.CutPrefix(p, g.module+"/"); ok {
		return path.Join(g.e.dir, rest), true
	}
	return "", false
}

// modulePath is the module the go.mod in the tier's Dir declares, "" when
// there is none.
func modulePath(e env) string {
	data, err := fs.ReadFile(e.fsys, path.Join(e.dir, "go.mod"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		if f := strings.Fields(line); len(f) >= 2 && f[0] == "module" {
			return strings.Trim(f[1], `"`)
		}
	}
	return ""
}

// bare is an import path without the test variant go names after it, as
// in "x/y [x/y.test]".
func bare(importPath string) string {
	p, _, _ := strings.Cut(importPath, " ")
	return p
}

// continuation are the lines after a failure's first that go on with its
// message: those indented further than it, up to the next of go test's own.
func continuation(lines []string, indent int) []string {
	var out []string
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if t == "" || len(l)-len(strings.TrimLeft(l, " \t")) <= indent || framing(t) {
			break
		}
		out = append(out, t)
	}
	return out
}

// panicLine is the panic a test's output reports, "" when it reports none.
func panicLine(lines []string) string {
	for _, l := range lines {
		if t := strings.TrimSpace(l); strings.HasPrefix(t, "panic: ") {
			return t
		}
	}
	return ""
}

// packageMessage is a test's or a package's output without go test's own
// lines, its last few.
func packageMessage(lines []string) string {
	var keep []string
	for _, l := range lines {
		if t := strings.TrimSpace(l); t != "" && !framing(t) && t != "FAIL" && t != "PASS" && !strings.HasPrefix(t, "FAIL\t") {
			keep = append(keep, t)
		}
	}
	return lastLines(strings.Join(keep, "\n"), messageLines)
}

// framing reports whether a trimmed line is go test's own, not the test's.
func framing(t string) bool {
	for _, p := range []string{"=== RUN", "=== PAUSE", "=== CONT", "=== NAME", "--- FAIL", "--- PASS", "--- SKIP"} {
		if strings.HasPrefix(t, p) {
			return true
		}
	}
	return false
}
