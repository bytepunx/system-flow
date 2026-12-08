package proc

import (
	"os"
	"testing"
)

// StillRuns is true of this process, started when it did, and of no process
// that has ended or whose PID another process has.
func TestStillRunsIsThisProcessAsItStarted(t *testing.T) {
	t.Parallel()
	pid, start := os.Getpid(), Started(os.Getpid())
	if !StillRuns(pid, start) || !StillRuns(pid, 0) {
		t.Errorf("this process, started at %d, is not alive", start)
	}
	if start != 0 && StillRuns(pid, start+1) {
		t.Error("this process is alive with another start")
	}
	if StillRuns(0, 0) || StillRuns(-1, 0) {
		t.Error("no PID is alive")
	}
}
