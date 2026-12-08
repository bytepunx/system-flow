//go:build !windows

package serve

import (
	"os"
	"os/exec"
	"syscall"

	"github.com/bytepunx/system-flow/flai/internal/proc"
)

// Alive reports whether pid names a process that has not ended (proc.Alive).
func Alive(pid int) bool { return proc.Alive(pid) }

// Owns reports whether pid is still the process Detach started (S-0170):
// alive, not a zombie, the leader of its own session, and, when start is
// known (Started), started then. A PID the system has given to another
// process since, after a reboot, is not, and is never signalled for the run
// that had it.
func Owns(pid int, start int64) bool {
	return proc.StillRuns(pid, start) && proc.LeadsSession(pid)
}

// Started is when pid started as the system counts it (proc.Started).
func Started(pid int) int64 { return proc.Started(pid) }

// Detach makes cmd outlive the terminal and the process that started it.
func Detach(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }

// Terminate asks the process to stop.
func Terminate(pid int) error {
	p, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return p.Signal(syscall.SIGTERM)
}

// TerminateGroup asks the process group led by pid to stop (S-0082): Detach
// makes a detached process its own session and group leader, so a signal to
// the negative of its PID reaches it and everything it spawned, not just
// the one process.
func TerminateGroup(pid int) error {
	if pid <= 0 {
		return os.ErrInvalid
	}
	return syscall.Kill(-pid, syscall.SIGTERM)
}

// KillGroup forces the process group led by pid to stop.
func KillGroup(pid int) error {
	if pid <= 0 {
		return os.ErrInvalid
	}
	return syscall.Kill(-pid, syscall.SIGKILL)
}
