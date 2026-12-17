package tierrun

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/verify"
)

// ADR-0391 §2: a run kept with Write and KeepLog reads back with Last, with
// its result, its start and end, and last.log holding the run's output; the
// next run replaces both.
func TestWriteKeepsTheRunThatLastReadsBack(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if _, ok, err := Last(root, "gateway"); ok || err != nil {
		t.Fatalf("Last before any run: ok %v, err %v; want none", ok, err)
	}

	started := time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)
	for i, out := range []string{"first run\n", "second run\n"} {
		writeFile(t, filepath.Join(root, filepath.FromSlash(LogDir("gateway")), "gateway.log"), out)
		log, err := KeepLog(root, "gateway", LogDir("gateway")+"/gateway.log")
		if err != nil {
			t.Fatal(err)
		}
		if log != ".flai-cache/tests/gateway/last.log" {
			t.Errorf("KeepLog answered %q, want .flai-cache/tests/gateway/last.log", log)
		}
		code := i
		res := verify.Result{Passed: i == 0, Tiers: []verify.TierResult{{Name: "gateway", State: verify.Passed, ExitCode: &code, Log: log}}}
		at := started.Add(time.Duration(i) * time.Hour)
		if err := Write(root, "gateway", Record{Result: res, StartedAt: at, EndedAt: at.Add(time.Minute)}); err != nil {
			t.Fatal(err)
		}

		got, ok, err := Last(root, "gateway")
		if err != nil || !ok {
			t.Fatalf("run %d: Last: ok %v, err %v", i, ok, err)
		}
		if got.Passed != (i == 0) || len(got.Tiers) != 1 || got.Tiers[0].Log != log || *got.Tiers[0].ExitCode != i {
			t.Errorf("run %d: Last answered %+v", i, got)
		}
		if !got.StartedAt.Equal(at) || !got.EndedAt.Equal(at.Add(time.Minute)) {
			t.Errorf("run %d: Last ran %s to %s, want %s to %s", i, got.StartedAt, got.EndedAt, at, at.Add(time.Minute))
		}
		if body := readFile(t, filepath.Join(root, filepath.FromSlash(log))); body != out {
			t.Errorf("run %d: last.log holds %q, want %q", i, body, out)
		}
	}

	data := readFile(t, filepath.Join(Dir(root, "gateway"), "last.json"))
	for _, key := range []string{`"passed"`, `"tiers"`, `"started_at"`, `"ended_at"`} {
		if !strings.Contains(data, key) {
			t.Errorf("last.json has no %s:\n%s", key, data)
		}
	}
}

// A run that wrote no log removes the last one, so that last.log never holds
// an earlier run's output.
func TestKeepLogWithNoLogRemovesTheLastOne(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	last := filepath.Join(Dir(root, "race"), "last.log")
	writeFile(t, last, "an earlier run\n")
	if log, err := KeepLog(root, "race", ""); err != nil || log != "" {
		t.Fatalf("KeepLog with no log: %q, %v", log, err)
	}
	if _, err := os.Stat(last); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("last.log is still there: %v", err)
	}
}

// A record that is not one is an error that says to run the tier again.
func TestLastRefusesARecordItCannotRead(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeFile(t, filepath.Join(Dir(root, "gateway"), "last.json"), "not json")
	if _, ok, err := Last(root, "gateway"); ok || err == nil || !strings.Contains(err.Error(), "run flai test gateway again") {
		t.Errorf("Last on a broken record: ok %v, err %v", ok, err)
	}
}

// ADR-0391 §2: while a run holds a tier's lock, Running says so and a second
// Lock is refused naming the run under way; once it is released the tier is
// free again. Another tier's lock is its own.
func TestLockRefusesASecondRunWhileOneHoldsIt(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if Running(root, "gateway") {
		t.Fatal("Running before any run")
	}
	if _, err := os.Stat(Dir(root, "gateway")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Running created the tier's folder: %v", err)
	}

	release, err := Lock(root, "gateway")
	if err != nil {
		t.Fatal(err)
	}
	if !Running(root, "gateway") {
		t.Error("Running is false while a run holds the lock")
	}
	_, err = Lock(root, "gateway")
	if !errors.Is(err, ErrRunning) {
		t.Fatalf("a second Lock: %v, want ErrRunning", err)
	}
	for _, want := range []string{"process " + strconv.Itoa(os.Getpid()), "started ", "run flai test gateway again"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal %q does not say %q", err, want)
		}
	}
	other, err := Lock(root, "race")
	if err != nil {
		t.Fatalf("another tier's lock: %v", err)
	}
	other()

	release()
	if Running(root, "gateway") {
		t.Error("Running is true after the run released the lock")
	}
	again, err := Lock(root, "gateway")
	if err != nil {
		t.Fatalf("Lock after release: %v", err)
	}
	again()
}

// A tier's name keeps its folder inside .flai-cache/tests whatever it holds.
func TestDirKeepsEveryNameInsideTheTestsFolder(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]string{
		"gateway":   ".flai-cache/tests/gateway",
		" gateway ": ".flai-cache/tests/gateway",
		"a/b c":     ".flai-cache/tests/a-b-c",
		"..":        ".flai-cache/tests/-.",
		".hidden":   ".flai-cache/tests/-hidden",
		"":          ".flai-cache/tests/-",
	} {
		if got := RelDir(name); got != want {
			t.Errorf("RelDir(%q) = %q, want %q", name, got, want)
		}
	}
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
