package checksstate

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

// deadPID is the PID of a process that has ended and been reaped.
func deadPID(t *testing.T) int {
	t.Helper()
	cmd := exec.Command("true")
	if err := cmd.Run(); err != nil {
		t.Skip("cannot run true: ", err)
	}
	return cmd.ProcessState.Pid()
}

// S-0884: a story's checks state is <story>.json in .flai-cache/checks of
// the project's main checkout.
func TestAStorysStateIsKeptUnderTheProjectsChecksFolder(t *testing.T) {
	root := filepath.Join("home", "project")
	if got, want := Dir(root), filepath.Join(root, ".flai-cache", "checks"); got != want {
		t.Errorf("Dir: %s, want %s", got, want)
	}
	if got, want := StatePath(root, "S-0001"), filepath.Join(root, ".flai-cache", "checks", "S-0001.json"); got != want {
		t.Errorf("StatePath: %s, want %s", got, want)
	}
}

// Read gives the state a run wrote, and nothing for a story no run has
// started for or whose state is not JSON.
func TestReadGivesTheStateARunWrote(t *testing.T) {
	root := t.TempDir()
	if _, ok := Read(root, "S-0001"); ok {
		t.Error("Read gave a state for a story with none")
	}
	if err := os.MkdirAll(Dir(root), 0o700); err != nil {
		t.Fatal(err)
	}
	exit := 0
	state := `{"story":"S-0001","root":"` + root + `","running":true,"owner":41,"pid":42,"current":"lint",
		"steps":[{"name":"fmt","command":"gofmt","started":"2026-12-09T10:00:00Z","ended":"2026-12-09T10:00:01Z","exit":0}],
		"started":"2026-12-09T10:00:00Z","log":"/tmp/S-0001.log","asked_by":"flai","namespace":"s-0001","commit":"abc"}`
	if err := os.WriteFile(StatePath(root, "S-0001"), []byte(state), 0o600); err != nil {
		t.Fatal(err)
	}
	run, ok := Read(root, "S-0001")
	want := Run{Story: "S-0001", Root: root, Running: true, Owner: 41, PID: 42, Current: "lint",
		Steps:   []Step{{Name: "fmt", Command: "gofmt", Started: "2026-12-09T10:00:00Z", Ended: "2026-12-09T10:00:01Z", Exit: &exit}},
		Started: "2026-12-09T10:00:00Z", Log: "/tmp/S-0001.log", AskedBy: "flai", Namespace: "s-0001", Commit: "abc"}
	if !ok || !reflect.DeepEqual(run, want) {
		t.Errorf("Read: %+v %v, want %+v", run, ok, want)
	}

	if err := os.WriteFile(StatePath(root, "S-0002"), []byte("not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok := Read(root, "S-0002"); ok {
		t.Error("Read gave a state that is not JSON")
	}
}

// ADR-0357 §1: a run is live while its state says running and the flai
// process that runs it is alive, PID 0 between checks or not, or the check's
// process is; a state that says running for processes that died, or with
// PID 0 and no owner, as an older flai left it, is not, nor one that ended.
func TestARunIsLiveWhileItsProcessIs(t *testing.T) {
	alive, dead := os.Getpid(), deadPID(t)
	for _, tc := range []struct {
		name string
		run  Run
		want bool
	}{
		{"a check running", Run{Running: true, Owner: alive, PID: alive}, true},
		{"a check running from an older flai", Run{Running: true, PID: alive}, true},
		{"between checks", Run{Running: true, Owner: alive}, true},
		{"a check just ended, its flai alive", Run{Running: true, Owner: alive, PID: dead}, true},
		{"a check running on after its flai died", Run{Running: true, Owner: dead, PID: alive}, true},
		{"a check and its flai dead", Run{Running: true, Owner: dead, PID: dead}, false},
		{"between checks, its flai dead", Run{Running: true, Owner: dead}, false},
		{"a dead check from an older flai", Run{Running: true, PID: dead}, false},
		{"between checks from an older flai", Run{Running: true}, false},
		{"ended", Run{Owner: alive, Outcome: "passed"}, false},
	} {
		if got := tc.run.Live(); got != tc.want {
			t.Errorf("%s: Live %v, want %v", tc.name, got, tc.want)
		}
	}
}
