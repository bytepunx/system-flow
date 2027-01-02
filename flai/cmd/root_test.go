package cmd

import (
	"bytes"
	"encoding/json"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// unknownRuleProject is a project whose board.md names a rule this flai does
// not implement, which opening the project warns of through slog's default.
func unknownRuleProject(t *testing.T) string {
	t.Helper()
	root := tempProject(t)
	data, err := os.ReadFile("../internal/workflow/baseline/board.md")
	if err != nil {
		t.Fatal(err)
	}
	board := strings.Replace(string(data), "rules: [reason-given]", "rules: [reason-given, two-looks]", 1)
	if board == string(data) {
		t.Fatal("the baseline board.md has no rules: [reason-given] to add a rule to")
	}
	path := filepath.Join(root, "design", "workflows", "board.md")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(board), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// keepDefaultLogger puts slog's default logger back when t ends, with the
// log package's output and flags, which slog.SetDefault changes too and does
// not put back. A test that calls it must not call t.Parallel.
func keepDefaultLogger(t *testing.T) {
	t.Helper()
	logger, out, flags := slog.Default(), log.Writer(), log.Flags()
	t.Cleanup(func() {
		slog.SetDefault(logger)
		log.SetOutput(out)
		log.SetFlags(flags)
	})
}

// logEvents are the events of a command's stderr, one JSON object a line.
func logEvents(t *testing.T, stderr string) []map[string]any {
	t.Helper()
	var events []map[string]any
	for line := range strings.Lines(stderr) {
		var e map[string]any
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			t.Fatalf("not an event: %v\n%s", err, line)
		}
		events = append(events, e)
	}
	return events
}

// I-0634: a command a test runs leaves slog's default logger alone, so what a
// package logs through it is never written to a test's own stderr buffer,
// which another test may be reading.
func TestACommandATestRunsLeavesTheDefaultLoggerAlone(t *testing.T) {
	t.Parallel()
	root := unknownRuleProject(t)
	before := slog.Default()
	out, errOut, code := runIn(t, root, "board")
	if code != 0 {
		t.Fatalf("board: %d %s %s", code, out, errOut)
	}
	if slog.Default() != before {
		t.Error("the command set slog's default logger, which every test of the package shares")
	}
	if strings.Contains(errOut, "two-looks") {
		t.Errorf("what workitem logs through the default is on the command's own stderr:\n%s", errOut)
	}
}

// I-0634: a command line that fails before its command runs makes its logger
// in fail, which leaves the default alone too, and logs one fatal event.
func TestACommandLineThatFailsLogsOneFatalEventAndLeavesTheDefaultLoggerAlone(t *testing.T) {
	t.Parallel()
	before := slog.Default()
	_, errOut, code := runCLI(t, "board", "--no-such-flag")
	if code == 0 {
		t.Fatal("an unknown flag passed")
	}
	if slog.Default() != before {
		t.Error("the failed command line set slog's default logger")
	}
	events := logEvents(t, errOut)
	if len(events) != 1 || events[0]["level"] != "FATAL" || events[0]["component"] != "cmd" || !strings.Contains(events[0]["err"].(string), "no-such-flag") {
		t.Errorf("want one fatal event naming the flag, got:\n%s", errOut)
	}
}

// S-0181, I-0634: the app Execute runs makes its logger slog's default, so
// the operator sees on stderr what a package with no logger of its own warns
// of.
func TestTheProcessesAppShowsWhatThePackagesLog(t *testing.T) {
	keepDefaultLogger(t)
	root := tempProject(t)
	if out, errOut, code := runIn(t, root, "epic", "new", "Big thing"); code != 0 {
		t.Fatalf("epic new: %d %s %s", code, out, errOut)
	}
	epics, err := filepath.Glob(filepath.Join(root, "wip", "kanban", "epics", "E-0001-*.md"))
	if err != nil || len(epics) != 1 {
		t.Fatalf("the epic's file: %v %v", epics, err)
	}
	data, err := os.ReadFile(epics[0])
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(epics[0], []byte(strings.Replace(string(data), "\n---\n", "\nreviewer: sam\n---\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errOut bytes.Buffer
	a := newProcessApp(&out, &errOut)
	a.cwd, a.configPath = root, configOf(t)
	if code := a.execute([]string{"board"}); code != 0 {
		t.Fatalf("board: %d %s %s", code, out.String(), errOut.String())
	}
	if slog.Default() != a.log {
		t.Error("the process's app did not make its logger slog's default")
	}
	var warned []map[string]any
	for _, e := range logEvents(t, errOut.String()) {
		if e["level"] == "WARN" {
			warned = append(warned, e)
		}
	}
	if len(warned) != 1 || warned[0]["component"] != "workitem" || warned[0]["fields"] != "reviewer" {
		t.Errorf("want one warning from workitem naming the field reviewer, got:\n%s", errOut.String())
	}
}
