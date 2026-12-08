package serve

import (
	"os/exec"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/proc"
)

// TestAZombieIsNotOwned reproduces I-0299: a child that has exited and that
// its parent has not reaped still answers signal 0, and was counted as the
// process Detach started.
func TestAZombieIsNotOwned(t *testing.T) {
	cmd := exec.Command("true")
	Detach(cmd)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pid := cmd.Process.Pid
	defer func() { _ = cmd.Wait() }()
	start := Started(pid)
	// proc.Alive is false once the unreaped child is a zombie (proc's
	// TestAZombieIsNotAlive)
	deadline := time.Now().Add(10 * time.Second)
	for proc.Alive(pid) {
		if time.Now().After(deadline) {
			t.Fatalf("pid %d did not become a zombie within 10s", pid)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if Owns(pid, start) {
		t.Error("Owns counts an unreaped zombie as the process it started")
	}
}

func TestALiveDetachedProcessIsAliveAndOwned(t *testing.T) {
	cmd := exec.Command("sleep", "30")
	Detach(cmd)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pid := cmd.Process.Pid
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()
	if !Alive(pid) || !Owns(pid, Started(pid)) {
		t.Errorf("a running detached process is not alive and owned: Alive %v, Owns %v", Alive(pid), Owns(pid, Started(pid)))
	}
	if Owns(pid, Started(pid)+1) {
		t.Error("Owns takes a process started at another time as the one it started")
	}
}
