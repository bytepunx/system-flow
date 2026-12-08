package proc

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// statLine is a /proc/<pid>/stat line whose command name holds a space and a
// parenthesis, in state state, session 4242, and started at tick 987654.
func statLine(state string) []byte {
	fields := []string{"4242 (flai (mcp) x)", state, "1", "4242", "4242"}
	for len(fields) < 20 {
		fields = append(fields, "0")
	}
	fields = append(fields, "987654", "0", "0")
	return []byte(strings.Join(fields, " ") + "\n")
}

func TestParseStatReadsSessionStartAndState(t *testing.T) {
	for state, want := range map[string]bool{"R": false, "S": false, "D": false, "T": false, "Z": true, "X": true} {
		sid, start, ended, err := parseStat("fixture", statLine(state))
		if err != nil {
			t.Fatalf("state %s: %v", state, err)
		}
		if sid != 4242 || start != 987654 || ended != want {
			t.Errorf("state %s: got session %d, start %d, ended %v; want 4242, 987654, %v", state, sid, start, ended, want)
		}
	}
}

func TestParseStatRefusesAShortOrNamelessLine(t *testing.T) {
	for name, line := range map[string]string{"no name": "4242 S 1 4242", "too few fields": "4242 (x) S 1 4242 4242"} {
		if _, _, _, err := parseStat("fixture", []byte(line)); err == nil {
			t.Errorf("%s: parsed %q without an error", name, line)
		}
	}
}

// TestAZombieIsNotAlive reproduces I-0299: a child that has exited and that
// its parent has not reaped still answers signal 0, and was counted as
// running.
func TestAZombieIsNotAlive(t *testing.T) {
	cmd := exec.Command("true")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pid := cmd.Process.Pid
	defer func() { _ = cmd.Wait() }()
	start := Started(pid)
	deadline := time.Now().Add(10 * time.Second)
	for {
		stat, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
		if err != nil {
			t.Fatal(err)
		}
		if _, _, ended, err := parseStat("stat", stat); err == nil && ended {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("pid %d did not become a zombie within 10s", pid)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if Alive(pid) {
		t.Error("Alive counts an unreaped zombie as alive")
	}
	if StillRuns(pid, start) {
		t.Error("StillRuns counts an unreaped zombie as running")
	}
}

// A running process started in a session of its own is alive, still runs as
// it started, and leads its session; one started in this test's session does
// not lead it.
func TestALiveProcessInItsOwnSessionLeadsIt(t *testing.T) {
	own, shared := exec.Command("sleep", "30"), exec.Command("sleep", "30")
	own.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	for _, cmd := range []*exec.Cmd{own, shared} {
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		defer func() {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}()
	}
	pid := own.Process.Pid
	if !Alive(pid) || !StillRuns(pid, Started(pid)) || !LeadsSession(pid) {
		t.Errorf("a running process in its own session: Alive %v, StillRuns %v, LeadsSession %v", Alive(pid), StillRuns(pid, Started(pid)), LeadsSession(pid))
	}
	if LeadsSession(shared.Process.Pid) {
		t.Error("LeadsSession says a process started in this test's session leads it")
	}
}
